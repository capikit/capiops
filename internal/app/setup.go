package app

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/dnscert"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"go.yaml.in/yaml/v3"
)

// Setup is setup.yaml: how a new server begins. It is read only once, while the
// server is empty, and never has a secret. What changes later is in the web
// interface and in the commands, and the settings stay in config.yaml.
type Setup struct {
	// Domain is the name of the server on its network, like my-home.duckdns.org.
	Domain   string         `yaml:"domain" json:"domain,omitempty"`
	Projects []SetupProject `yaml:"projects" json:"projects,omitempty"`
	Users    []SetupUser    `yaml:"users" json:"users,omitempty"`
	// SignIn is the login of a company.
	SignIn *Company `yaml:"sign_in" json:"sign_in,omitempty"`
	// Restore is a backup, that has the projects and the users already.
	Restore string `yaml:"restore" json:"restore,omitempty"`
}

type SetupProject struct {
	Name string `yaml:"name" json:"name"`
	// From is a repository of Git. Without it, the project begins empty.
	From string `yaml:"from" json:"from,omitempty"`
	line int
}

// SetupUser is in all projects, unless it says which ones.
type SetupUser struct {
	Name     string   `yaml:"name" json:"name"`
	FullName string   `yaml:"full_name" json:"full_name,omitempty"`
	Email    string   `yaml:"email" json:"email,omitempty"`
	Role     string   `yaml:"role" json:"role"`
	Projects []string `yaml:"projects" json:"projects,omitempty"`
	Hosts    []string `yaml:"hosts" json:"hosts,omitempty"` // of an operator
	Tasks    []string `yaml:"tasks" json:"tasks,omitempty"` // of an operator
	Vault    bool     `yaml:"vault" json:"vault,omitempty"`
	Line     int      `yaml:"-" json:"line"`
}

// SetupSecrets come from the environment, or from a question.
type SetupSecrets struct {
	DNSToken string `json:"dns_token,omitempty"`
	GitToken string `json:"git_token,omitempty"`
	Password string `json:"password,omitempty"` // of the backup
	// Of the login of a company.
	OIDCSecret   string `json:"oidc_secret,omitempty"`
	LDAPPassword string `json:"ldap_password,omitempty"`
}

// Begun is what a server has after it began.
type Begun struct {
	Projects    []string
	Invitations []Invited
	Restored    bool
	// Problems did not stop anything: each one can be solved later.
	Problems []string
}

// Invited is somebody who can choose a password with the code.
type Invited struct {
	Name, Role, Code string
	Until            time.Time
}

// ErrBegan is for a server that is not new.
var ErrBegan = errors.New("this server already has an administrator or a project, and setup.yaml is only for a new one: nothing was changed")

// wrongAt is a mistake in a line of setup.yaml.
func wrongAt(line int, format string, a ...any) error {
	return Invalid(fmt.Errorf("setup.yaml, line %d: %w", line, fmt.Errorf(format, a...)))
}

// ReadSetup finds every mistake that can be found without the server.
func ReadSetup(text []byte) (*Setup, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(text, &doc); err != nil {
		return nil, Invalid(fmt.Errorf("setup.yaml: %s", strings.TrimPrefix(err.Error(), "yaml: ")))
	}
	if len(doc.Content) == 0 {
		return nil, Invalid(errors.New("setup.yaml is empty"))
	}
	top := doc.Content[0]
	part, err := fields(top, "the file", "domain", "projects", "users", "sign_in", "restore")
	if err != nil {
		return nil, err
	}
	s := &Setup{}
	if n := part["domain"]; n != nil {
		if n.Kind != yaml.ScalarNode {
			return nil, wrongAt(n.Line, "domain is only a name, like my-home.duckdns.org. Its token does not go in this file: give it in the variable CAPIOPS_DNS_TOKEN")
		}
		if s.Domain, err = dnscert.FullName(n.Value); err != nil {
			return nil, wrongAt(n.Line, "%w", err)
		}
	}
	if n := part["restore"]; n != nil {
		for _, other := range []string{"users", "projects", "sign_in"} {
			if part[other] != nil {
				return nil, wrongAt(part[other].Line, "a backup brings its own %s, so use restore or %s, and not both", other, other)
			}
		}
		if err := n.Decode(&s.Restore); err != nil || s.Restore == "" {
			return nil, wrongAt(n.Line, "restore is the path of a backup file")
		}
		return s, nil
	}
	if s.Projects, err = readProjects(part["projects"]); err != nil {
		return nil, err
	}
	if n := part["sign_in"]; n != nil {
		if s.SignIn, err = readCompany(n); err != nil {
			return nil, err
		}
		for _, g := range s.SignIn.Groups {
			for _, name := range g.Projects {
				if !slices.ContainsFunc(s.Projects, func(p SetupProject) bool { return p.Name == name }) {
					return nil, wrongAt(n.Line, "the project %q of the group %s is not in this file", name, g.Group)
				}
			}
		}
	}
	s.Users, err = readUsers(part["users"], s.Projects, top.Line)
	return s, err
}

// fields gives the values of a mapping, and refuses what is not known.
func fields(n *yaml.Node, of string, known ...string) (map[string]*yaml.Node, error) {
	if n.Kind != yaml.MappingNode {
		return nil, wrongAt(n.Line, "%s has fields, as in `%s: ...`", of, known[0])
	}
	out := map[string]*yaml.Node{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := n.Content[i]
		if !slices.Contains(known, key.Value) {
			return nil, wrongAt(key.Line, "unknown field %q in %s (known: %s)", key.Value, of, strings.Join(known, ", "))
		}
		if out[key.Value] != nil {
			return nil, wrongAt(key.Line, "%s appears twice", key.Value)
		}
		out[key.Value] = n.Content[i+1]
	}
	return out, nil
}

// items are the ones of a list, and none when nobody wrote it.
func items(n *yaml.Node, of string) ([]*yaml.Node, error) {
	if n == nil {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, wrongAt(n.Line, "%s is a list, where each item begins with a -", of)
	}
	return n.Content, nil
}

func readProjects(n *yaml.Node) (out []SetupProject, err error) {
	all, err := items(n, "projects")
	if err != nil {
		return nil, err
	}
	for _, n := range all {
		if _, err := fields(n, "a project", "name", "from"); err != nil {
			return nil, err
		}
		p := SetupProject{line: n.Line}
		if err := n.Decode(&p); err != nil {
			return nil, wrongAt(n.Line, "name and from are texts")
		}
		if err := checkProjectName(p.Name); err != nil {
			return nil, wrongAt(n.Line, "%w", err)
		}
		if slices.ContainsFunc(out, func(o SetupProject) bool { return o.Name == p.Name }) {
			return nil, wrongAt(n.Line, "the project %q appears twice", p.Name)
		}
		if p.From != "" {
			if u, err := url.Parse(p.From); err != nil || u.Scheme != "https" || u.Host == "" || u.Path == "" {
				return nil, wrongAt(n.Line, "from is the address of a Git repository, with https://")
			} else if u.User != nil {
				return nil, wrongAt(n.Line, "a password or a token does not go in this file: give it in the variable CAPIOPS_GIT_TOKEN")
			}
		}
		out = append(out, p)
	}
	return out, nil
}

func readUsers(n *yaml.Node, projects []SetupProject, top int) (out []SetupUser, err error) {
	all, err := items(n, "users")
	if err != nil {
		return nil, err
	}
	for _, n := range all {
		if _, err := fields(n, "a user", "name", "full_name", "email", "role", "projects", "hosts", "tasks", "vault"); err != nil {
			return nil, err
		}
		u := SetupUser{}
		if err := n.Decode(&u); err != nil {
			return nil, wrongAt(n.Line, "name, full_name, email and role are texts, projects, hosts and tasks are lists like [one, two], and vault is true or false")
		}
		u.Line = n.Line
		if err := checkName(u.Name); err != nil {
			return nil, wrongAt(n.Line, "%w", err)
		}
		if slices.ContainsFunc(out, func(o SetupUser) bool { return o.Name == u.Name }) {
			return nil, wrongAt(n.Line, "the user %q appears twice", u.Name)
		}
		who := store.User{FullName: u.FullName, Email: u.Email}
		if err := cleanProfile(&who); err != nil {
			return nil, wrongAt(n.Line, "%w", err)
		}
		u.FullName, u.Email = who.FullName, who.Email
		if u.Email != "" && slices.ContainsFunc(out, func(o SetupUser) bool { return o.Email == u.Email }) {
			return nil, wrongAt(n.Line, "the e-mail %s appears twice", u.Email)
		}
		if !slices.Contains(Roles, Role(u.Role)) {
			return nil, wrongAt(n.Line, "say what %s can do: role: viewer, operator or admin", u.Name)
		}
		for _, name := range u.Projects {
			if !slices.ContainsFunc(projects, func(p SetupProject) bool { return p.Name == name }) {
				return nil, wrongAt(n.Line, "the project %q is not in this file", name)
			}
		}
		out = append(out, u)
	}
	if ownerAt(out) < 0 {
		return nil, wrongAt(top, "somebody has to be the administrator: a user with role: admin, and without projects")
	}
	return out, nil
}

// ownerAt is who owns the server: the first admin of everything.
func ownerAt(all []SetupUser) int {
	return slices.IndexFunc(all, func(u SetupUser) bool { return Role(u.Role) == Admin && len(u.Projects) == 0 })
}

func (u SetupUser) access() (out []store.Access) {
	on, tasks := u.Hosts, u.Tasks
	if Role(u.Role) == Operator && len(on) == 0 {
		on = []string{All}
	}
	for _, name := range u.in() {
		a := store.Access{Project: name, Role: u.Role, On: slices.Clone(on), Tasks: slices.Clone(tasks)}
		if u.Vault {
			a.Vault = new(true)
		}
		out = append(out, a)
	}
	return out
}

func (u SetupUser) in() []string {
	if len(u.Projects) > 0 {
		return u.Projects
	}
	return []string{All}
}

// GitHosts are the computers that the projects come from.
func (s *Setup) GitHosts() (out []string) {
	for _, p := range s.Projects {
		if u, err := url.Parse(p.From); err == nil && u.Host != "" && !slices.Contains(out, u.Host) {
			out = append(out, u.Host)
		}
	}
	return out
}

// IsNew says whether nobody used this home yet.
func (h *Home) IsNew(ctx context.Context) (bool, error) {
	users, err := h.Store.Users(ctx)
	if err != nil || len(users) > 0 {
		return false, err
	}
	all, err := h.Projects()
	return len(all) == 0, err
}

// Begin does what setup.yaml says, in a server that is new. Or all of it is done,
// or nothing is, so that it can be tried again. Only the name is different: when
// the DNS service does not answer, the server opens by its address anyway.
func (h *Home) Begin(ctx context.Context, s *Setup, with SetupSecrets, backup io.Reader) (out Begun, err error) {
	ctx = Asking(ctx, Asker{Name: "setup.yaml"})
	if empty, err := h.IsNew(ctx); err != nil || !empty {
		return out, cmp.Or(err, ErrBegan)
	}
	if s.Restore != "" {
		if _, err := h.Restore(ctx, backup, with.Password, ""); err != nil {
			return out, err
		}
		out.Restored = true
		if out.Projects, err = h.Projects(); err != nil {
			return out, err
		}
	} else if err := h.populate(ctx, s, with.GitToken, &out); err != nil {
		return out, err
	}
	if s.Domain != "" {
		if err := h.SetHTTPS(ctx, NewHTTPS{Domain: s.Domain, Token: with.DNSToken}); err != nil {
			out.Problems = append(out.Problems, fmt.Sprintf("the server has no name yet, and opens by its address: %v. To try again: `cops config edit domain %s`", err, s.Domain))
		}
	}
	if s.SignIn != nil {
		if err := h.SetCompany(ctx, NewCompany{Company: *s.SignIn, OIDCSecret: with.OIDCSecret, LDAPPassword: with.LDAPPassword}); err != nil {
			out.Problems = append(out.Problems, fmt.Sprintf("nobody signs in with the company yet: %v. To try again: `cops config edit sign_in`", err))
		}
	}
	return out, nil
}

// populate makes the projects and then the users. The owner is the last one: who
// finds an owner knows that the server is whole.
func (h *Home) populate(ctx context.Context, s *Setup, token string, out *Begun) (err error) {
	dir, err := os.MkdirTemp(filepath.Join(h.Dir, files.Private), "setup-")
	if err != nil {
		return err
	}
	var undo []func() error
	defer func() {
		if err != nil {
			for _, back := range slices.Backward(undo) {
				err = errors.Join(err, back())
			}
			*out = Begun{}
		}
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	// Everything that comes from the network comes first.
	for _, p := range s.Projects {
		if p.From == "" {
			continue
		}
		if err := clone(ctx, p.From, filepath.Join(dir, p.Name), token); err != nil {
			return wrongAt(p.line, "the project %s: %w", p.Name, err)
		}
	}
	if err := os.MkdirAll(filepath.Join(h.Dir, projects), 0o700); err != nil {
		return err
	}
	for _, p := range s.Projects {
		if p.From != "" {
			err = os.Rename(filepath.Join(dir, p.Name), h.at(p.Name))
		} else {
			err = h.Create(p.Name, "")
		}
		if err != nil {
			return err
		}
		undo = append(undo, func() error { return h.discard(p.Name) })
	}
	owner := s.Users[ownerAt(s.Users)]
	for _, u := range s.Users { // all of them, before the first one
		if u.Name == owner.Name {
			continue
		}
		if err := h.checkAccess(u.access(), nil); err != nil {
			return wrongAt(u.Line, "%s: %w", u.Name, err)
		}
	}
	for _, p := range s.Projects {
		if err := h.changed(ctx, store.Change{Project: p.Name, Action: "project create", Target: p.Name, Detail: p.From}); err != nil {
			return err
		}
		out.Projects = append(out.Projects, p.Name)
	}
	until := time.Now().Add(InviteTime)
	for _, u := range s.Users {
		if u.Name == owner.Name {
			continue
		}
		code, err := h.AddUser(ctx, store.User{Name: u.Name, FullName: u.FullName, Email: u.Email, Access: u.access()})
		if err != nil {
			return err
		}
		undo = append(undo, func() error { return h.Store.DeleteUser(ctx, u.Name) })
		out.Invitations = append(out.Invitations, Invited{u.Name, u.Role, code, until})
	}
	code := NewCode()
	err = h.changing(ctx, store.Change{Action: "owner register", Target: owner.Name, Detail: "by setup.yaml, with a code to choose the password"}, func(ctx context.Context) error {
		return h.Store.InviteOwner(ctx, store.User{Name: owner.Name, FullName: owner.FullName, Email: owner.Email}, hashCode(code), until)
	})
	out.Invitations = append([]Invited{{owner.Name, owner.Role, code, until}}, out.Invitations...)
	return err
}

// discard deletes a project that was made just now.
func (h *Home) discard(name string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	var err error
	if a := h.open[name]; a != nil {
		err = a.close()
		delete(h.open, name)
	}
	return errors.Join(err, os.RemoveAll(h.at(name)))
}

// clone brings a repository. Nothing of it runs here, and no link of it leads to
// another place: what would be a link is only a file with its text.
func clone(ctx context.Context, from, to, token string) error {
	if _, err := exec.LookPath("git"); err != nil {
		return errors.New("the program git, which brings it, is not in this computer: install it first")
	}
	c := exec.CommandContext(ctx, "git", "-c", "protocol.allow=never", "-c", "protocol.https.allow=always",
		"clone", "--quiet", "--no-recurse-submodules", "--template=", "-c", "core.symlinks=false", "--", from, to)
	c.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	if token != "" {
		u, err := url.Parse(from)
		if err != nil {
			return err
		}
		// In the environment, because anybody sees the arguments of a program. Any
		// name goes with a token.
		c.Env = append(c.Env, "GIT_CONFIG_COUNT=2",
			"GIT_CONFIG_KEY_0=http.https://"+u.Host+"/.extraHeader", "GIT_CONFIG_VALUE_0=Authorization: Basic "+base64.StdEncoding.EncodeToString([]byte("x-access-token:"+token)),
			"GIT_CONFIG_KEY_1=http.followRedirects", "GIT_CONFIG_VALUE_1=false")
	}
	var said bytes.Buffer
	c.Stderr = &said
	if err := c.Run(); err != nil {
		text := strings.TrimSpace(said.String())
		if strings.Contains(text, "could not read Username") || strings.Contains(text, "Authentication failed") {
			return errors.New("the repository does not exist, or it is private. Give a token that reads it in the variable CAPIOPS_GIT_TOKEN")
		}
		return fmt.Errorf("git could not bring it: %s", cmp.Or(text, err.Error()))
	}
	if _, err := os.Lstat(filepath.Join(to, files.Private)); err == nil {
		return fmt.Errorf("the repository has the directory %s, which is only of the program: take it out of Git", files.Private)
	}
	if info, err := os.Lstat(filepath.Join(to, project.HostsFile)); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("the repository has no %s in its first directory, so it is not a project of capiops", project.HostsFile)
	}
	return nil
}
