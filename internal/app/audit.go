package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
)

// The audit is who changed what. All that changes something goes through
// changing or changed, whoever asks for it: the terminal, a browser, a program
// or an AI agent. There is no way to change or delete a line.

// Asker is who a request is of, for the audit.
type Asker struct {
	Name    string // of a user. The owner has none
	Agent   bool   // an AI agent does it, for that one
	Address string // of the computer that asked, when it is by the network
}

type askerKey struct{}

// Asking says who does what comes with ctx. Without it, it is the owner in the
// terminal, that has the directory of the projects.
func Asking(ctx context.Context, a Asker) context.Context {
	return context.WithValue(ctx, askerKey{}, a)
}

// ErrUnrecorded is for a change that is not of the database of the audit, so
// it cannot be taken back.
var ErrUnrecorded = errors.New("the change was made, but it could not be written in the audit: who runs capiops can see why in its log")

// changing does something in the database of the home, together with its line:
// both, or none. do has to use the ctx that it gets.
func (h *Home) changing(ctx context.Context, c store.Change, do func(context.Context) error) error {
	c = signed(ctx, c)
	err := h.Store.WithChange(ctx, &c, h.auditTime(), do)
	if err == nil {
		h.tell(c)
	}
	return err
}

// changed writes what was done in any other place: a file, or the database of
// a project. Who asked can have gone away meanwhile, and it is written anyway.
func (h *Home) changed(ctx context.Context, c store.Change) error {
	c = signed(ctx, c)
	if err := h.Store.AddChange(context.WithoutCancel(ctx), c, h.auditTime()); err != nil {
		h.tell(c, "error", err)
		return ErrUnrecorded
	}
	h.tell(c)
	return nil
}

func (a *App) changed(ctx context.Context, c store.Change) error {
	c.Project = a.Name
	return a.home.changed(ctx, c)
}

func signed(ctx context.Context, c store.Change) store.Change {
	who := askerOf(ctx)
	c.By, c.Agent, c.Address = who.Name, who.Agent, who.Address
	for _, s := range []*string{&c.Target, &c.Before, &c.After, &c.Detail} {
		*s = oneLine(*s)
	}
	return c
}

// oneLine has nothing that could play with a screen or fill the database.
func oneLine(s string) string {
	s = project.Plain(s)
	const most = 4000
	if r := []rune(s); len(r) > most {
		s = string(r[:most]) + "…"
	}
	return s
}

// auditTime is how long a line stays. With a mistake in the settings, nothing is
// deleted.
func (h *Home) auditTime() time.Duration {
	conf, err := config.Load(config.Home, h.Conf)
	if err != nil {
		return 0
	}
	return time.Duration(conf.GetInt(config.AuditDays)) * 24 * time.Hour
}

// tell writes it in the log too, for who takes the log to another place. It is
// there with any log_level: who changes that setting does not hide the rest.
func (h *Home) tell(c store.Change, failed ...any) {
	attrs := []any{"by", c.Who(), "action", c.Action}
	for _, x := range [][2]string{{"project", c.Project}, {"target", c.Target}, {"before", c.Before}, {"after", c.After}, {"detail", c.Detail}, {"address", c.Address}} {
		if x[1] != "" {
			attrs = append(attrs, x[0], x[1])
		}
	}
	if len(failed) > 0 {
		h.Log.Error("a change is not in the audit", append(attrs, failed...)...)
		return
	}
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "change", 0)
	r.Add(attrs...)
	_ = h.Log.Handler().Handle(context.Background(), r)
}

// Changes reads the audit. Who looks after all projects sees all of it, and an
// admin of some projects sees only what is of them.
func (h *Home) Changes(ctx context.Context, by Who, which store.WhichChanges, limit int) ([]store.Change, error) {
	if !by.Everywhere().Role.Includes(Admin) {
		which.In = []string{}
		for _, a := range by.Access {
			if a.Project != All && by.In(a.Project).Role.Includes(Admin) {
				which.In = append(which.In, a.Project)
			}
		}
		if len(which.In) == 0 {
			return nil, denied("only an admin sees the audit")
		}
		if which.Project != "" && by.In(which.Project).Role == "" {
			return nil, fmt.Errorf("the project %q: %w", which.Project, store.ErrNotFound)
		}
		if which.Project != "" && !by.In(which.Project).Role.Includes(Admin) {
			return nil, denied("only an admin of %s sees its audit", which.Project)
		}
	}
	return h.Store.Changes(ctx, which, limit)
}

// accessText is what a user can do, in one line.
func accessText(all []store.Access) string {
	out := make([]string, len(all))
	for i, a := range all {
		out[i] = a.Project + ": " + a.Role
		if len(a.On) > 0 {
			out[i] += " on " + strings.Join(a.On, ", ")
		}
		if len(a.Tasks) > 0 {
			out[i] += ", tasks: " + strings.Join(a.Tasks, ", ")
		}
	}
	return strings.Join(out, "; ")
}

// CreateProject is Create, by somebody.
func (h *Home) CreateProject(ctx context.Context, name, dir string) error {
	if err := h.Create(name, dir); err != nil {
		return err
	}
	c := store.Change{Project: name, Action: "project create", Target: name}
	if dir != "" {
		c.Detail = "in another directory" // which one is only for who looks after this computer
	}
	return h.changed(ctx, c)
}

// DeleteProject takes a project out of the list, and gives the directory where
// its files still are, if they are. One that capiops keeps itself stays: there is
// no other copy of it.
func (h *Home) DeleteProject(ctx context.Context, name string) (dir string, err error) {
	all, err := h.Projects()
	if err != nil {
		return "", err
	}
	if !has(all, name) {
		return "", fmt.Errorf("the project %q: %w", name, store.ErrNotFound)
	}
	if _, err := os.Readlink(h.at(name)); err != nil {
		return "", Invalid(fmt.Errorf("the files, the history and the passwords of %q are only in the data of capiops, so this would delete them for good. If you want that, make a backup and then delete the directory projects/%s there: `cops status` shows where it is", name, name))
	}
	dir, _ = h.Where(name) // empty when it is gone
	if err := os.Remove(h.at(name)); err != nil {
		return "", err
	}
	h.mu.Lock()
	if a := h.open[name]; a != nil {
		h.old = append(h.old, a)
		delete(h.open, name)
	}
	h.mu.Unlock()
	return dir, h.changed(ctx, store.Change{Project: name, Action: "project delete", Target: name})
}

// CreateVault makes it, with its master password.
func (h *Home) CreateVault(ctx context.Context, password string) error {
	return h.changing(ctx, store.Change{Action: "vault init"}, func(ctx context.Context) error { return h.Vault.Create(ctx, password) })
}

func (h *Home) ChangePassword(ctx context.Context, password string) error {
	// Opening it can also change its key, and that is not this change.
	if _, err := h.Vault.Status(ctx); err != nil {
		return err
	}
	return h.changing(ctx, store.Change{Action: "vault password"}, func(ctx context.Context) error { return h.Vault.ChangePassword(ctx, password) })
}

func (a *App) SetSecret(ctx context.Context, name, value string) error {
	if err := a.Vault.Set(ctx, name, value); err != nil {
		return err
	}
	return a.changed(ctx, store.Change{Action: "vault set", Target: name})
}

func (a *App) DeleteSecret(ctx context.Context, name string) error {
	if err := a.Store.DeleteSecret(ctx, name); err != nil {
		return err
	}
	return a.changed(ctx, store.Change{Action: "vault delete", Target: name})
}

// WriteFile writes a text of the project, when mark is still its version.
func (a *App) WriteFile(ctx context.Context, name, text, mark string) (newMark, warning string, err error) {
	if err := a.agentGuard(ctx, name, text); err != nil {
		return "", "", err
	}
	err = a.guarding(ctx, func() (err error) {
		newMark, warning, err = project.WriteText(a.Dir, name, text, mark)
		if errors.Is(err, project.ErrConflict) {
			return err
		}
		if err != nil {
			return Invalid(err)
		}
		if newMark != mark {
			err = a.changed(ctx, store.Change{Action: "file edit", Target: name, Before: mark, After: newMark})
		}
		return err
	})
	return newMark, warning, err
}

// AllowAgent only writes that a person let an agent in. Its key comes later.
func (h *Home) AllowAgent(ctx context.Context, name, address string, readOnly bool) error {
	c := store.Change{Action: "agent allow", Target: name, Detail: "the answer went to " + address}
	if readOnly {
		c.Detail += ", read-only"
	}
	return h.changed(ctx, c)
}
