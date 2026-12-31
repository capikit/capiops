package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/steps"
	"github.com/spf13/cobra"
)

func loginCmd(o *options) *cobra.Command {
	var (
		name, print string
		withToken   bool
	)
	c := &cobra.Command{
		Use: "login ADDRESS", Short: "Sign in to a capiops server, to use it from this terminal", Args: takes("ADDRESS"),
		Long: "Sign in to a capiops server. The projects, the SSH keys, the passwords and the history stay\nthere: this computer only keeps the address and a key to come in.\n\n" +
			"It opens the browser for you to allow this terminal, after comparing a code. The\nterminal gets a key of its own, that you can take back in Settings.\n\n" +
			"From then on the commands are about the server, but not in the directory of a project of this\ncomputer: there, they are about that project.\n\n" +
			"In a script, do not sign in: set " + envServer + " and " + envToken + ".",
		Example:           "  cops login 192.0.2.10:7070 --name office\n  cops login https://infra.example.com\n  cops login infra.example.com --with-token",
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if len(args) == 0 {
				return errors.New("say the address, as in: `cops login https://infra.example.com`")
			}
			server, err := serverAddress(args[0])
			if err != nil {
				return err
			}
			if server, err = encrypted(ctx, server); err != nil {
				return err
			}
			l, err := readLogins()
			if err != nil {
				return err
			}
			x := login{Name: cmp.Or(name, hostOf(server)), Server: server}
			if old := l.find(x.Name); name == "" && old != nil && old.Server != server {
				x.Name = hostPort(server)
			}
			if old := l.of(server); old != nil && name == "" {
				x.Name, x.Project = old.Name, old.Project
			}
			if err := checkLoginName(x.Name); err != nil {
				return err
			}
			if old := l.find(x.Name); old != nil {
				if old.Server != server {
					return fmt.Errorf("%q is already %s: choose another name with --name", x.Name, old.Server)
				}
				x.Project = old.Project
			}
			if x.Certificate, err = trust(ctx, server, print); err != nil {
				return err
			}
			var h api.Health
			if err := x.dial().Do(ctx, http.MethodGet, "/health", nil, &h); err != nil {
				return err
			}
			if h.Name != "capiops" {
				return fmt.Errorf("what answers in %s is not capiops", server)
			}
			if withToken || !interactive() {
				x.Token, err = readSecret("your key")
				x.Token = strings.TrimSpace(x.Token)
				if err == nil && x.Token == "" {
					err = errors.New("no key was given. Pipe one in, or run this in a terminal to use the browser")
				}
			} else {
				x.Token, err = x.browser(ctx)
			}
			if err != nil {
				return err
			}
			var me app.Who
			if err := x.dial().Do(ctx, http.MethodGet, "/auth/me", nil, &me); err != nil {
				return err
			}
			err = changeLogins(func(l *logins) error {
				if old := l.find(x.Name); old != nil {
					*old = x
				} else {
					l.All = append(l.All, x)
				}
				l.Current = x.Name
				return nil
			})
			if err != nil {
				return err
			}
			s := o.say()
			s.done("Signed in to "+x.Name+" as "+whoIs(me), "the commands are now about it")
			s.next([2]string{"cops init NAME", "make a project there"}, [2]string{"cops use NAME", "choose one of there"})
			s.print("\n")
			s.text("In the directory of a project of this computer, the commands are about that project.")
			return o.result(outcome{Kind: "server", Name: x.Name, Result: "signed in"})
		},
	}
	f := c.Flags()
	f.StringVar(&name, "name", "", "how you want to call it (default: its address)")
	f.BoolVar(&withToken, "with-token", false, "type a key, or read it from stdin, instead of using the browser")
	f.StringVar(&print, "trust", "", "the `fingerprint` that its certificate has to have, to not ask")
	return c
}

func whoIs(me app.Who) string {
	who := me.Name
	if me.Owner {
		who = "the owner"
		if me.Name != "" {
			who = me.Name + ", the owner"
		}
	}
	if me.ReadOnly {
		who += ", only to see"
	}
	return who
}

var terminalCode = regexp.MustCompile(`^[A-Z0-9-]{1,20}$`)

// browser asks for a key that a person allows in the web interface.
func (x login) browser(ctx context.Context) (string, error) {
	c := x.dial()
	computer, _ := os.Hostname()
	var s api.TerminalStart
	if err := c.Do(ctx, http.MethodPost, "/cli-auth", api.TerminalName{Name: computer}, &s); err != nil {
		return "", err
	}
	// It comes from the network, and goes to the screen and to a program.
	if !terminalCode.MatchString(s.Code) {
		return "", fmt.Errorf("%s did not answer as capiops does", x.Server)
	}
	link := x.Server + "/cli-login?code=" + url.QueryEscape(s.Code)
	tell := aside()
	tell.value("Allow this terminal in the browser, if the code there is this one: "+strongCode(s.Code), link)
	if !openBrowser(link) {
		tell.text("Open this address in a browser, on this or on another device.")
	}
	var token string
	err := steps.Do(os.Stderr, "Waiting for the answer. Ctrl+C gives up", func(step *steps.Step) (err error) {
		step.Done("Allowed in the browser", "")
		token, err = x.answer(ctx, c, s)
		return err
	})
	return token, err
}

// answer waits for what the person says in the browser.
func (x login) answer(ctx context.Context, c *api.Client, s api.TerminalStart) (string, error) {
	ends := time.After(time.Duration(min(max(s.Expires, 1), 3600)) * time.Second)
	every := time.NewTicker(time.Duration(min(max(s.Interval, 1), 30)) * time.Second)
	defer every.Stop()
	for {
		select {
		case <-ctx.Done():
			return "", errUnchanged
		case <-ends:
			return "", errors.New("nobody answered in time: run it again")
		case <-every.C:
		}
		var st api.TerminalState
		err := c.Do(ctx, http.MethodPost, "/cli-auth/poll", api.TerminalPoll{Code: s.Code, Secret: s.Secret}, &st)
		switch {
		case isCode(err, "not_found"):
			return "", errors.New("the request is not there anymore: run it again")
		case err != nil:
			return "", err
		case st.Status == api.Approved && st.Token != "":
			return st.Token, nil
		case st.Status == api.Denied:
			return "", errors.New("it was refused in the browser")
		}
	}
}

func strongCode(code string) string {
	return paint(os.Stderr, strong, strings.Map(func(r rune) rune {
		if r == '-' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' {
			return r
		}
		return -1
	}, code))
}

// openBrowser does nothing without a desktop. The tests replace it.
var openBrowser = func(link string) bool {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return false
	}
	cmd := exec.Command("xdg-open", link)
	if cmd.Start() != nil {
		return false
	}
	go func() { _ = cmd.Wait() }()
	return true
}

func logoutCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use: "logout [SERVER]", Short: "Forget the login of a server, and its key in this computer", Args: takes("[SERVER]"),
		Long:              "Forget a login, and its key in this computer. Without a name, it is the one in use.\n\nThe key itself works until you delete it there, in Settings.",
		ValidArgsFunction: first(o.contextNames()),
		RunE: func(_ *cobra.Command, args []string) error {
			var forgot string
			err := changeLogins(func(l *logins) error {
				name := cmp.Or(o.context, l.Current)
				if len(args) > 0 {
					name = args[0]
				}
				x := l.find(name)
				if x == nil {
					return fmt.Errorf("there is no login to forget. There is: %s", l.servers())
				}
				server := x.Server
				l.All = slices.DeleteFunc(l.All, func(x login) bool { return x.Name == name })
				forgot = name
				o.say().done("Forgot "+name, "")
				o.say().text("Its key works until you delete it in %s/settings", server)
				if l.Current == name {
					l.Current = ""
					o.say().text("The commands are now only about this computer.")
				}
				return nil
			})
			if err != nil {
				return err
			}
			return o.result(outcome{Kind: "server", Name: forgot, Result: "forgotten"})
		},
	}
}

func useCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use: "use [PROJECT | SERVER | SERVER/PROJECT]", Short: "Choose the project of the server that the commands are about, or list the servers", Args: takes("[PROJECT]"),
		Long: "Choose the project of the server that the commands are about, until you choose another. Alone,\nit lists the servers where you signed in, with * on the one in use.\n\n" +
			"When a server and a project have the same name, it is the server: write SERVER/PROJECT for the\nproject.\n\n" +
			"In this computer there is nothing to choose: go into the directory of the project. For only one\ncommand, use --project and --context.",
		Example:           "  cops use\n  cops use shop\n  cops use office/shop",
		ValidArgsFunction: first(o.toUse()),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return o.showLogins(cmd.Context())
			}
			if os.Getenv(envServer) != "" {
				return fmt.Errorf("%s is set in this terminal and chooses the server, so say the project with --project", envServer)
			}
			l, err := readLogins()
			if err != nil {
				return err
			}
			server, in, both := strings.Cut(args[0], "/")
			if server == thisComputer && l.find(server) == nil {
				return errors.New("for a project of this computer there is nothing to choose: go into its directory. From another place, add --context local")
			}
			x := l.find(server)
			if x == nil && both {
				return fmt.Errorf("you did not sign in to a server called %q. There is: %s", server, l.servers())
			}
			if x == nil {
				if x = l.find(cmp.Or(o.context, l.Current)); x == nil {
					return errors.New("you did not sign in to any server, so there is nothing to choose: go into the directory of the project. For a server: `cops login ADDRESS`")
				}
				in = server
			}
			if in != "" {
				all, err := (&client{home: x.dial(), at: x}).projects(cmd.Context())
				if err != nil {
					return x.explain(err)
				}
				if !slices.ContainsFunc(all, func(p api.Project) bool { return p.Name == in }) {
					return fmt.Errorf("there is no project %q in %s. There is: %s", in, x.Name, projectList(all))
				}
			}
			name := x.Name
			err = changeLogins(func(l *logins) error {
				x := l.find(name)
				if x == nil {
					return fmt.Errorf("the login of %s is not there anymore", name)
				}
				if l.Current = name; in != "" {
					x.Project = in
				}
				in = x.Project
				return nil
			})
			if err != nil {
				return err
			}
			project := in
			if in != "" {
				in = ", project " + in
			}
			o.say().done("The commands are now about "+name+in, "")
			if inProject() {
				aside().warn("not in this directory: it is of a project of this computer")
			}
			return o.result(outcome{Kind: "server", Name: name, Result: "chosen", Detail: chosen{Project: project}})
		},
	}
}

// chosen is the project of the server that the commands are about.
type chosen struct {
	Project string `json:"project,omitempty"`
}

// toUse are the servers, and the projects of the one in use.
func (o *options) toUse() complete {
	return func(cmd *cobra.Command, args []string, typed string) (out []string, _ cobra.ShellCompDirective) {
		l, _ := readLogins()
		for _, x := range l.All {
			out = append(out, item(x.Name, x.Server))
		}
		if l.find(cmp.Or(o.context, l.Current)) == nil {
			return out, noFiles
		}
		there := *o // not the project of the directory
		there.context = cmp.Or(o.context, l.Current)
		more, _ := there.projectNames()(cmd, args, typed)
		return append(out, more...), noFiles
	}
}

func projectList(all []api.Project) string {
	var names []string
	for _, p := range all {
		names = append(names, p.Name)
	}
	return cmp.Or(strings.Join(names, ", "), "none")
}

// showLogins asks all of them at the same time who the person is there.
func (o *options) showLogins(ctx context.Context) error {
	l, err := readLogins()
	if err != nil {
		return err
	}
	now, err := o.login()
	if err != nil {
		return err
	}
	all := slices.Clone(l.All)
	if now != nil && now.fromEnv && l.find(now.Name) == nil {
		all = append(all, *now)
	}
	// Never the key.
	type server struct {
		Name    string   `json:"name"`
		Server  string   `json:"server"`
		Project string   `json:"project,omitempty"`
		Current bool     `json:"current"`
		You     *app.Who `json:"you,omitempty"`
		Version string   `json:"version,omitempty"`
		Error   string   `json:"error,omitempty"`
	}
	data := make([]server, len(all))
	rows := make([][]string, len(all))
	var wg sync.WaitGroup
	for i, x := range all {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			var (
				me app.Who
				h  api.Health
			)
			c, who, ok := x.dial(), "", false
			switch err := errors.Join(c.Do(ctx, http.MethodGet, "/auth/me", nil, &me), c.Do(ctx, http.MethodGet, "/health", nil, &h)); {
			case isCode(err, "unauthorized"):
				who = "the key is not good anymore"
			case errors.Is(err, errCertificate):
				who = "another certificate"
			case err != nil:
				who = "no answer"
			default:
				who, ok = whoIs(me), true
			}
			data[i] = server{Name: x.Name, Server: x.Server, Project: x.Project, Version: h.Version}
			if ok {
				data[i].You = &me
			} else {
				data[i].Error = who
			}
			mark := ""
			if now != nil && now.Name == x.Name || now == nil && l.Current == x.Name {
				mark, data[i].Current = "*", true
			}
			rows[i] = []string{mark, x.Name, x.Server, cmp.Or(x.Project, "-"), who, h.Version}
		})
	}
	wg.Wait()
	if o.data() {
		return o.write(data)
	}
	if len(all) == 0 {
		o.say().text("You did not sign in to any server: everything is in this computer. For a server: `cops login ADDRESS`")
		return nil
	}
	showTable(os.Stdout, o.pretty(), append([][]string{{"", "SERVER", "ADDRESS", "PROJECT", "YOU ARE", "VERSION"}}, rows...))
	if now == nil && inProject() {
		o.say().text("The directory where you are is of a project of this computer, so here the commands are about it.")
	}
	if now != nil && now.fromEnv {
		o.say().text("%s chooses in this terminal.", envServer)
	}
	return nil
}
