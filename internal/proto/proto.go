// Package proto is what the controller (your computer) and the helper (the
// server) say to each other: JSON-RPC 2.0, one message in each line, over SSH.
package proto

import (
	"time"

	"github.com/capikit/capiops/internal/data"
)

const (
	// Open is printed as soon as the connection works, before sudo.
	Open = "CAPIOPS-OPEN"
	// Hello is printed by the bootstrap script, before the helper is sent.
	Hello = "CAPIOPS-HELLO"
	// Send asks for the helper, when the one of an earlier execution is not there.
	Send = "CAPIOPS-SEND"
	// Ready is printed by the helper when it is ready for a Plan.
	Ready = "CAPIOPS-READY"
	// SudoPrompt marks, in stderr, that sudo is waiting for the password.
	SudoPrompt = "[capiops-sudo]"
	// TempPrefix starts the name of the temporary folder on the server.
	TempPrefix = ".capiops."
	// KeepPrefix starts the one where the helper stays, and ends with a user id.
	KeepPrefix = ".capiops-"
)

// Methods. The controller asks the helper for Run, and its answer is the end of
// the plan. Meanwhile the helper notifies each Result and each Debt, and asks for
// File and Build.
const (
	// Alive is how often the controller says it, and Gone is how long the helper
	// waits. It is longer than what ssh waits here, so the helper is never the
	// first to give up in a network that is slow.
	Alive = 20 * time.Second
	Gone  = 2 * time.Minute
)

const (
	MethodRun    = "run"
	MethodBegan  = "began"
	MethodResult = "result"
	MethodFile   = "file"
	MethodBuild  = "build"
	MethodDebt   = "debt"
	MethodHere   = "here"
	MethodFacts  = "facts"
	// MethodAlive is a notification of the controller, that says nothing else than
	// that it is there. A helper that got one stops when nothing more comes.
	MethodAlive = "alive"
)

// Plan is everything one server has to do, sent at once.
type Plan struct {
	Check bool   `json:"check"`
	Trace bool   `json:"trace,omitempty"` // tell each command that is run
	Steps []Step `json:"steps"`
}

// Step is one action, or a group of steps (a project module).
type Step struct {
	ID        int               `json:"id"`
	Name      string            `json:"name"`
	Module    string            `json:"module"`
	If        string            `json:"if,omitempty"`         // shell test; the step runs only when it exits 0
	Item      bool              `json:"item,omitempty"`       // of a loop: the skipped ones are told together
	NeedsRoot string            `json:"needs_root,omitempty"` // the task that says sudo, when the one that runs may not
	IfFields  []Field           `json:"if_fields,omitempty"`  // the saved values that it needs
	IfChanged []int             `json:"if_changed,omitempty"` // runs only when one of these steps changed something
	Always    bool              `json:"always,omitempty"`     // also when one before it failed
	Limit     *Limit            `json:"limit,omitempty"`      // of all that it does, with its group
	Follows   string            `json:"follows,omitempty"`    // their names
	Env       map[string]string `json:"env,omitempty"`
	Save      string            `json:"save,omitempty"` // the place where the output of this one goes
	SaveName  string            `json:"save_name,omitempty"`

	// When something changes here and the run stops before the steps that wait
	// for it, they must still run in the next one.
	Owes    string   `json:"owes,omitempty"`    // the name of that debt
	Owed    bool     `json:"owed,omitempty"`    // there is one, from an earlier run
	Settles []string `json:"settles,omitempty"` // this is the last that waited for these

	// Late asks for the rest of the step when its turn comes, with Build: it
	// needs a saved value. Waits is the answer when that one is not known.
	Late  bool   `json:"late,omitempty"`
	Waits string `json:"waits,omitempty"`

	// Here is done by the controller, when the helper gets to it. Once is a name
	// that is the same in every host, and only the first one does it.
	Here bool   `json:"here,omitempty"`
	Once string `json:"once,omitempty"`

	Empty bool `json:"empty,omitempty"` // a loop without items

	Run       *Run       `json:"run,omitempty"`
	Copy      *Copy      `json:"copy,omitempty"`
	Package   *Package   `json:"package,omitempty"`
	Service   *Service   `json:"service,omitempty"`
	Path      *Path      `json:"path,omitempty"`
	Link      *Link      `json:"link,omitempty"`
	Lines     *Lines     `json:"lines,omitempty"`
	Download  *Download  `json:"download,omitempty"`
	HTTP      *HTTP      `json:"http,omitempty"`
	Archive   *Archive   `json:"archive,omitempty"`
	Git       *Git       `json:"git,omitempty"`
	User      *User      `json:"user,omitempty"`
	UserGroup *UserGroup `json:"user_group,omitempty"`
	Hostname  *Hostname  `json:"hostname,omitempty"`
	Wait      *Wait      `json:"wait,omitempty"`
	Host      *Host      `json:"host,omitempty"` // only here
	Exec      *Exec      `json:"exec,omitempty"`
	Group     []Step     `json:"group,omitempty"`
	Return    *Return    `json:"return,omitempty"` // of the group
}

// Limit is how long something can take. It is never a date: the clocks of the two
// computers can be different.
type Limit struct {
	Text string        `json:"text"` // as it was written, like 10m
	Time time.Duration `json:"time_ns"`
	Of   string        `json:"of,omitempty"` // in a HereRequest, whose time it is
}

// Return is what a task gives back at its end. Without Value, some of it is
// only known by the host: it is asked with Build and this ID.
type Return struct {
	ID    int     `json:"id"`
	Value *string `json:"value,omitempty"`
}

type Run struct {
	Script  string `json:"script"`
	Shown   string `json:"shown,omitempty"`   // as it was written, when it is different
	Creates string `json:"creates,omitempty"` // skip when this path exists
	// ReadOnly is a promise of who wrote it, so --check runs it too.
	ReadOnly bool    `json:"read_only,omitempty"`
	Fields   []Field `json:"fields,omitempty"` // the saved values that it needs
}

// Attributes of a file. What is empty stays as it is.
type Attributes struct {
	Mode  uint32 `json:"mode,omitempty"` // 0 is not given
	Owner string `json:"owner,omitempty"`
	Group string `json:"group,omitempty"`
}

// Copy carries only the digest. The helper asks for the content when it differs.
type Copy struct {
	To     string   `json:"to"`
	SHA256 string   `json:"sha256"`
	Needs  []string `json:"needs,omitempty"` // one of these programs must be on the host
	Attributes
}

// Host is one that the project gets, or loses.
type Host struct {
	Name    string   `json:"name"`
	Address string   `json:"address,omitempty"`
	User    string   `json:"user,omitempty"`
	Port    int      `json:"port,omitempty"`
	Key     string   `json:"key,omitempty"`
	Access  string   `json:"access,omitempty"` // the name of a credential
	Groups  []string `json:"groups,omitempty"`
	Trust   bool     `json:"trust,omitempty"`
	Absent  bool     `json:"absent,omitempty"`
}

type Package struct {
	Names []string `json:"names"`
	State string   `json:"state"` // installed, removed, latest
}

type Service struct {
	Name  string `json:"name"`
	State string `json:"state"`          // running, stopped, restarted, reloaded
	Boot  string `json:"boot,omitempty"` // "", enable, disable
}

// Path is a file or a directory, whose content does not matter.
type Path struct {
	Path      string `json:"path"`
	Directory bool   `json:"directory,omitempty"`
	Absent    bool   `json:"absent,omitempty"`
	Attributes
}

type Link struct {
	Path   string `json:"path"`
	Target string `json:"target,omitempty"`
	Absent bool   `json:"absent,omitempty"`
}

// Lines are some of a file that has others. With a name, two comments mark them.
type Lines struct {
	Path    string   `json:"path"`
	Lines   []string `json:"lines,omitempty"`
	Match   string   `json:"match,omitempty"`
	Name    string   `json:"name,omitempty"`
	Comment string   `json:"comment,omitempty"`
	Absent  bool     `json:"absent,omitempty"`
}

type HTTP struct {
	URL      string   `json:"url"`
	Method   string   `json:"method"`
	Headers  []string `json:"headers,omitempty"`
	Send     bool     `json:"send,omitempty"` // there is a body, that can be empty
	Body     string   `json:"body,omitempty"`
	Expect   []int    `json:"expect,omitempty"`
	Seconds  int      `json:"seconds,omitempty"`
	Insecure bool     `json:"insecure,omitempty"`
	ReadOnly bool     `json:"read_only,omitempty"`
}

type Download struct {
	HTTP
	To     string `json:"to"`
	SHA256 string `json:"sha256,omitempty"`
	Attributes
}

// Archive comes from the controller, by its digest, or is on the host.
type Archive struct {
	SHA256  string `json:"sha256,omitempty"`
	Path    string `json:"path,omitempty"`
	To      string `json:"to"`
	Strip   int    `json:"strip,omitempty"`
	Creates string `json:"creates,omitempty"`
	Attributes
}

type Git struct {
	Repo    string `json:"repo"`
	To      string `json:"to"`
	Version string `json:"version,omitempty"`
}

type User struct {
	Name       string   `json:"name"`
	Absent     bool     `json:"absent,omitempty"`
	Groups     []string `json:"groups,omitempty"`
	SSHKeys    []string `json:"ssh_keys,omitempty"`
	Shell      string   `json:"shell,omitempty"`
	Home       string   `json:"home,omitempty"`
	Comment    string   `json:"comment,omitempty"`
	System     bool     `json:"system,omitempty"`
	RemoveHome bool     `json:"remove_home,omitempty"`
}

type UserGroup struct {
	Name   string `json:"name"`
	Absent bool   `json:"absent,omitempty"`
	System bool   `json:"system,omitempty"`
}

type Hostname struct {
	Name string `json:"name"`
}

// Wait has one of Port, URL and Path.
type Wait struct {
	Port    int    `json:"port,omitempty"`
	Address string `json:"address,omitempty"`
	URL     string `json:"url,omitempty"`
	Path    string `json:"path,omitempty"`
	Seconds int    `json:"seconds"`
}

// Exec is a module that is a program, in any language.
type Exec struct {
	Part string `json:"part,omitempty"` // of the module, when it has them
	// Programs has the digest for each architecture ("amd64"), or for all ("").
	Programs map[string]string `json:"programs"`
	Params   map[string]string `json:"params"`
	Env      map[string]string `json:"env,omitempty"`   // the parameters and the variables of the server
	Check    bool              `json:"check,omitempty"` // it knows how to only look
}

type Status string

const (
	OK      Status = "ok"
	Changed Status = "changed"
	Ran     Status = "ran" // a script ended well; only it knows if something changed
	Skipped Status = "skipped"
	Failed  Status = "failed"
	Unknown Status = "unknown" // check mode cannot tell what a script would do
)

type Result struct {
	ID     int           `json:"id"`
	Name   string        `json:"name"`
	Module string        `json:"module"`
	Status Status        `json:"status"`
	Detail string        `json:"detail,omitempty"`
	Output string        `json:"output,omitempty"`
	Trace  []string      `json:"trace,omitempty"` // what was done behind the step
	Took   time.Duration `json:"took_ns"`
	More   bool          `json:"more,omitempty"` // something failed, and there are steps that run anyway
}

// Piece is how much of a file goes in one message. A file is never whole in
// memory, on any of the two sides.
const Piece = 512 << 10

// FileRequest and File bring a piece of a file, by the digest of all of it.
type FileRequest struct {
	SHA256 string `json:"sha256"`
	From   int64  `json:"from,omitempty"`
}

type File struct {
	Content []byte `json:"content"`
	Size    int64  `json:"size"` // of the whole file
}

// Field is a saved value, or what is inside one, for a script.
type Field struct {
	Name   string      `json:"name"`  // of the variable of the shell
	From   string      `json:"from"`  // as it was written
	Place  string      `json:"place"` // of what was saved
	Path   string      `json:"path,omitempty"`
	Calls  []data.Call `json:"calls,omitempty"`
	Number bool        `json:"number,omitempty"` // it is used in a calculation
}

// BuildRequest asks for a step that was Late. Saved is by place.
type BuildRequest struct {
	ID    int               `json:"id"`
	Saved map[string]string `json:"saved"`
}

// HereRequest asks for a step with Here. Ahead is that --check already saw
// something that would change. Limit has only the time that is left.
type HereRequest struct {
	ID    int               `json:"id"`
	Saved map[string]string `json:"saved"`
	Ahead bool              `json:"ahead,omitempty"`
	Bad   bool              `json:"bad,omitempty"`   // a step already failed
	After int               `json:"after,omitempty"` // steps after this one that run anyway
	Limit *Limit            `json:"limit,omitempty"`
}

// HereResult is only what the helper needs to go on. Value is nil when nothing
// was saved.
type HereResult struct {
	Status Status  `json:"status"`
	Value  *string `json:"value,omitempty"`
}

// Began says which step a host is at. Only who is watching needs it, so it is
// never saved.
type Began struct {
	Name   string `json:"name"`
	Module string `json:"module"`
	Doing  string `json:"doing,omitempty"` // what a module says in the middle of the step
	// Percent is only from the helper to here, where it becomes a part of Doing.
	Percent *int `json:"percent,omitempty"`
}

// Debt begins or ends.
type Debt struct {
	Name string `json:"name"`
	Owed bool   `json:"owed"`
}

// ModuleRequest is what a program module reads from its input, as the params
// of a request for "run".
type ModuleRequest struct {
	Check  bool              `json:"check"`
	Part   string            `json:"part,omitempty"` // of a module that has them
	Params map[string]string `json:"params"`
}

type ModuleResult struct {
	Changed bool           `json:"changed"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data,omitempty"` // for save_as
}

// MethodProgress is what a program module can write before its answer, as many
// times as it wants, to say what it is doing.
const MethodProgress = "progress"

type ModuleProgress struct {
	Message string `json:"message"`
	Percent *int   `json:"percent,omitempty"`
}
