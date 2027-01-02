package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// By is who came in, as a door found out. A door only says who it is: what they
// can do is looked at here, the same for all the doors.
type By struct {
	Who
	// Agent is an AI agent that does it for them.
	Agent bool
	// Address is of their computer, when it is not this one.
	Address string
	// Again finds out once more, while a long answer goes on. Without it, they
	// stay the same.
	Again func() (Who, error)
}

// Service is the API of this computer, for who came in.
type Service struct {
	home *Home
	by   By
}

var _ API = (*Service)(nil)

// For is the API for somebody. In the terminal of this computer it is Owner.
func (h *Home) For(by By) *Service { return &Service{h, by} }

type byAgentKey struct{}

// ByAgent marks that an AI agent does what comes with ctx, for the audit.
func ByAgent(ctx context.Context) context.Context { return context.WithValue(ctx, byAgentKey{}, true) }

func IsByAgent(ctx context.Context) bool { return ctx.Value(byAgentKey{}) != nil }

// ErrReadOnly is of a key that only looks.
var ErrReadOnly = errors.New("this key is read-only")

// may is the door keeper: everything goes through it, and it reads rules.go.
func may(method string, c Caller) error {
	rule := RuleOf(method)
	if rule.Least != Anyone && !c.Can(rule.Least) {
		yours := "you have none here"
		if c.Role != "" {
			yours = "yours is " + string(c.Role)
		}
		needs := "the role " + string(rule.Least)
		if rule.Least == Keeper {
			needs = "the role admin, or to look after the vault"
		}
		return denied("this needs %s, and %s", needs, yours)
	}
	if c.ReadOnly && !rule.Reads {
		return ErrReadOnly
	}
	return nil
}

// May says whether they can use a method, in a project or without one. The method
// looks at it again by itself: this is for a door to know before it reads what
// was sent.
func (s *Service) May(ctx context.Context, method, name string) error {
	c := s.by.Everywhere()
	if name != "" {
		c = s.by.In(name)
	}
	var err error
	if name != "" && c.Role == "" {
		err = noProject(name)
	} else {
		err = may(method, c)
	}
	return s.told(ctx, method, name, err)
}

func (s *Service) asking(ctx context.Context) context.Context {
	return Asking(ctx, Asker{Name: s.by.Name, Agent: s.by.Agent || s.by.Who.Agent || IsByAgent(ctx), Address: s.by.Address})
}

// above does something that is of all projects.
func above[T any](ctx context.Context, s *Service, method string, do func(ctx context.Context) (T, error)) (T, error) {
	var out T
	err := may(method, s.by.Everywhere())
	if err == nil {
		out, err = do(s.asking(ctx))
	}
	return out, s.told(ctx, method, "", err)
}

// within does something in a project. Who has nothing to do there is not told
// that it exists.
func within[T any](ctx context.Context, s *Service, method, name string, do func(ctx context.Context, a *App) (T, error)) (T, error) {
	var out T
	a, err := s.project(method, name)
	if err == nil {
		out, err = do(s.asking(ctx), a)
	}
	return out, s.told(ctx, method, name, err)
}

func (s *Service) project(method, name string) (*App, error) {
	c := s.by.In(name)
	if c.Role == "" {
		return nil, noProject(name)
	}
	a, err := s.home.Project(name)
	if err != nil {
		return nil, err
	}
	return a, may(method, c)
}

func noProject(name string) error { return fmt.Errorf("the project %q: %w", name, store.ErrNotFound) }

// central is within, for what only a server has.
func central[T any](ctx context.Context, s *Service, method, name string, without error, do func(ctx context.Context, a *App) (T, error)) (T, error) {
	return within(ctx, s, method, name, func(ctx context.Context, a *App) (T, error) {
		if !s.home.Central {
			var none T
			return none, without
		}
		return do(ctx, a)
	})
}

// none is for what has no answer.
type none = struct{}

// told is what the one who asked hears. What went wrong inside can tell about
// this computer, so only who looks after all of it reads that. The log has it.
func (s *Service) told(ctx context.Context, method, name string, err error) error {
	if err == nil {
		return nil
	}
	e := ErrorOf(err)
	if errors.Is(err, ErrLeft) {
		e.Message = strings.TrimSuffix(e.Message, "\n"+ErrLeft.Error())
		return e
	}
	if !e.Inside() || ctx.Err() != nil {
		return e
	}
	s.home.Log.Error("request failed", "action", method, "project", name, "by", s.by.Name, "error", err)
	if e.Code == CodeInternal && !s.by.Everywhere().Role.Includes(Admin) {
		return &Error{Message: "something went wrong: who runs capiops can see what in its log", Code: e.Code}
	}
	return e
}

// What is of all projects

func (s *Service) Me(ctx context.Context) (Me, error) {
	return above(ctx, s, "Me", func(ctx context.Context) (Me, error) {
		out := Me{Who: s.by.Who, Zone: time.Now().Format("-07:00")}
		if s.by.Name == "" {
			return out, nil
		}
		u, err := s.home.Store.User(ctx, s.by.Name)
		if err != nil {
			return out, err
		}
		ids, err := s.home.Store.Identities(ctx, s.by.Name)
		if err != nil {
			return out, err
		}
		c, _, err := s.home.company(ctx)
		out.FullName, out.Email, out.HasPassword = u.FullName, u.Email, u.HasPassword
		out.Connected = slices.ContainsFunc(ids, func(i store.Identity) bool { return c.has(i.Provider) })
		return out, err
	})
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	return above(ctx, s, "Status", func(ctx context.Context) (Status, error) {
		st, err := s.home.Status(ctx)
		if err != nil {
			return st, err
		}
		// Also for who types in the computer of the server, or in its container:
		// only the vault of a server opens by itself.
		v, err := s.home.Vault.Status(ctx)
		if s.home.Central || v.Alone {
			st.SSHKey = remote.PublicKey()
		}
		return st, err
	})
}

func (s *Service) HomeSettings(ctx context.Context) ([]config.Setting, error) {
	return above(ctx, s, "HomeSettings", func(context.Context) ([]config.Setting, error) { return s.home.Settings() })
}

func (s *Service) SetHomeSetting(ctx context.Context, name, value string) error {
	_, err := above(ctx, s, "SetHomeSetting", func(ctx context.Context) (none, error) { return none{}, s.home.SetSetting(ctx, name, value) })
	return err
}

func (s *Service) HTTPS(ctx context.Context) (HTTPS, error) {
	return above(ctx, s, "HTTPS", s.home.HTTPS)
}

func (s *Service) SetHTTPS(ctx context.Context, n NewHTTPS) (HTTPS, error) {
	return above(ctx, s, "SetHTTPS", func(ctx context.Context) (HTTPS, error) {
		if err := s.home.SetHTTPS(ctx, n); err != nil {
			return HTTPS{}, err
		}
		return s.home.HTTPS(ctx)
	})
}

func (s *Service) DeleteHTTPS(ctx context.Context) error {
	_, err := above(ctx, s, "DeleteHTTPS", func(ctx context.Context) (none, error) { return none{}, s.home.DeleteHTTPS(ctx) })
	return err
}

func (s *Service) Company(ctx context.Context) (Company, error) {
	return above(ctx, s, "Company", s.home.Company)
}

func (s *Service) SetCompany(ctx context.Context, n NewCompany) (Company, error) {
	return above(ctx, s, "SetCompany", func(ctx context.Context) (Company, error) {
		if err := s.home.SetCompany(ctx, n); err != nil {
			return Company{}, err
		}
		return s.home.Company(ctx)
	})
}

func (s *Service) Changes(ctx context.Context, ask AuditAsk) ([]store.Change, error) {
	return above(ctx, s, "Changes", func(ctx context.Context) ([]store.Change, error) {
		which := store.WhichChanges{Project: ask.Project, User: ask.User}
		var err error
		if which.Since, err = moment("since", ask.Since, 0); err != nil {
			return nil, err
		}
		if which.Until, err = moment("until", ask.Until, 1); err != nil {
			return nil, err
		}
		return s.home.Changes(ctx, s.by.Who, which, usual(ask.Limit))
	})
}

// moment is a time as JSON has it, or only a day, in the clock of capiops. A day
// begins or, with 1, ends there.
func moment(name, said string, day int) (time.Time, error) {
	if said == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339, said); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation(time.DateOnly, said, time.Local); err == nil {
		return t.AddDate(0, 0, day), nil
	}
	return time.Time{}, Invalid(fmt.Errorf("%s has to be a day, like 2026-12-01, or a time, like 2026-12-01T14:00:00Z", name))
}

// usual is how many of a list, when nobody says a good number.
func usual(limit int) int {
	if limit < 1 || limit > 500 {
		return 20
	}
	return limit
}

func (s *Service) Backup(ctx context.Context, password, only string) (*Backup, error) {
	return above(ctx, s, "Backup", func(ctx context.Context) (*Backup, error) {
		b, err := s.home.Backup(ctx, password, only)
		if err != nil {
			return nil, err
		}
		b.ReadCloser = struct {
			io.Reader
			io.Closer
		}{checked{b.ReadCloser, s.still(Admin, nil)}, b.ReadCloser}
		return b, nil
	})
}

func (s *Service) Restore(ctx context.Context, r io.Reader, password, only string) (Restored, error) {
	return above(ctx, s, "Restore", func(ctx context.Context) (Restored, error) {
		return s.home.Restore(ctx, checked{r, s.still(Admin, nil)}, password, only)
	})
}

// Projects

func (s *Service) Projects(ctx context.Context) ([]Project, error) {
	return above(ctx, s, "Projects", func(ctx context.Context) ([]Project, error) {
		names, err := s.home.Projects()
		if err != nil {
			return nil, err
		}
		out := []Project{}
		for _, name := range names {
			if s.by.In(name).Role == "" {
				continue
			}
			one, err := s.about(ctx, name)
			if err != nil {
				return nil, err
			}
			out = append(out, one)
		}
		return out, nil
	})
}

// about is a project in the list. One that cannot be opened says so there, and
// the others do not stop.
func (s *Service) about(ctx context.Context, name string) (Project, error) {
	c := s.by.In(name)
	one := Project{Name: name, Role: c.Role, On: c.On, Runs: c.Tasks, Vault: c.Can(Keeper)}
	// Where things are in this computer is of who looks after all of it.
	all := s.by.Everywhere().Role.Includes(Admin)
	one.Kept = all && s.home.Kept(name)
	a, err := s.home.Project(name)
	if err != nil {
		if one.Error = "it cannot be opened: who runs capiops can see why"; all {
			one.Error = err.Error()
		}
		return one, nil
	}
	if all {
		one.Dir = a.Dir
	}
	if p, err := a.Project(); err != nil {
		one.Error = err.Error()
	} else {
		one.Hosts, one.Tasks = len(p.Hosts), len(p.Tasks())
	}
	if one.Vault {
		known, err := a.Store.Secrets(ctx)
		if err != nil {
			return one, err
		}
		for _, x := range known {
			if w := secret.Ends(x.Expires, time.Now()); w != "" {
				one.Expiring = append(one.Expiring, Expiring{Name: x.Name, Expires: *x.Expires, Warning: w})
			}
		}
	}
	if s.home.Central {
		if one.Waiting, err = a.Store.Waits(ctx); err != nil {
			return one, err
		}
	}
	last, err := a.Store.Runs(ctx, store.Which{}, 1)
	if len(last) > 0 {
		one.Last = &last[0]
	}
	return one, err
}

func (s *Service) CreateProject(ctx context.Context, name, dir string) error {
	_, err := above(ctx, s, "CreateProject", func(ctx context.Context) (none, error) { return none{}, s.home.CreateProject(ctx, name, dir) })
	return err
}

// DeleteProject does not open it: one whose files are gone can leave the list.
func (s *Service) DeleteProject(ctx context.Context, name string) (dir string, err error) {
	if c := s.by.In(name); c.Role == "" {
		err = noProject(name)
	} else if err = may("DeleteProject", c); err == nil {
		dir, err = s.home.DeleteProject(s.asking(ctx), name)
	}
	return dir, s.told(ctx, "DeleteProject", name, err)
}

func (s *Service) Settings(ctx context.Context, name string) ([]config.Setting, error) {
	return within(ctx, s, "Settings", name, func(_ context.Context, a *App) ([]config.Setting, error) { return a.Settings() })
}

func (s *Service) SetSetting(ctx context.Context, in, name, value string) error {
	_, err := within(ctx, s, "SetSetting", in, func(ctx context.Context, a *App) (none, error) { return none{}, a.SetSetting(ctx, name, value) })
	return err
}

// The vault

func (s *Service) VaultStatus(ctx context.Context) (vault.Status, error) {
	return above(ctx, s, "VaultStatus", s.home.Vault.Status)
}

func (s *Service) CreateVault(ctx context.Context, password string) error {
	_, err := above(ctx, s, "CreateVault", func(ctx context.Context) (none, error) { return none{}, s.home.CreateVault(ctx, password) })
	return err
}

func (s *Service) OpenVault(ctx context.Context, password string) error {
	_, err := above(ctx, s, "OpenVault", func(ctx context.Context) (none, error) { return none{}, s.home.Vault.Open(ctx, password) })
	return err
}

func (s *Service) CloseVault(ctx context.Context) error {
	_, err := above(ctx, s, "CloseVault", func(ctx context.Context) (none, error) { return none{}, s.home.Vault.Close(ctx) })
	return err
}

func (s *Service) ChangePassword(ctx context.Context, password string) error {
	_, err := above(ctx, s, "ChangePassword", func(ctx context.Context) (none, error) { return none{}, s.home.ChangePassword(ctx, password) })
	return err
}

func (s *Service) SuggestPassword(ctx context.Context) (string, error) {
	return above(ctx, s, "SuggestPassword", func(context.Context) (string, error) { return SuggestPassword() })
}

// People

func (s *Service) Users(ctx context.Context) ([]store.User, error) {
	return above(ctx, s, "Users", s.home.Store.Users)
}

func (s *Service) AddUser(ctx context.Context, u store.User) (Invitation, error) {
	return above(ctx, s, "AddUser", func(ctx context.Context) (Invitation, error) { return invitation(s.home.AddUser(ctx, u)) })
}

func (s *Service) EditUser(ctx context.Context, u store.User) error {
	_, err := above(ctx, s, "EditUser", func(ctx context.Context) (none, error) { return none{}, s.home.EditUser(ctx, u) })
	return err
}

func (s *Service) EditProfile(ctx context.Context, name string, p store.Profile) error {
	_, err := above(ctx, s, "EditProfile", func(ctx context.Context) (none, error) { return none{}, s.home.EditProfile(ctx, s.by.Who, name, p) })
	return err
}

func (s *Service) Names(ctx context.Context) (map[string]string, error) {
	return above(ctx, s, "Names", func(ctx context.Context) (map[string]string, error) { return s.home.Names(ctx, s.by.Who) })
}

func (s *Service) Invite(ctx context.Context, name string) (Invitation, error) {
	return above(ctx, s, "Invite", func(ctx context.Context) (Invitation, error) { return invitation(s.home.Invite(ctx, name)) })
}

func invitation(code string, err error) (Invitation, error) {
	return Invitation{code, time.Now().Add(InviteTime)}, err
}

func (s *Service) DeleteUser(ctx context.Context, name string) error {
	_, err := above(ctx, s, "DeleteUser", func(ctx context.Context) (none, error) { return none{}, s.home.DeleteUser(ctx, name) })
	return err
}

// Keys are of who asks: nobody sees the ones of others.
func (s *Service) Keys(ctx context.Context) ([]store.Key, error) {
	return above(ctx, s, "Keys", func(ctx context.Context) ([]store.Key, error) { return s.home.Keys(ctx, s.by.Who) })
}

func (s *Service) AddKey(ctx context.Context, name string, readOnly bool) (string, error) {
	return above(ctx, s, "AddKey", func(ctx context.Context) (string, error) { return s.home.AddKey(ctx, s.by.Who, name, readOnly) })
}

func (s *Service) DeleteKey(ctx context.Context, id int64) error {
	_, err := above(ctx, s, "DeleteKey", func(ctx context.Context) (none, error) { return none{}, s.home.DeleteKey(ctx, s.by.Who, id) })
	return err
}

// Door is a terminal in a host, for who can open one. It is not in API: only the
// page of a server has it.
type Door struct {
	s *Service
	a *App
}

func (s *Service) Shell(ctx context.Context, name string) (*Door, error) {
	return within(ctx, s, "Shell", name, func(_ context.Context, a *App) (*Door, error) { return &Door{s, a}, nil })
}

func (d *Door) Open(ctx context.Context, host string) (*exec.Cmd, *remote.Session, error) {
	cmd, way, err := d.a.Shell(d.s.asking(ctx), host)
	return cmd, way, d.s.told(ctx, "Shell", d.a.Name, err)
}

// Still says, while it is open, whether they still can.
func (d *Door) Still(ctx context.Context, host string) func() error {
	still := d.s.still(Admin, d.a)
	return func() error {
		err := still()
		if err == nil {
			_, err = d.a.MayOpen(ctx, host)
		}
		return d.s.told(ctx, "Shell", d.a.Name, err)
	}
}

// templates are the ones of a directory or, without one, of capiops.
func templates(dir string) *project.Project { return &project.Project{Dir: dir} }
