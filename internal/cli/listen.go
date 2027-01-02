package cli

import (
	"context"
	"encoding/pem"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/lan"
	"github.com/capikit/capiops/internal/service"
	"github.com/capikit/capiops/internal/ui"
	"github.com/capikit/capiops/internal/vault"
	"github.com/go-chi/chi/v5"
)

const envToken = "CAPIOPS_TOKEN" // of who uses a server in a script

type server struct {
	conf    string // the directory of the settings
	ca      *lan.CA
	handler http.Handler
	page    http.Handler // the web interface
	home    *app.Home
	log     *slog.Logger
	setup   string // the file that says how it begins
	level   slog.LevelVar
}

func (s *server) open(ctx context.Context) (err error) {
	password := "" // of a backup
	if s.setup != "" {
		if password, err = vault.FromEnv(); err != nil {
			return err
		}
	}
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
	if err := s.setUp(ctx, h, password); err != nil {
		return err
	}
	if err := h.Vault.Serve(ctx); err != nil {
		aside().warn("the passwords cannot be used: %v", err)
	}
	s.home, s.log = h, slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: &s.level}))
	r := chi.NewRouter()
	answer := api.Serve(h, api.Network{Version: version, Log: s.log})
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
	now, err := lan.Serve(addr, s.ca, s.home.Certificate, s.handler)
	if err != nil {
		return err
	}
	defer func() { now.Close() }()
	if err := s.show(now.Addr); err != nil {
		return err
	}
	// Only now: one that found the address taken is not the one that runs them.
	until, stop := context.WithCancel(ctx)
	var schedules sync.WaitGroup
	schedules.Go(func() { s.home.RunSchedules(until, s.log) })
	schedules.Go(func() { s.home.RunHTTPS(until) })
	defer func() { stop(); schedules.Wait() }()
	service.Opened()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-watch.C:
		}
		next, err := s.address()
		if err != nil {
			aside().warn("the settings have a mistake, so the previous ones stay: %v", err)
			continue
		}
		if next == addr {
			continue
		}
		// The port can be the same, so the old one has to leave first.
		now.Release()
		moved, err := lan.Serve(next, s.ca, s.home.Certificate, s.handler)
		if err != nil {
			aside().warn("could not listen on %s, still on %s: %v", next, addr, err)
			if moved, err = lan.Serve(addr, s.ca, s.home.Certificate, s.handler); err != nil {
				return err
			}
		} else {
			addr = next
		}
		now.Close()
		now = moved
		if addr == next {
			out().done("Moved to "+addr, "")
			out().print("\n")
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
	return conf.GetString(config.Listen), nil
}

// noOwner says where the code is, and never the code: this goes to a log.
const noOwner = "This server has no administrator yet. For the code that registers one, in a terminal of this\ncomputer: `sudo cops server setup` or, in a container, `docker exec capiops cops server setup`"

// noPassword is the same, for who came in a setup.yaml.
const noPassword = "The administrator, %s, did not choose a password yet. For the code, in a terminal of this\ncomputer: `sudo cops server setup` or, in a container, `docker exec capiops cops server setup`"

// show says how to get in.
func (s *server) show(at *net.TCPAddr) error {
	tell := out()
	needs, err := s.home.NeedsOwner(context.Background())
	needs = needs && err == nil
	// The code is only for a person who is there, and never for a log.
	if needs && interactive() {
		where, print, err := whereItIs(context.Background(), s.home)
		if err != nil {
			return err
		}
		_, code, err := s.home.OwnerCode(context.Background())
		if err != nil {
			return err
		}
		firstEntry(tell, "", code, where, print)
		return nil
	}
	if err := s.links(tell, at); err != nil {
		return err
	}
	if needs {
		tell.text("%s", noOwner)
	} else if name, err := s.home.OwnerWaits(context.Background()); err == nil && name != "" {
		tell.text(noPassword, name)
	}
	return nil
}

// links are the addresses of the web interface.
func (s *server) links(tell *say, at *net.TCPAddr) error {
	port := strconv.Itoa(at.Port)
	if at.IP.IsLoopback() || at.IP.IsUnspecified() {
		tell.value("On this computer:", "https://"+net.JoinHostPort("127.0.0.1", port)+"/")
	}
	ip := at.IP
	if ip.IsUnspecified() {
		ip = lan.Address()
	}
	if ip == nil {
		tell.text("This computer has no network right now.\n")
		ip = net.IPv4(127, 0, 0, 1)
	}
	if x, err := s.home.HTTPS(context.Background()); err == nil && x.State == app.HTTPSIssued {
		tell.value("By its name:", x.URL)
	}
	if !ip.IsLoopback() {
		tell.value("On the network:", "https://"+net.JoinHostPort(ip.String(), port)+"/")
	}
	print, err := s.ca.Fingerprint(ip)
	if err != nil {
		return err
	}
	tell.value("The first time, the browser and the terminal warn that they do not know this certificate. Its fingerprint (SHA-256) is:", print)
	return nil
}
