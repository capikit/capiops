package cli

import (
	"cmp"
	"context"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/lan"
	"github.com/capikit/capiops/internal/service"
	"github.com/capikit/capiops/internal/ui"
	"github.com/go-chi/chi/v5"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"rsc.io/qr"
)

const envToken = "CAPIOPS_TOKEN" // of who uses a server in a script

func uiCmd(o *options) *cobra.Command {
	var listen string
	c := &cobra.Command{
		Use: "ui", Short: "Open the web interface, only for you", SuggestFor: []string{"serve", "web"}, Args: takes(),
		Long: "Open the web interface in the browser. With the projects of this computer, it is there until\nyou close this command, and only for you. With a server in use, it opens the one of the server.\n\n" +
			"For something that is always open, or for more people: cops server --help",
		RunE: func(cmd *cobra.Command, _ []string) error {
			at, err := o.login()
			if err != nil {
				return err
			}
			if at != nil {
				if listen != "" {
					return fmt.Errorf("--listen is for the projects of this computer, and the commands are about %s. Add --context local", at.Name)
				}
				return at.explain(at.open(cmd.Context()))
			}
			return (&server{fixed: listen, token: app.NewToken()}).open(cmd.Context())
		},
	}
	c.Flags().StringVar(&listen, "listen", "", "`address` just for this time, instead of the listen setting")
	_ = c.RegisterFlagCompletionFunc("listen", cobra.FixedCompletions(addresses, noFiles))
	return c
}

// open takes the person to the web interface of a server, already signed in.
func (x login) open(ctx context.Context) error {
	link, err := onceLink(ctx, x.dial(), x.Server)
	if err != nil {
		return err
	}
	if x.Certificate != "" {
		fmt.Println("If the browser warns about the certificate, it is because it does not know it yet: you\nconfirmed it when you signed in.")
	}
	if openBrowser(link) {
		fmt.Printf("Opened %s in the browser.\n", x.Server)
		return nil
	}
	fmt.Printf("Open this link, that works once and for 5 minutes:\n\n  %s\n", link)
	return nil
}

func onceLink(ctx context.Context, c *api.Client, at string) (string, error) {
	var t api.Token
	err := c.Do(ctx, http.MethodPost, "/auth/link", nil, &t)
	return at + "/#token=" + url.QueryEscape(t.Token), err
}

type server struct {
	conf    string // the directory of the settings
	fixed   string // --listen
	token   string // of the owner, only in their own computer
	central bool
	ca      *lan.CA
	handler http.Handler
	page    http.Handler // the web interface
	home    *app.Home
	log     *slog.Logger
	level   slog.LevelVar
}

func (s *server) open(ctx context.Context) (err error) {
	h, err := openHome(true)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, h.Close()) }()
	s.conf = h.Conf
	if s.ca, err = lan.OpenCA(h.Dir); err != nil {
		return err
	}
	if s.page == nil {
		if s.page, err = ui.Handler(); err != nil {
			return err
		}
	}
	if s.central {
		if err := h.Vault.Serve(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "The passwords cannot be used: %v\n", err)
		}
	}
	s.home, s.log = h, slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: &s.level}))
	r := chi.NewRouter()
	answer := api.Serve(h, api.Network{Token: s.token, Version: version, Central: s.central, Log: s.log})
	r.Handle("/api", answer)
	r.Handle("/api/*", answer)
	r.Handle("/oauth/*", answer) // an AI agent that comes in
	r.Handle("/.well-known/*", answer)
	r.Get("/ca.crt", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", `attachment; filename="capiops.crt"`)
		_ = pem.Encode(w, &pem.Block{Type: "CERTIFICATE", Bytes: s.ca.Cert.Raw})
	})
	r.NotFound(s.page.ServeHTTP)
	s.handler = r
	return s.run(ctx)
}

// run answers until the end of ctx, and moves to another address when the
// settings change. The other settings are read again at each run of a task.
func (s *server) run(ctx context.Context) error {
	addr, err := s.address()
	if err != nil {
		return err
	}
	watch, err := config.Watch(s.conf)
	if err != nil {
		return err
	}
	defer watch.Close()
	now, err := lan.Serve(addr, s.ca, s.handler)
	if errors.Is(err, syscall.EADDRINUSE) && !s.central && s.fixed == "" {
		// Something else is there, maybe another `cops ui`. Any port is good.
		if host, _, bad := net.SplitHostPort(addr); bad == nil {
			now, err = lan.Serve(net.JoinHostPort(host, "0"), s.ca, s.handler)
		}
	}
	if err != nil {
		return err
	}
	defer func() { now.Close() }()
	if err := s.show(now.Addr); err != nil {
		return err
	}
	if s.central {
		// Only now: one that found the address taken is not the one that runs them.
		until, stop := context.WithCancel(ctx)
		var schedules sync.WaitGroup
		schedules.Go(func() { s.home.RunSchedules(until, s.log) })
		defer func() { stop(); schedules.Wait() }()
		service.Opened()
	}
	if here := now.Addr.IP; !s.central && (here.IsLoopback() || here.IsUnspecified()) {
		at := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(now.Addr.Port))
		if link, err := onceLink(ctx, &api.Client{Base: at, HTTP: http.DefaultClient, Token: s.token}, at); err == nil {
			openBrowser(link)
		}
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-watch.C:
		}
		next, err := s.address()
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nThe settings have a mistake, so the previous ones stay: %v\n", err)
			continue
		}
		if next == addr {
			continue
		}
		// The port can be the same, so the old one has to leave first.
		now.Release()
		moved, err := lan.Serve(next, s.ca, s.handler)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nCould not listen on %s, still on %s: %v\n", next, addr, err)
			if moved, err = lan.Serve(addr, s.ca, s.handler); err != nil {
				return err
			}
		} else {
			addr = next
		}
		now.Close()
		now = moved
		if addr == next {
			fmt.Printf("\nMoved to %s.\n\n", addr)
			if err := s.show(now.Addr); err != nil {
				return err
			}
		}
	}
}

// address also takes the level of the log, which is worth at once.
func (s *server) address() (string, error) {
	conf, err := config.Load(config.Home, s.conf)
	if err != nil {
		return "", err
	}
	if err := s.level.UnmarshalText([]byte(conf.GetString(config.LogLevel))); err != nil {
		return "", err
	}
	return cmp.Or(s.fixed, conf.GetString(config.Listen)), nil
}

// show says how to get in. The token goes after the #, so that it reaches
// neither the server nor a log.
func (s *server) show(at *net.TCPAddr) error {
	if s.central {
		if err := s.links(os.Stdout, at, "", false); err != nil {
			return err
		}
		fmt.Println("For a link to come in as the owner: cops server link")
		return nil
	}
	if err := s.links(os.Stdout, at, s.token, true); err != nil {
		return err
	}
	fmt.Println("It is only for you, and works until you close this with Ctrl+C.")
	if at.IP.IsLoopback() && s.fixed == "" {
		fmt.Printf("To open it on your phone too: cops config edit listen 0.0.0.0:%d\n", at.Port)
	}
	return nil
}

// links are the addresses of the web interface, with a token when there is one.
func (s *server) links(out io.Writer, at *net.TCPAddr, token string, code bool) error {
	port, path := strconv.Itoa(at.Port), "/"
	if token != "" {
		path += "#token=" + token
	}
	if at.IP.IsLoopback() || at.IP.IsUnspecified() {
		fmt.Fprintf(out, "On this computer:\n\n  http://%s%s\n\n", net.JoinHostPort("127.0.0.1", port), path)
	}
	if at.IP.IsLoopback() {
		return nil
	}
	ip := at.IP
	if ip.IsUnspecified() {
		ip = lan.Address()
	}
	if ip == nil {
		fmt.Fprint(out, "This computer has no network right now.\n\n")
		return nil
	}
	link := "https://" + net.JoinHostPort(ip.String(), port) + path
	fmt.Fprintf(out, "On the network, encrypted:\n\n  %s\n\n", link)
	if code && term.IsTerminal(int(os.Stdout.Fd())) {
		if err := printQR(out, link); err != nil {
			return err
		}
	}
	print, err := s.ca.Fingerprint(ip)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "The first time, the browser and the terminal warn that they do not know this certificate. Its fingerprint (SHA-256) is:\n\n  %s\n\n", print)
	return nil
}

// printQR draws two rows in each line of text, always dark on white, because
// some cameras do not read it the other way around.
func printQR(w io.Writer, text string) error {
	code, err := qr.Encode(text, qr.L)
	if err != nil {
		return err
	}
	const margin = 2
	var b strings.Builder
	for y := -margin; y < code.Size+margin; y += 2 {
		b.WriteString("  \x1b[30;107m")
		for x := -margin; x < code.Size+margin; x++ {
			b.WriteString([]string{" ", "▀", "▄", "█"}[bit(code.Black(x, y))+2*bit(code.Black(x, y+1))])
		}
		b.WriteString("\x1b[0m\n")
	}
	_, err = fmt.Fprintln(w, b.String())
	return err
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}
