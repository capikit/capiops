// Package api is where every interface meets: the terminal, the browser and
// the AI all use these routes, with or without a network between them.
package api

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
	"github.com/go-chi/chi/v5"
)

// Error is how every route says that something went wrong.
type Error struct {
	Message string
	Code    string
	Status  int
	// Field is the one that was wrong, of what a person filled in.
	Field string
	// Approval is the request that was made, when nothing ran because it waits.
	Approval int64
	// Uses are the places that need what somebody wanted to delete or replace.
	Uses []project.Use
}

// In JSON it is {"error": {"code", "message"}}, as in capibox and capiflow.
type envelope struct {
	Error struct {
		Code     string        `json:"code"`
		Message  string        `json:"message"`
		Field    string        `json:"field,omitempty"`
		Approval int64         `json:"approval,omitempty"`
		Uses     []project.Use `json:"uses,omitempty"`
	} `json:"error"`
}

func (e Error) MarshalJSON() ([]byte, error) {
	var out envelope
	out.Error.Code, out.Error.Message, out.Error.Field, out.Error.Approval, out.Error.Uses = e.Code, e.Message, e.Field, e.Approval, e.Uses
	return json.Marshal(out)
}

func (e *Error) UnmarshalJSON(b []byte) error {
	var in envelope
	err := json.Unmarshal(b, &in)
	e.Code, e.Message, e.Field, e.Approval, e.Uses = in.Error.Code, in.Error.Message, in.Error.Field, in.Error.Approval, in.Error.Uses
	return err
}

func (e *Error) Error() string { return e.Message }

const (
	CodeLocked   = "vault_locked"
	CodeNoVault  = "no_vault"
	CodePassword = "wrong_password"
	// The change was made, and only its line in the audit is missing.
	CodeUnrecorded = "not_recorded"
	CodeUnsaved    = "not_saved"         // it counts until a restart
	CodeNothing    = "nothing_to_repeat" // and nothing ran
	CodeWaits      = "waits_for_approval"
	// The official modules could not be downloaded. All the rest works.
	CodeOffline = "modules_offline"
	// Something needs the secret, and uses says what.
	CodeUsed = "used"
)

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

// Project is one of the home: a directory with a hosts.yaml.
type Project struct {
	Name string `json:"name"`
	// What the caller can do in it. The hosts and the tasks are of an operator.
	Role app.Role `json:"role,omitempty"`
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

type Password struct {
	Password string `json:"password"`
}

type Value struct {
	Value string `json:"value"`
}

// File is a text of the project. Mark says which version of it was read.
type File struct {
	Text    string `json:"text"`
	Mark    string `json:"mark"`
	Warning string `json:"warning,omitempty"`
}

type Started struct {
	ID int64 `json:"id"`
}

type Planned struct {
	Hosts []string `json:"hosts"`
	// Waits are the protected ones: with any, it waits for another person.
	Waits []string `json:"waits,omitempty"`
}

// server has the routes. In the terminal it answers inside the program; Serve
// puts it on a network.
type server struct {
	home      *app.Home
	log       *slog.Logger
	router    chi.Router
	terminals terminals // that wait for an answer
	agents    *agents   // that come in
	wrong     pace      // the keys that are not good
	signs     signs     // who tries to sign in
	central   bool
}

// New gives every route to who already is inside of this program.
func New(h *app.Home) http.Handler { return newServer(h, slog.New(slog.DiscardHandler)).router }

// handle adds a route, for the ones with the role that the reference says.
func (s *server) handle(route string, do http.HandlerFunc) {
	method, path, _ := strings.Cut(route, " ")
	s.router.With(s.only(route)).Method(method, root+path, do)
}

// on is for the routes that return what to answer, or an error.
func (s *server) on(route string, do func(r *http.Request) (any, error)) {
	s.handle(route, func(w http.ResponseWriter, r *http.Request) {
		out, err := do(r)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		reply(w, http.StatusOK, out)
	})
}

func newServer(h *app.Home, log *slog.Logger) *server {
	s := &server{home: h, log: log, router: chi.NewRouter(), agents: newAgents(), wrong: pace{most: mostWrong, each: time.Second}, signs: newSigns()}
	on := s.on
	s.handle("GET ", s.reference)
	s.handle("GET /reference", s.reference)
	s.users()
	s.projects()
	s.terminalsInside()
	s.agentsInside()
	s.schedules()
	s.approvals()
	s.audit()
	s.modules()
	s.shell()
	on("GET /projects/{project}/hosts", func(r *http.Request) (any, error) {
		a := at(r)
		p, err := a.Project()
		if err != nil {
			return nil, app.Invalid(err)
		}
		if len(p.Hosts) == 0 {
			return []Host{}, nil
		}
		hosts, err := p.Select([]string{"all"})
		if err != nil {
			return nil, err
		}
		facts, err := a.Store.Facts(r.Context())
		if err != nil {
			return nil, err
		}
		protected, err := a.Protected(r.Context(), p)
		if err != nil {
			return nil, err
		}
		out := make([]Host, 0, len(hosts))
		for _, h := range hosts {
			one := Host{Host: h, Protected: protected[h.Name]}
			if f, ok := facts[h.Name]; ok {
				one.Facts, one.Read = f.Values, &f.Updated
			}
			out = append(out, one)
		}
		return out, nil
	})
	on("GET /projects/{project}/tasks", func(r *http.Request) (any, error) {
		a := at(r)
		p, err := a.Project()
		if err != nil {
			return nil, app.Invalid(err)
		}
		by := caller(r).In(a.Name)
		out := []Task{}
		for _, f := range p.Tasks() {
			not := by.Role == app.Operator && !by.Given(f.Name)
			t, err := p.At(f)
			if err != nil {
				out = append(out, Task{Name: f.Name, File: f.File, Line: f.Line, Error: err.Error(), NotGiven: not})
				continue
			}
			out = append(out, Task{Name: f.Name, File: f.File, Line: f.Line, NotGiven: not, Description: t.Description, Hosts: t.Hosts, Sudo: t.Sudo, Vars: t.Vars, Needs: t.Needs(), Steps: t.Outline()})
		}
		return out, nil
	})
	on("GET /projects/{project}/templates", func(r *http.Request) (any, error) {
		a := at(r)
		return (&project.Project{Dir: a.Dir}).Templates(), nil
	})
	on("GET /projects/{project}/templates/{name}", func(r *http.Request) (any, error) {
		a := at(r)
		text, err := (&project.Project{Dir: a.Dir}).FromTemplate(param(r, "name"), r.FormValue("as"))
		if err != nil {
			return nil, app.Invalid(err)
		}
		return File{Text: text}, nil
	})
	on("GET /templates", func(*http.Request) (any, error) { return new(project.Project).Templates(), nil })
	on("GET /templates/{name}", func(r *http.Request) (any, error) {
		text, err := new(project.Project).FromTemplate(param(r, "name"), "")
		if err != nil {
			return nil, app.Invalid(err)
		}
		return File{Text: text}, nil
	})
	on("GET /projects/{project}/files/*", func(r *http.Request) (any, error) {
		a := at(r)
		name := param(r, "*")
		text, mark, err := project.ReadText(a.Dir, name)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%s: %w", name, store.ErrNotFound)
		}
		if err != nil {
			return nil, app.Invalid(err)
		}
		return File{Text: text, Mark: mark}, nil
	})
	on("PUT /projects/{project}/files/*", func(r *http.Request) (any, error) {
		a := at(r)
		var in File
		if err := read(r, &in); err != nil {
			return nil, err
		}
		mark, warning, err := a.WriteFile(r.Context(), param(r, "*"), in.Text, in.Mark)
		return File{Text: in.Text, Mark: mark, Warning: warning}, err
	})

	s.editor()
	// Runs
	on("POST /projects/{project}/plan", func(r *http.Request) (any, error) {
		a := at(r)
		var in app.RunRequest
		if err := read(r, &in); err != nil {
			return nil, err
		}
		in.By = caller(r).In(a.Name)
		job, err := a.Plan(r.Context(), in)
		if err != nil {
			return nil, err
		}
		return Planned{Hosts: job.Hosts, Waits: job.Waits}, nil
	})
	on("POST /projects/{project}/runs", func(r *http.Request) (any, error) {
		a := at(r)
		var in app.RunRequest
		if err := read(r, &in); err != nil {
			return nil, err
		}
		in.By = caller(r).In(a.Name)
		id, err := a.Start(r.Context(), in)
		if err == nil {
			log.Info("execution started", "project", a.Name, "id", id, "by", cmp.Or(in.By.Name, "owner"), "task", cmp.Or(in.Task, "exec"), "check", in.Check)
		}
		return Started{ID: id}, err
	})
	on("GET /projects/{project}/lint", func(r *http.Request) (any, error) { return at(r).Lint(r.Context(), r.URL.Query()["file"]) })
	on("GET /projects/{project}/runs", func(r *http.Request) (any, error) {
		a := at(r)
		limit, err := strconv.Atoi(r.FormValue("limit"))
		if err != nil || limit < 1 || limit > 500 {
			limit = 20
		}
		return a.Store.Runs(r.Context(), store.Which{Task: r.FormValue("task"), Failed: r.FormValue("failed") == "true"}, limit)
	})
	on("GET /projects/{project}/runs/{id}", func(r *http.Request) (any, error) {
		a := at(r)
		id, err := number(r)
		if err != nil {
			return nil, err
		}
		return a.Store.Run(r.Context(), id)
	})
	on("POST /projects/{project}/runs/{id}/cancel", func(r *http.Request) (any, error) {
		a := at(r)
		id, err := number(r)
		if err != nil {
			return nil, err
		}
		return nil, a.Cancel(r.Context(), caller(r).In(a.Name), id)
	})
	s.handle("GET /projects/{project}/runs/{id}/events", s.follow)

	s.secrets()
	on("GET /projects/{project}/settings", func(r *http.Request) (any, error) { return at(r).Settings() })
	on("PUT /projects/{project}/settings/{name}", func(r *http.Request) (any, error) {
		a := at(r)
		var in Value
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, a.SetSetting(r.Context(), param(r, "name"), in.Value)
	})
	// Vault. No route gives the value of a secret back.
	on("GET /vault", func(r *http.Request) (any, error) { return h.Vault.Status(r.Context()) })
	password := func(do func(r *http.Request, password string) error) func(*http.Request) (any, error) {
		return func(r *http.Request) (any, error) {
			var in Password
			if err := read(r, &in); err != nil {
				return nil, err
			}
			return nil, do(r, in.Password)
		}
	}
	on("POST /vault", password(func(r *http.Request, p string) error { return h.CreateVault(r.Context(), p) }))
	on("POST /vault/open", password(func(r *http.Request, p string) error { return h.Vault.Open(r.Context(), p) }))
	on("POST /vault/close", func(r *http.Request) (any, error) { return nil, h.Vault.Close(r.Context()) })
	on("PUT /vault/password", password(func(r *http.Request, p string) error { return h.ChangePassword(r.Context(), p) }))
	on("GET /vault/suggestion", func(*http.Request) (any, error) {
		p, err := app.SuggestPassword()
		return Password{p}, err
	})
	on("GET /settings", func(*http.Request) (any, error) { return h.Settings() })
	on("PUT /settings/{name}", func(r *http.Request) (any, error) {
		var in Value
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, h.SetSetting(r.Context(), param(r, "name"), in.Value)
	})
	s.router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		s.fail(w, r, fmt.Errorf("%s: %w. GET /api/v1 lists the routes", r.URL.Path, store.ErrNotFound))
	})
	s.router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		reply(w, http.StatusMethodNotAllowed, Error{Code: "method_not_allowed", Message: r.URL.Path + " does not take " + r.Method + ". GET /api/v1 lists the routes"})
	})
	return s
}

// follow sends the events of a run as they happen (server-sent events) and, in
// the end, the run itself.
func (s *server) follow(w http.ResponseWriter, r *http.Request) {
	a := at(r)
	id, err := number(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if _, err := a.Store.Run(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	after, _ := strconv.ParseInt(r.FormValue("after"), 10, 64)
	if last, err := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64); err == nil {
		after = last // a browser that connects again
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	flush := http.NewResponseController(w)
	_ = flush.Flush()
	send := func(kind string, id int64, v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		place := ""
		if id > 0 {
			place = fmt.Sprintf("id: %d\n", id)
		}
		if _, err := fmt.Fprintf(w, "event: %s\n%sdata: %s\n\n", kind, place, b); err != nil {
			return err
		}
		return flush.Flush()
	}
	still, left := s.still(r, app.Viewer, a), false
	run, err := a.Follow(r.Context(), id, after, func(e app.Event) error { return send("step", e.ID, e) },
		func(b app.Began) error { return send("began", 0, b) },
		func() error {
			err := still()
			left = err != nil
			return err
		})
	if err != nil {
		// Who left connects again by itself, and the door says why it is closed.
		if r.Context().Err() == nil && !left {
			_ = send("error", 0, Error{Message: err.Error(), Code: "internal"})
		}
		return
	}
	_ = send("end", 0, run)
}

// param is a part of the address. chi gives it as it was written, with the
// %2F, when the address has one.
func param(r *http.Request, name string) string {
	value := chi.URLParam(r, name)
	if r.URL.RawPath == "" {
		return value
	}
	if plain, err := url.PathUnescape(value); err == nil {
		return plain
	}
	return value
}

func number(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(param(r, "id"), 10, 64)
	if err != nil {
		return 0, store.ErrNotFound
	}
	return id, nil
}

func read(r *http.Request, into any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return app.Invalid(fmt.Errorf("invalid request: %w", err))
	}
	return nil
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if v == nil {
		v = struct{}{}
	}
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) fail(w http.ResponseWriter, r *http.Request, err error) {
	e := errorOf(err)
	if e.Status == http.StatusInternalServerError && r.Context().Err() == nil {
		s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "by", caller(r).Name, "error", err)
		if e.Code != CodeUnrecorded && e.Code != CodeUnsaved && !caller(r).Everywhere().Role.Includes(app.Admin) { // it can tell about this computer
			e.Message = "something went wrong: who runs capiops can see what in its log"
		}
	}
	reply(w, e.Status, e)
}

func errorOf(err error) Error {
	e := Error{Message: err.Error(), Code: "internal", Status: http.StatusInternalServerError}
	var invalid app.InvalidError
	var waits app.WaitsError
	var field app.FieldError
	var known *Error
	var used *app.UsedError
	if errors.As(err, &field) {
		e.Field = field.Field
	}
	switch {
	case errors.As(err, &known):
		return *known
	case errors.Is(err, app.ErrSignIn):
		e.Code, e.Status = "wrong_sign_in", http.StatusUnauthorized
	case errors.Is(err, app.ErrCode):
		e.Code, e.Status, e.Field = "wrong_code", http.StatusForbidden, "code"
	case errors.Is(err, store.ErrOwner):
		e.Code, e.Status = "already_setup", http.StatusConflict
	case errors.Is(err, app.ErrRegister):
		e.Code, e.Status = "needs_setup", http.StatusConflict
	case errors.Is(err, app.ErrBusy):
		e.Code, e.Status = "busy", http.StatusServiceUnavailable
	case errors.Is(err, app.ErrUnrecorded):
		e.Code = CodeUnrecorded
	case errors.Is(err, app.ErrUnsaved):
		e.Code = CodeUnsaved
	case errors.Is(err, vault.ErrLocked):
		e.Code, e.Status = CodeLocked, http.StatusLocked
	case errors.Is(err, vault.ErrServer), errors.Is(err, vault.ErrKey), errors.Is(err, vault.ErrAlone):
		e.Code, e.Status = "vault_server", http.StatusConflict
	case errors.Is(err, vault.ErrNoVault):
		e.Code, e.Status = CodeNoVault, http.StatusConflict
	case errors.Is(err, vault.ErrPassword):
		e.Code, e.Status = CodePassword, http.StatusForbidden
	case errors.Is(err, official.ErrOffline):
		e.Code, e.Status = CodeOffline, http.StatusBadGateway
	case errors.Is(err, official.ErrUntrusted):
		e.Code, e.Status = "untrusted", http.StatusConflict
	case errors.As(err, &used):
		e.Code, e.Status, e.Uses = CodeUsed, http.StatusConflict, used.Uses
	case errors.Is(err, project.ErrConflict), errors.Is(err, store.ErrSecretChanged):
		e.Code, e.Status = "conflict", http.StatusConflict
	case errors.As(err, &waits):
		e.Code, e.Status, e.Approval = CodeWaits, http.StatusConflict, waits.ID
	case errors.Is(err, store.ErrDecided):
		e.Code, e.Status = "decided", http.StatusConflict
	case errors.Is(err, app.ErrOutdated):
		e.Code, e.Status = "outdated", http.StatusConflict
	case errors.Is(err, errNoSchedules), errors.Is(err, errNoApprovals):
		e.Code, e.Status = errNotCentral.Code, http.StatusConflict
	case errors.Is(err, errReadOnly):
		e.Code, e.Status = "read_only", http.StatusForbidden
	case errors.Is(err, app.ErrNothing):
		e.Code, e.Status = CodeNothing, http.StatusConflict
	case errors.Is(err, app.ErrDenied):
		e.Code, e.Status = "forbidden", http.StatusForbidden
	case errors.Is(err, vault.ErrExists), errors.Is(err, app.ErrTaken), errors.Is(err, app.ErrKeyTaken), errors.Is(err, store.ErrScheduleTaken), errors.Is(err, app.ErrProjectTaken):
		e.Code, e.Status = "exists", http.StatusConflict
	case errors.Is(err, store.ErrNotFound):
		e.Code, e.Status = "not_found", http.StatusNotFound
	case errors.As(err, &invalid), errors.Is(err, vault.ErrShort):
		e.Code, e.Status = "invalid", http.StatusBadRequest
	}
	return e
}
