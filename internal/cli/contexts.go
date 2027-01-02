package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/project"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

// There are two ways to use capiops, and the directory says which, as in Git:
// in the one of a project, the commands are about that project, in this
// computer. Outside of any, they are about the server where the person signed in.
// The logins are contexts, as in capibox and capiflow, kept in ctl.yaml.

// thisComputer is the name of the context that needs no login.
const thisComputer = "local"

// usualPort is the one of a server that nobody changed.
const usualPort = "7070"

const (
	envServer = "CAPIOPS_SERVER" // with CAPIOPS_TOKEN, for scripts
	ctlFile   = "ctl.yaml"
)

// login is one capiops in a server.
type login struct {
	Name   string `yaml:"name"`
	Server string `yaml:"server"`
	Token  string `yaml:"token"`
	// Project is the one that was chosen, since there is no directory to be in.
	Project string `yaml:"project,omitempty"`
	// Certificate is the fingerprint of the one that a person confirmed. Without
	// it, the certificate is one that this computer already trusts.
	Certificate string `yaml:"certificate,omitempty"`

	fromEnv bool
}

type logins struct {
	Current string  `yaml:"current,omitempty"`
	All     []login `yaml:"contexts"`
}

// ctlDir is with the settings of the person, and not of the directory where
// they are.
func ctlDir() (string, error) {
	if dir := os.Getenv(envHome); dir != "" {
		return filepath.Abs(dir)
	}
	_, conf, err := usualDirs()
	if filepath.IsAbs(conf) { // said by the environment, even without a home
		err = nil
	}
	return conf, err
}

func readLogins() (l logins, err error) {
	dir, err := ctlDir()
	if err != nil {
		return l, err
	}
	path := filepath.Join(dir, ctlFile)
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return l, nil
	}
	if err != nil {
		return l, err
	}
	if err := yaml.Unmarshal(text, &l); err != nil {
		return l, fmt.Errorf("%s: %w", tilde(path), err)
	}
	return l, nil
}

// changeLogins keeps the file only for its owner, because of the keys.
func changeLogins(do func(l *logins) error) error {
	dir, err := ctlDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	l, err := readLogins()
	if err != nil {
		return err
	}
	if err := do(&l); err != nil {
		return err
	}
	text, err := yaml.Marshal(l)
	if err != nil {
		return err
	}
	return files.Replace(root, ctlFile, text, 0o600)
}

func (l *logins) find(name string) *login {
	if i := slices.IndexFunc(l.All, func(x login) bool { return x.Name == name }); i >= 0 {
		return &l.All[i]
	}
	return nil
}

// of is the login of an address, first the one in use.
func (l *logins) of(server string) *login {
	if x := l.find(l.Current); x != nil && x.Server == server {
		return x
	}
	if i := slices.IndexFunc(l.All, func(x login) bool { return x.Server == server }); i >= 0 {
		return &l.All[i]
	}
	return nil
}

func (l *logins) servers() string {
	return cmp.Or(strings.Join(l.names()[1:], ", "), "none")
}

func (l *logins) names() []string {
	out := []string{thisComputer}
	for _, x := range l.All {
		out = append(out, x.Name)
	}
	return out
}

// login is the server that the command is about. Nil is this computer.
func (o *options) login() (*login, error) {
	l, err := readLogins()
	if err != nil {
		return nil, err
	}
	if o.context == "" {
		if server := os.Getenv(envServer); server != "" {
			return loginOfEnv(&l, server)
		}
	}
	if o.context == "" && l.Current != "" && inProject() {
		return nil, nil
	}
	name := cmp.Or(o.context, l.Current, thisComputer)
	if name == thisComputer {
		return nil, nil
	}
	x := l.find(name)
	if x == nil {
		return nil, fmt.Errorf("there is no login called %q. There is: %s", name, strings.Join(l.names(), ", "))
	}
	if at, plain := strings.CutPrefix(x.Server, "http://"); plain { // of before a server always had https
		return nil, fmt.Errorf("the server %s only answers with https now. Sign in again: `cops logout %s`, and then `cops login %s`", x.Name, x.Name, at)
	}
	return x, nil
}

func inProject() bool {
	here, err := os.Getwd()
	if err != nil {
		return false
	}
	_, err = project.Find(here)
	return err == nil
}

func loginOfEnv(l *logins, server string) (*login, error) {
	server, err := serverAddress(server)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", envServer, err)
	}
	x := login{Name: hostPort(server), Server: server}
	// A key goes only to the server that it is of.
	if saved := l.of(server); saved != nil {
		x = *saved
	}
	if token := os.Getenv(envToken); token != "" {
		x.Token = token
	}
	if x.fromEnv = true; x.Token == "" {
		return nil, fmt.Errorf("there is no login for %s: set %s too, or run `cops login %s`", server, envToken, server)
	}
	return &x, nil
}

// serverAddress completes what a person types. The key opens every host there,
// so it never goes over a network without TLS.
func serverAddress(typed string) (string, error) {
	if !strings.Contains(typed, "://") {
		if _, _, err := net.SplitHostPort(typed); err != nil && typed != "" && !strings.ContainsAny(typed, "/?#@") {
			typed += ":" + usualPort
		}
		typed = "https://" + typed
	}
	u, err := url.Parse(typed)
	if err != nil {
		return "", err
	}
	switch {
	case u.Hostname() == "" || u.Scheme != "http" && u.Scheme != "https":
		return "", fmt.Errorf("%q is not an address. Write it as https://infra.example.com", typed)
	case u.User != nil || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "":
		return "", fmt.Errorf("write only the start of the address, as in %s://%s", u.Scheme, u.Host)
	case u.Scheme == "http":
		return "", fmt.Errorf("the key would go without encryption: use https://%s", u.Host)
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), nil
}

func hostOf(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func hostPort(server string) string {
	_, at, _ := strings.Cut(server, "://")
	return at
}

func isLoopback(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

func checkLoginName(name string) error {
	if name == thisComputer {
		return fmt.Errorf("%q is this computer: choose another name", name)
	}
	if name == "" || strings.ContainsAny(name, " \t\n/\\") || strings.HasPrefix(name, "-") {
		return fmt.Errorf("%q: the name of a login has no spaces or slashes", name)
	}
	return nil
}

func (o *options) contextNames() complete {
	return func(*cobra.Command, []string, string) (out []string, _ cobra.ShellCompDirective) {
		l, _ := readLogins()
		out = append(out, item(thisComputer, "this computer"))
		for _, x := range l.All {
			out = append(out, item(x.Name, x.Server))
		}
		return out, noFiles
	}
}
