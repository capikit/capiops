package cli

import (
	"cmp"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/vault"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// versionCmd is the only way to ask, as in capibox and capiflow.
func versionCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use: "version", Short: "Show the version", Args: takes(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if o.data() {
				return o.write(struct {
					Version string `json:"version"`
					Commit  string `json:"commit,omitempty"`
					Date    string `json:"date,omitempty"`
				}{version, commit, day})
			}
			line := "capiops " + version
			// Only for a person. A program gets the same line as always: the update of
			// the versions that are out there compares all of it (update.Try).
			if commit != "" && term.IsTerminal(int(os.Stdout.Fd())) {
				line += fmt.Sprintf(" (%.7s, %s)", commit, day)
			}
			o.say().text("%s", line)
			return nil
		},
	}
}

func statusCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use: "status", Short: "Show where everything is, and what is open", Args: takes(),
		RunE: func(cmd *cobra.Command, args []string) error {
			at, err := o.login()
			if err != nil {
				return err
			}
			if at != nil {
				return o.above(func(ctx context.Context, c *client, _ []string) error {
					return c.statusThere(ctx, o)
				})(cmd, args)
			}
			dir, conf, err := homeDirs()
			if err != nil {
				return err
			}
			if app.IsHome(dir) {
				return o.above(func(ctx context.Context, c *client, _ []string) error {
					return c.status(ctx, o)
				})(cmd, args)
			}
			// Looking does not make anything.
			st, err := app.StatusOf(dir, conf)
			if err != nil {
				return err
			}
			if o.data() {
				return o.write(state{Version: version, Status: st, Projects: []api.Project{}})
			}
			s := o.say()
			s.fields(placesOf(st, "nothing there yet"))
			s.print("\n")
			why := noneYet().Error()
			s.text("%s.", strings.ToUpper(why[:1])+why[1:])
			return nil
		},
	}
}

// state is the data of cops status.
type state struct {
	Version string `json:"version"` // of the server, when there is one in use
	app.Status
	Server    string        `json:"server,omitempty"` // the address of the one in use
	You       *app.Who      `json:"you,omitempty"`
	Vault     vault.Status  `json:"vault"`
	Interface string        `json:"interface,omitempty"` // where it is open
	Project   string        `json:"project,omitempty"`   // the one that the commands are about
	Projects  []api.Project `json:"projects"`
}

func (c *client) status(ctx context.Context, o *options) error {
	var (
		st  app.Status
		v   vault.Status
		all []api.Project
	)
	for path, to := range map[string]any{"/status": &st, "/vault": &v, "/projects": &all} {
		if err := c.home.Do(ctx, http.MethodGet, path, nil, to); err != nil {
			return err
		}
	}
	conf, err := config.Load(config.Home, c.h.Conf)
	if err != nil {
		return err
	}
	at, on := serving(ctx, conf.GetString(config.Listen))
	if o.data() {
		if !on {
			at = ""
		}
		now, err := (&options{project: o.project, quiet: true}).choose(c.h)
		if err != nil && o.project != "" {
			return err
		}
		return o.write(state{Version: version, Status: st, Vault: v, Interface: at, Project: now, Projects: all})
	}
	rows := append(placesOf(st, ""), []string{"Vault", vaultState(v)})
	if st.SSHKey != "" {
		rows = append(rows, []string{"SSH key", st.SSHKey})
	}
	if on {
		rows = append(rows, []string{"Interface", "open at " + at})
	}
	if l, err := readLogins(); err == nil && l.find(l.Current) != nil {
		rows = append(rows, []string{"Server", l.Current, "for the commands outside of the directory of a project"})
	}
	s := o.say()
	s.fields(rows)
	if len(all) == 0 {
		s.print("\n")
		why := noneYet().Error()
		s.text("%s.", strings.ToUpper(why[:1])+why[1:])
		return nil
	}
	// The question of which one is for the commands that need it.
	now, err := (&options{project: o.project, quiet: true}).choose(c.h)
	if err != nil && o.project != "" {
		return err
	}
	return c.showProjects(o, all, now, "* is the one where you are. For another one, go into its directory or use --project NAME.")
}

func (c *client) showProjects(o *options, all []api.Project, now, note string) error {
	var broken []string
	marked := false
	rows := [][]string{{"PROJECT", "HOSTS", "TASKS", "DIRECTORY"}}
	for _, p := range all {
		name, hosts, tasks, dir := p.Name, fmt.Sprint(p.Hosts), fmt.Sprint(p.Tasks), tilde(p.Dir)
		if p.Name == now {
			name, marked = name+" *", true
		}
		if p.Error != "" {
			hosts, tasks = "?", "?"
			broken = append(broken, p.Name+": "+p.Error)
		}
		rows = append(rows, []string{name, hosts, tasks, dir})
	}
	s := o.say()
	s.print("\n")
	showTable(os.Stdout, o.pretty(), rows)
	if marked {
		s.text("%s", note)
	}
	for _, p := range all {
		for _, e := range p.Expiring {
			aside().warn("%s: the secret %s %s", p.Name, e.Name, e.Warning)
		}
	}
	for _, b := range broken {
		aside().warn("%s", b)
	}
	return nil
}

// statusThere has only what this person can see there.
func (c *client) statusThere(ctx context.Context, o *options) error {
	var (
		h  api.Health
		me app.Who
		v  vault.Status
	)
	for path, to := range map[string]any{"/health": &h, "/auth/me": &me, "/vault": &v} {
		if err := c.home.Do(ctx, http.MethodGet, path, nil, to); err != nil {
			return err
		}
	}
	all, err := c.projects(ctx)
	if err != nil {
		return err
	}
	var st app.Status
	mine := c.home.Do(ctx, http.MethodGet, "/status", nil, &st) == nil // only of an admin
	now := cmp.Or(o.project, c.at.Project)
	if o.data() {
		return o.write(state{Version: h.Version, Status: st, Server: c.at.Server, You: &me, Vault: v, Project: now, Projects: all})
	}
	rows := [][]string{{"Server", c.at.Name, c.at.Server}, {"Version", h.Version, "here, " + version}, {"You are", whoIs(me)}, {"Vault", vaultState(v)}}
	if mine && st.SSHKey != "" {
		rows = append(rows, []string{"SSH key", st.SSHKey})
	}
	o.say().fields(rows)
	return c.showProjects(o, all, now, "* is the one that the commands are about. For another one: `cops use NAME`")
}

func vaultState(v vault.Status) string {
	switch {
	case v.Open:
		return "open"
	case v.Exists:
		return "closed"
	}
	return "not created yet"
}

// placesOf says where everything is.
func placesOf(st app.Status, data string) [][]string {
	settings := ""
	if !st.Written {
		settings = "no file yet: all are the defaults"
	}
	return [][]string{{"Version", version}, {"Program", tilde(st.Program)}, {"Data", tilde(st.Data), data}, {"Settings", tilde(st.Settings), settings}}
}

// tilde writes the home folder of the person as ~.
func tilde(path string) string {
	user, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if rest, ok := strings.CutPrefix(path, filepath.Clean(user)+"/"); ok && user != "/" {
		return "~/" + rest
	}
	return path
}

// serving says whether capiops answers where the settings say, and its
// address.
func serving(ctx context.Context, listen string) (string, bool) {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "", false
	}
	scheme, ip := "http", net.ParseIP(host)
	switch {
	case host == "" || host == "localhost" || ip.IsUnspecified():
		host = "127.0.0.1"
	case !ip.IsLoopback():
		scheme = "https"
	}
	at := scheme + "://" + net.JoinHostPort(host, port)
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, at+"/api/v1/health", nil)
	if err != nil {
		return at, false
	}
	// Its certificate is its own, and nothing secret is sent.
	res, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}).Do(r) //nolint:gosec
	if err != nil {
		return at, false
	}
	defer res.Body.Close()
	var h api.Health
	return at, json.NewDecoder(io.LimitReader(res.Body, 1<<10)).Decode(&h) == nil && h.Name == "capiops"
}
