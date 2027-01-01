package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/store"
)

// This is the part of Service that is about one project.

func (s *Service) caller(a *App) Caller { return s.by.In(a.Name) }

// Hosts

func (s *Service) Hosts(ctx context.Context, name string) ([]Host, error) {
	return within(ctx, s, "Hosts", name, func(ctx context.Context, a *App) ([]Host, error) {
		p, err := a.Project()
		if err != nil {
			return nil, Invalid(err)
		}
		if len(p.Hosts) == 0 {
			return []Host{}, nil
		}
		hosts, err := p.Select([]string{"all"})
		if err != nil {
			return nil, err
		}
		facts, err := a.Store.Facts(ctx)
		if err != nil {
			return nil, err
		}
		protected, err := a.Protected(ctx, p)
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
}

func (s *Service) AddHost(ctx context.Context, name string, n NewHost) error {
	_, err := within(ctx, s, "AddHost", name, func(ctx context.Context, a *App) (none, error) { return none{}, a.AddHost(ctx, n) })
	return err
}

func (s *Service) Identity(ctx context.Context, name, address string, port int) (remote.Identity, error) {
	return within(ctx, s, "Identity", name, func(ctx context.Context, a *App) (remote.Identity, error) {
		return a.Identity(ctx, NewHost{Address: address, Port: port})
	})
}

func (s *Service) HostIdentity(ctx context.Context, name, host string) (remote.Identity, error) {
	return within(ctx, s, "HostIdentity", name, func(ctx context.Context, a *App) (remote.Identity, error) { return a.HostIdentity(ctx, host) })
}

func (s *Service) TrustHost(ctx context.Context, name, host, fingerprint string) error {
	_, err := within(ctx, s, "TrustHost", name, func(ctx context.Context, a *App) (none, error) { return none{}, a.TrustHost(ctx, host, fingerprint) })
	return err
}

func (s *Service) TryAccess(ctx context.Context, name string, t Try) (*Tried, error) {
	return within(ctx, s, "TryAccess", name, func(ctx context.Context, a *App) (*Tried, error) { return a.TryAccess(ctx, t) })
}

// Files

func (s *Service) Tasks(ctx context.Context, name string) ([]Task, error) {
	return within(ctx, s, "Tasks", name, func(_ context.Context, a *App) ([]Task, error) {
		p, err := a.Project()
		if err != nil {
			return nil, Invalid(err)
		}
		by := s.caller(a)
		out := []Task{}
		for _, f := range p.Tasks() {
			not := by.Role == Operator && !by.Given(f.Name)
			t, err := p.At(f)
			if err != nil {
				out = append(out, Task{Name: f.Name, File: f.File, Line: f.Line, Error: err.Error(), NotGiven: not})
				continue
			}
			out = append(out, Task{Name: f.Name, File: f.File, Line: f.Line, NotGiven: not, Description: t.Description, Hosts: t.Hosts, Sudo: t.Sudo, Vars: t.Vars, Needs: t.Needs(), Steps: t.Outline()})
		}
		return out, nil
	})
}

func (s *Service) File(ctx context.Context, in, name string) (File, error) {
	return within(ctx, s, "File", in, func(_ context.Context, a *App) (File, error) {
		text, mark, err := project.ReadText(a.Dir, name)
		if errors.Is(err, fs.ErrNotExist) {
			return File{}, fmt.Errorf("%s: %w", name, store.ErrNotFound)
		}
		if err != nil {
			return File{}, Invalid(err)
		}
		return File{Text: text, Mark: mark}, nil
	})
}

func (s *Service) SaveFile(ctx context.Context, in, name string, f File) (File, error) {
	return within(ctx, s, "SaveFile", in, func(ctx context.Context, a *App) (File, error) {
		mark, warning, err := a.WriteFile(ctx, name, f.Text, f.Mark)
		return File{Text: f.Text, Mark: mark, Warning: warning}, err
	})
}

func (s *Service) Lint(ctx context.Context, name string, files []string) ([]project.Problem, error) {
	return within(ctx, s, "Lint", name, func(ctx context.Context, a *App) ([]project.Problem, error) { return a.Lint(ctx, files) })
}

func (s *Service) Templates(ctx context.Context, name string) ([]project.Template, error) {
	if name == "" {
		return above(ctx, s, "CommonTemplates", func(context.Context) ([]project.Template, error) { return templates("").Templates(), nil })
	}
	return within(ctx, s, "Templates", name, func(_ context.Context, a *App) ([]project.Template, error) { return templates(a.Dir).Templates(), nil })
}

func (s *Service) Template(ctx context.Context, in, name, as string) (string, error) {
	from := func(dir string) (string, error) {
		text, err := templates(dir).FromTemplate(name, as)
		if err != nil {
			return "", Invalid(err)
		}
		return text, nil
	}
	if in == "" {
		return above(ctx, s, "CommonTemplates", func(context.Context) (string, error) { return from("") })
	}
	return within(ctx, s, "Template", in, func(_ context.Context, a *App) (string, error) { return from(a.Dir) })
}

func (s *Service) Problems(ctx context.Context, name string, o Open) ([]project.Problem, error) {
	return within(ctx, s, "Problems", name, func(ctx context.Context, a *App) ([]project.Problem, error) { return a.problems(ctx, o) })
}

func (s *Service) Complete(ctx context.Context, name string, o Open) ([]Suggestion, error) {
	return within(ctx, s, "Complete", name, func(ctx context.Context, a *App) ([]Suggestion, error) { return a.complete(ctx, o) })
}

func (s *Service) Help(ctx context.Context, name string, o Open) (Help, error) {
	return within(ctx, s, "Help", name, func(ctx context.Context, a *App) (Help, error) { return a.help(ctx, o) })
}

// Modules

func (s *Service) Modules(ctx context.Context, name string, available bool) ([]Module, error) {
	if name == "" {
		return above(ctx, s, "CommonModules", func(ctx context.Context) ([]Module, error) {
			if !available {
				return modulesOf(nil, nil), nil
			}
			l, err := s.home.Official(ctx)
			if err != nil {
				return nil, err
			}
			return modulesOf(nil, s.home.ToInstall(l)), nil
		})
	}
	return within(ctx, s, "Modules", name, func(ctx context.Context, a *App) ([]Module, error) {
		p, err := a.Project()
		if err != nil {
			return nil, Invalid(err)
		}
		var list *official.List
		if available {
			l, err := s.home.Official(ctx)
			if err != nil {
				return nil, err
			}
			list = &l
		}
		states, err := a.ModuleStates(p, list)
		if err != nil {
			return nil, err
		}
		return modulesOf(p, states), nil
	})
}

func (s *Service) OfficialModules(ctx context.Context, name string, ask ModuleAsk) ([]ModuleChange, error) {
	return within(ctx, s, "OfficialModules", name, func(ctx context.Context, a *App) ([]ModuleChange, error) { return a.OfficialModules(ctx, ask) })
}

func (s *Service) ModuleFrom(ctx context.Context, name string, r io.Reader, ask ModuleAsk, act bool, trust string) (ModuleFile, error) {
	return within(ctx, s, "ModuleFrom", name, func(ctx context.Context, a *App) (ModuleFile, error) {
		return a.ModuleFrom(ctx, checked{r, s.still(Admin, a)}, ask, act, trust)
	})
}

func (s *Service) DisableModule(ctx context.Context, in, name string, disabled bool) error {
	_, err := within(ctx, s, "DisableModule", in, func(ctx context.Context, a *App) (none, error) { return none{}, a.DisableModule(ctx, name, disabled) })
	return err
}

func (s *Service) DeleteModule(ctx context.Context, in, name string) error {
	_, err := within(ctx, s, "DeleteModule", in, func(ctx context.Context, a *App) (none, error) { return none{}, a.DeleteModule(ctx, name) })
	return err
}

// Executions

func (s *Service) Plan(ctx context.Context, name string, r RunRequest) (Reach, error) {
	return within(ctx, s, "Plan", name, func(ctx context.Context, a *App) (Reach, error) {
		r.By = s.caller(a)
		job, err := a.Plan(ctx, r)
		if err != nil {
			return Reach{}, err
		}
		return Reach{Hosts: job.Hosts, Waits: job.Waits}, nil
	})
}

func (s *Service) Start(ctx context.Context, name string, r RunRequest) (int64, error) {
	return within(ctx, s, "Start", name, func(ctx context.Context, a *App) (int64, error) {
		r.By = s.caller(a)
		id, err := a.Start(ctx, r)
		if err == nil {
			s.home.Log.Info("execution started", "project", a.Name, "id", id, "by", cmp.Or(r.By.Name, "owner"), "task", cmp.Or(r.Task, "exec"), "check", r.Check)
		}
		return id, err
	})
}

func (s *Service) Runs(ctx context.Context, name string, which store.Which, limit int) ([]store.Run, error) {
	return within(ctx, s, "Runs", name, func(ctx context.Context, a *App) ([]store.Run, error) { return a.Store.Runs(ctx, which, usual(limit)) })
}

func (s *Service) Run(ctx context.Context, name string, id int64) (*store.Run, error) {
	return within(ctx, s, "Run", name, func(ctx context.Context, a *App) (*store.Run, error) { return a.Store.Run(ctx, id) })
}

func (s *Service) Cancel(ctx context.Context, name string, id int64) error {
	_, err := within(ctx, s, "Cancel", name, func(ctx context.Context, a *App) (none, error) { return none{}, a.Cancel(ctx, s.caller(a), id) })
	return err
}

func (s *Service) Follow(ctx context.Context, name string, id, after int64, on func(Event) error, began func(Began) error) (*store.Run, error) {
	return within(ctx, s, "Follow", name, func(ctx context.Context, a *App) (*store.Run, error) {
		return a.Follow(ctx, id, after, on, began, s.still(Viewer, a))
	})
}

// Approvals

var errNoApprovals = errors.New("approvals are only in a capiops that is installed on a server, where another person can say yes")

func (s *Service) Approvals(ctx context.Context, name string, state store.Decision, limit int) ([]store.Approval, error) {
	return central(ctx, s, "Approvals", name, errNoApprovals, func(ctx context.Context, a *App) ([]store.Approval, error) {
		return a.Approvals(ctx, state, usual(limit))
	})
}

func (s *Service) Approval(ctx context.Context, name string, id int64) (*store.Approval, error) {
	return central(ctx, s, "Approval", name, errNoApprovals, func(ctx context.Context, a *App) (*store.Approval, error) { return a.Approval(ctx, id) })
}

func (s *Service) CheckApproval(ctx context.Context, name string, id int64) (int64, error) {
	return central(ctx, s, "CheckApproval", name, errNoApprovals, func(ctx context.Context, a *App) (int64, error) {
		return a.CheckApproval(ctx, s.caller(a), id)
	})
}

func (s *Service) Approve(ctx context.Context, name string, id int64) (int64, error) {
	return central(ctx, s, "Approve", name, errNoApprovals, func(ctx context.Context, a *App) (int64, error) {
		by := s.caller(a)
		run, err := a.Approve(ctx, by, id)
		if err == nil {
			s.home.Log.Info("approved", "project", a.Name, "approval", id, "by", store.Change{By: by.Name}.Who(), "execution", run)
		}
		return run, err
	})
}

func (s *Service) Refuse(ctx context.Context, name string, id int64, why string) error {
	_, err := central(ctx, s, "Refuse", name, errNoApprovals, func(ctx context.Context, a *App) (none, error) {
		return none{}, a.Refuse(ctx, s.caller(a), id, why)
	})
	return err
}

// Schedules

var errNoSchedules = errors.New("schedules are only in a capiops that is installed on a server, because it is always on. On this computer, cron can call `cops run`")

func (s *Service) Schedules(ctx context.Context, name string) ([]store.Schedule, error) {
	return central(ctx, s, "Schedules", name, errNoSchedules, func(ctx context.Context, a *App) ([]store.Schedule, error) { return a.Store.Schedules(ctx) })
}

func (s *Service) SaveSchedule(ctx context.Context, name string, x store.Schedule, reason string, create bool) (int64, error) {
	return central(ctx, s, "SaveSchedule", name, errNoSchedules, func(ctx context.Context, a *App) (int64, error) {
		err := a.SaveSchedule(ctx, s.caller(a), x, reason, create)
		if waits := (WaitsError{}); errors.As(err, &waits) {
			return waits.ID, nil
		}
		return 0, err
	})
}

func (s *Service) DeleteSchedule(ctx context.Context, in, name string) error {
	_, err := central(ctx, s, "DeleteSchedule", in, errNoSchedules, func(ctx context.Context, a *App) (none, error) { return none{}, a.DeleteSchedule(ctx, name) })
	return err
}

// Secrets

func (s *Service) Secrets(ctx context.Context, name string) ([]SecretView, error) {
	return within(ctx, s, "Secrets", name, func(ctx context.Context, a *App) ([]SecretView, error) { return a.Secrets(ctx) })
}

func (s *Service) Secret(ctx context.Context, in, name string) (*SecretView, error) {
	return within(ctx, s, "Secret", in, func(ctx context.Context, a *App) (*SecretView, error) { return a.Secret(ctx, name) })
}

func (s *Service) SaveSecret(ctx context.Context, in, name string, e SecretEdit) (*SecretView, error) {
	return within(ctx, s, "SaveSecret", in, func(ctx context.Context, a *App) (*SecretView, error) { return a.SaveSecret(ctx, s.caller(a), name, e) })
}

func (s *Service) DeleteSecret(ctx context.Context, in, name string, even bool) error {
	_, err := within(ctx, s, "DeleteSecret", in, func(ctx context.Context, a *App) (none, error) { return none{}, a.DeleteSecret(ctx, name, even) })
	return err
}
