package app

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// API is all that can be done with capiops, whoever asks: the terminal, the REST
// API and the tools of an AI agent know only this, and nothing of each other.
//
// Two things are one. Service does the work here, with the rules and the roles.
// The client of internal/api asks another capiops for it, over its REST API. Who
// uses one does not know which it has.
//
// What goes wrong is always an *Error, with a code that is the same in both.
type API interface {
	Everything
	Naming
	Projects
	Hosts
	Files
	Modules
	Executions
	Approvals
	Schedules
	Vault
	Secrets
	People
}

// Everything is what is of all projects.
type Everything interface {
	Me(ctx context.Context) (Me, error)
	Status(ctx context.Context) (Status, error)
	HomeSettings(ctx context.Context) ([]config.Setting, error)
	SetHomeSetting(ctx context.Context, name, value string) error
	Changes(ctx context.Context, which AuditAsk) ([]store.Change, error)
	// Who has the backup closes it.
	Backup(ctx context.Context, password, only string) (*Backup, error)
	Restore(ctx context.Context, r io.Reader, password, only string) (Restored, error)
}

// Naming is the name of a server, with a certificate that every browser trusts.
type Naming interface {
	HTTPS(ctx context.Context) (HTTPS, error)
	// SetHTTPS points the name. The certificate takes a minute or two more: HTTPS
	// says when it is there.
	SetHTTPS(ctx context.Context, n NewHTTPS) (HTTPS, error)
	DeleteHTTPS(ctx context.Context) error
	// Company is how the people of a company come in, without the secrets.
	Company(ctx context.Context) (Company, error)
	// SetCompany tries it before it is kept. An empty one takes it out.
	SetCompany(ctx context.Context, n NewCompany) (Company, error)
}

type Projects interface {
	Projects(ctx context.Context) ([]Project, error)
	CreateProject(ctx context.Context, name, dir string) error
	// DeleteProject says where its files still are.
	DeleteProject(ctx context.Context, project string) (dir string, err error)
	Settings(ctx context.Context, project string) ([]config.Setting, error)
	SetSetting(ctx context.Context, project, name, value string) error
}

type Hosts interface {
	Hosts(ctx context.Context, project string) ([]Host, error)
	AddHost(ctx context.Context, project string, n NewHost) error
	// Identity is of a server that is not in the project yet.
	Identity(ctx context.Context, project, address string, port int) (remote.Identity, error)
	HostIdentity(ctx context.Context, project, host string) (remote.Identity, error)
	TrustHost(ctx context.Context, project, host, fingerprint string) error
	TryAccess(ctx context.Context, project string, t Try) (*Tried, error)
}

// Files are the texts of a project: what a person or an agent writes.
type Files interface {
	Tasks(ctx context.Context, project string) ([]Task, error)
	File(ctx context.Context, project, name string) (File, error)
	// SaveFile gives its new mark, and maybe a warning.
	SaveFile(ctx context.Context, project, name string, f File) (File, error)
	// Lint is of some files or, without names, of all.
	Lint(ctx context.Context, project string, files []string) ([]project.Problem, error)
	// Templates are the ones of a project or, without one, the ones of capiops.
	Templates(ctx context.Context, project string) ([]project.Template, error)
	Template(ctx context.Context, project, name, as string) (string, error)
	// These three are about a text that was not saved yet.
	Problems(ctx context.Context, project string, o Open) ([]project.Problem, error)
	Complete(ctx context.Context, project string, o Open) ([]Suggestion, error)
	Help(ctx context.Context, project string, o Open) (Help, error)
}

type Modules interface {
	// Modules are the ones that a step can use. Without a project, what is the same
	// in all of them. With available, also the official ones that can be installed.
	Modules(ctx context.Context, project string, available bool) ([]Module, error)
	OfficialModules(ctx context.Context, project string, ask ModuleAsk) ([]ModuleChange, error)
	// ModuleFrom reads a file. Without act, it only says what is there.
	ModuleFrom(ctx context.Context, project string, r io.Reader, ask ModuleAsk, act bool, trust string) (ModuleFile, error)
	DisableModule(ctx context.Context, project, name string, disabled bool) error
	DeleteModule(ctx context.Context, project, name string) error
}

type Executions interface {
	// Plan connects to nothing.
	Plan(ctx context.Context, project string, r RunRequest) (Reach, error)
	// Start does not wait for the end.
	Start(ctx context.Context, project string, r RunRequest) (id int64, err error)
	Runs(ctx context.Context, project string, which store.Which, limit int) ([]store.Run, error)
	Run(ctx context.Context, project string, id int64) (*store.Run, error)
	Cancel(ctx context.Context, project string, id int64) error
	// Follow tells the events after one of them, until the execution ends. With an
	// error of on or began, it stops.
	Follow(ctx context.Context, project string, id, after int64, on func(Event) error, began func(Began) error) (*store.Run, error)
}

// Approvals are only in a server, as the schedules.
type Approvals interface {
	Approvals(ctx context.Context, project string, state store.Decision, limit int) ([]store.Approval, error)
	Approval(ctx context.Context, project string, id int64) (*store.Approval, error)
	// CheckApproval and Approve give the execution.
	CheckApproval(ctx context.Context, project string, id int64) (run int64, err error)
	Approve(ctx context.Context, project string, id int64) (run int64, err error)
	Refuse(ctx context.Context, project string, id int64, why string) error
}

type Schedules interface {
	Schedules(ctx context.Context, project string) ([]store.Schedule, error)
	// SaveSchedule gives the request that it waits for, if it has to be approved.
	SaveSchedule(ctx context.Context, project string, x store.Schedule, reason string, create bool) (approval int64, err error)
	DeleteSchedule(ctx context.Context, project, name string) error
}

// Vault is the one of all projects.
type Vault interface {
	VaultStatus(ctx context.Context) (vault.Status, error)
	CreateVault(ctx context.Context, password string) error
	OpenVault(ctx context.Context, password string) error
	CloseVault(ctx context.Context) error
	ChangePassword(ctx context.Context, password string) error
	SuggestPassword(ctx context.Context) (string, error)
}

// Secrets are the ones of a project. Nothing here gives back what is secret.
type Secrets interface {
	Secrets(ctx context.Context, project string) ([]SecretView, error)
	Secret(ctx context.Context, project, name string) (*SecretView, error)
	SaveSecret(ctx context.Context, project, name string, e SecretEdit) (*SecretView, error)
	// DeleteSecret stops when something uses it, unless it is even so.
	DeleteSecret(ctx context.Context, project, name string, even bool) error
}

// People are the users, and the keys of who asks.
type People interface {
	Users(ctx context.Context) ([]store.User, error)
	AddUser(ctx context.Context, u store.User) (Invitation, error)
	EditUser(ctx context.Context, u store.User) error
	// EditProfile is also for who it is about.
	EditProfile(ctx context.Context, name string, p store.Profile) error
	// Names are the full ones, by the name of each user.
	Names(ctx context.Context) (map[string]string, error)
	Invite(ctx context.Context, name string) (Invitation, error)
	DeleteUser(ctx context.Context, name string) error
	Keys(ctx context.Context) ([]store.Key, error)
	AddKey(ctx context.Context, name string, readOnly bool) (token string, err error)
	DeleteKey(ctx context.Context, id int64) error
}

// Me is who asks.
type Me struct {
	Who
	// Zone is the one of the clock of this capiops, like -03:00.
	Zone string `json:"zone"`
	// HasPassword is false for who comes in only with the login of the company, and
	// Connected is for who can use it.
	FullName    string `json:"full_name,omitempty"`
	Email       string `json:"email,omitempty"`
	HasPassword bool   `json:"has_password"`
	Connected   bool   `json:"connected"`
}

// Invitation is what an admin gives to who was invited.
type Invitation struct {
	Code    string    `json:"code"`
	Expires time.Time `json:"expires"`
}

// AuditAsk chooses changes. Since and Until are a day, in the clock of capiops,
// or a time as JSON has it.
type AuditAsk struct {
	Project, User, Since, Until string
	Limit                       int
}

// Project is one of the home: a directory with a hosts.yaml.
type Project struct {
	Name string `json:"name"`
	// What the caller can do in it. The hosts and the tasks are of an operator.
	Role Role     `json:"role,omitempty"`
	On   []string `json:"on,omitempty"`
	Runs []string `json:"runs,omitempty"`
	// Vault is whether they look after its secrets, as an admin always does.
	Vault bool `json:"vault,omitempty"`
	// Expiring are the secrets that expired, or are going to in some days, for who
	// looks after them.
	Expiring []Expiring `json:"expiring,omitempty"`
	// Hosts is how many there are, and Error is of files that cannot be read.
	Hosts int    `json:"hosts"`
	Tasks int    `json:"tasks"`
	Error string `json:"error,omitempty"`
	// Dir is where it is, only for an admin of all projects.
	Dir string `json:"dir,omitempty"`
	// Kept says, to the same admin, that its files are only in the data of capiops,
	// so it cannot be taken out of the list.
	Kept bool `json:"kept,omitempty"`
	// Waiting is how many requests have to be approved, or refused.
	Waiting int64 `json:"waiting,omitempty"`
	// Last is the last execution.
	Last *store.Run `json:"last,omitempty"`
}

// Expiring is a secret that asks for attention.
type Expiring struct {
	Name    string    `json:"name"`
	Expires time.Time `json:"expires"`
	Warning string    `json:"warning"`
}

// Host is one of hosts.yaml, with what the last run read from it.
type Host struct {
	*project.Host
	Facts map[string]string `json:"facts,omitempty"`
	Read  *time.Time        `json:"read,omitempty"`
	// Protected is when what runs on it waits for another person to approve it.
	Protected bool `json:"protected,omitempty"`
}

type Task struct {
	Name        string            `json:"name"` // empty when the file does not say it
	File        string            `json:"file"`
	Line        int               `json:"line"`
	Description string            `json:"description,omitempty"`
	Hosts       []string          `json:"hosts,omitempty"`
	Sudo        bool              `json:"sudo,omitempty"`
	Vars        project.Vars      `json:"vars,omitempty"`
	Needs       []string          `json:"needs,omitempty"` // of vars, the ones that must be given
	Steps       []project.Outline `json:"steps,omitempty"`
	Error       string            `json:"error,omitempty"` // of a file that cannot be read
	// NotGiven is for an operator that has only some tasks, and not this one.
	NotGiven bool `json:"not_given,omitempty"`
}

// File is a text of the project. Mark says which version of it was read.
type File struct {
	Text    string `json:"text"`
	Mark    string `json:"mark"`
	Warning string `json:"warning,omitempty"`
}

// Reach is what a request to run would do.
type Reach struct {
	Hosts []string `json:"hosts"`
	// Waits are the protected ones: with any, it waits for another person.
	Waits []string `json:"waits,omitempty"`
}

// SeenModules is Modules, that also works when the official ones cannot be seen:
// then unseen says why, and the others are there.
func SeenModules(ctx context.Context, a API, project string, available bool) (all []Module, unseen, err error) {
	if available {
		if all, unseen = a.Modules(ctx, project, true); unseen == nil {
			return all, nil, nil
		}
	}
	all, err = a.Modules(ctx, project, false)
	return all, unseen, err
}

// SaveTo writes the whole backup, and closes it.
func (b *Backup) SaveTo(w io.Writer) error {
	defer b.Close()
	n, err := io.Copy(w, b)
	if err == nil && n != b.Size {
		err = fmt.Errorf("the file did not come whole")
	}
	return err
}
