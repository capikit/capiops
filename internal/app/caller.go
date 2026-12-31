package app

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
)

// Role is how much somebody can do. There are only three because whoever runs
// a free command, or writes a task, can already do anything on the hosts.
type Role string

const (
	Viewer   Role = "viewer"
	Operator Role = "operator"
	Admin    Role = "admin"

	// Keeper is not a role: it is who looks after the secrets, which is an admin,
	// or somebody of another role with that mark.
	Keeper Role = "vault"
)

var Roles = []Role{Viewer, Operator, Admin}

// Includes says whether this role can do what another one can. One that does
// not exist can do nothing.
func (r Role) Includes(other Role) bool {
	mine, asked := slices.Index(Roles, r), slices.Index(Roles, other)
	return asked >= 0 && mine >= asked
}

// Who asks for something. The zero value can do nothing.
type Who struct {
	Name string `json:"name"` // of a user. The owner has none in the terminal of the server, or in their own computer
	// Owner does everything, whatever the access says.
	Owner  bool           `json:"owner"`
	Access []store.Access `json:"access"`
	// ReadOnly is of the key: it changes nothing, whatever the role is.
	ReadOnly bool `json:"read_only"`
	// Agent is of a key that opens only the MCP.
	Agent bool `json:"-"`
	// Most is the role that they do not go over, whatever theirs is.
	Most Role `json:"-"`
}

// Owner is who has the directory of the projects and the SSH keys: the terminal
// of that computer, where nobody signs in. The owner of a server that comes in by
// the network has a name.
var Owner = Who{Owner: true, Access: []store.Access{}}

func whoIs(u store.User) Who { return Who{Name: u.Name, Owner: u.Owner, Access: u.Access} }

// In is what they can do in a project. What was said of it is worth more than
// what was said of all.
func (w Who) In(project string) Caller {
	c := Caller{Name: w.Name, Owner: w.Owner, ReadOnly: w.ReadOnly}
	if w.Owner {
		c.Role = Admin
		return c.upTo(w.Most)
	}
	for _, name := range []string{project, All} {
		for _, a := range w.Access {
			if a.Project == name && c.Role == "" {
				c.Role, c.On, c.Tasks, c.Vault = Role(a.Role), a.On, a.Tasks, a.KeepsVault()
			}
		}
	}
	return c.upTo(w.Most)
}

// upTo leaves the caller with at most this role.
func (c Caller) upTo(most Role) Caller {
	if most != "" && most != Admin { // looking after the secrets is more than any other role
		c.Vault = false
	}
	if most == "" || most.Includes(c.Role) || c.Role == "" {
		return c
	}
	if c.Role == Admin { // of whom nobody says where, or what
		c.On, c.Tasks = []string{"all"}, []string{All}
	}
	c.Role = most
	return c
}

// Everywhere is what they can do with what is of all projects.
func (w Who) Everywhere() Caller { return w.In(All) }

// Caller is who asks for something in a project.
type Caller struct {
	Name     string
	Owner    bool
	Role     Role // empty is no access
	On       []string
	Tasks    []string // of an operator. With none, they run none
	ReadOnly bool
	Vault    bool // they look after the secrets, and never see a value
}

// Can says whether they reach what asks for a role, or for who looks after the
// secrets.
func (c Caller) Can(least Role) bool {
	if least == Keeper {
		return c.Role.Includes(Admin) || c.Vault && c.Role.Includes(Viewer)
	}
	return c.Role.Includes(least)
}

// Given says whether the caller was given a task, by its name as it is now.
func (c Caller) Given(task string) bool {
	return c.Role.Includes(Admin) || c.Role.Includes(Operator) && (allTasks(c.Tasks) || slices.Contains(c.Tasks, task))
}

// allTasks is only for the word alone: checkAccess refuses it among others.
func allTasks(names []string) bool { return len(names) == 1 && names[0] == All }

// ErrDenied is for what the role does not reach.
var ErrDenied = errors.New("not allowed")

func denied(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrDenied, fmt.Sprintf(format, args...))
}

// may says whether the caller can run this. An operator runs what an admin
// wrote, as it was written, and only what and where it was allowed. What another
// task does as a step of this one is a part of it.
func (c Caller) may(p *project.Project, t *project.Task, r RunRequest) error {
	if c.Role.Includes(Admin) {
		return nil
	}
	if !c.Role.Includes(Operator) {
		return denied("a %s cannot run anything", c.Role)
	}
	switch {
	case r.Command != "":
		return denied("an operator runs only the tasks of the project")
	case len(c.Tasks) == 0:
		return denied("no task was given to %s", c.Name)
	case !c.Given(t.Name):
		return denied("%s cannot run the task %q, only: %s", c.Name, t.Name, strings.Join(c.Tasks, ", "))
	case r.SSHConfig != "":
		return denied("only an admin chooses the ssh_config")
	case (r.Sudo || r.SudoPassword != "") && !t.Sudo:
		return denied("the task %q does not run as root", t.Name)
	}
	for name, value := range r.Vars {
		if !slices.Contains(t.Needs(), name) {
			return denied("an operator gives only the variables without a value, and %s has one, or is not of the task", name)
		}
		if strings.Contains(value, "${{") {
			return denied("the value of %s cannot have ${{ }}", name)
		}
	}
	targets := r.Hosts
	if len(targets) == 0 {
		targets = t.Hosts
	}
	if len(targets) == 0 {
		return nil // Prepare says what is missing
	}
	asked, err := p.Select(targets)
	if err != nil {
		return Invalid(err)
	}
	if len(c.On) == 0 {
		return denied("no host was given to %s", c.Name)
	}
	mine, err := p.Select(c.On)
	if err != nil {
		return denied("the hosts of %s have to be reviewed: %v", c.Name, err)
	}
	for _, h := range asked {
		if !slices.ContainsFunc(mine, func(m *project.Host) bool { return m.Name == h.Name }) {
			return denied("%s cannot run on %s", c.Name, h.Name)
		}
	}
	return nil
}
