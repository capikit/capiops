package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
)

func (a *App) Settings() ([]config.Setting, error) { return settings(config.Project, a.Dir) }

func settings(which config.Scope, dir string) ([]config.Setting, error) {
	s, err := config.Settings(which, dir)
	if err != nil {
		return nil, Invalid(err)
	}
	return s, nil
}

// SetSetting saves one; an empty value goes back to the default.
func (a *App) SetSetting(ctx context.Context, name, value string) error {
	if name == config.Approval {
		if err := a.checkApproval(ctx, value); err != nil {
			return err
		}
	}
	if slices.Contains([]string{config.TaskDirs, config.HostDirs, config.ModuleDirs}, name) {
		all := strings.FieldsFunc(value, func(r rune) bool { return r == ',' })
		for i := range all {
			all[i] = strings.TrimSpace(all[i])
		}
		if err := project.CheckDirs(a.Dir, name, all); err != nil {
			return Invalid(err)
		}
	}
	if name == config.HostDirs && askerOf(ctx).Agent { // the protected hosts can be there
		p, err := a.Project()
		if err != nil {
			return Invalid(err)
		}
		if g, err := a.guardOf(ctx, p); err != nil || g.all || len(g.hosts) > 0 {
			return cmp.Or(err, errAgentGuard)
		}
	}
	return a.guarding(ctx, func() error {
		c, err := set(config.Project, a.Dir, a.Dir, name, value)
		if err != nil || c.Before == c.After {
			return err
		}
		return a.changed(ctx, c)
	})
}

// checkApproval looks at the names of the setting, because one that does not
// exist would make everything wait.
func (a *App) checkApproval(ctx context.Context, value string) error {
	guards, err := a.home.guards(ctx)
	if err != nil {
		return err
	}
	if askerOf(ctx).Agent && guards {
		return errAgentGuard
	}
	names := strings.FieldsFunc(value, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
	if len(names) == 0 {
		return nil
	}
	if !guards {
		return Invalid(errors.New("approval is only for a capiops on a server, where another person can say yes. On your computer there is only you"))
	}
	p, err := a.Project()
	if err == nil {
		_, err = p.Select(names)
	}
	if err != nil {
		return Invalid(fmt.Errorf("%s: %w", config.Approval, err))
	}
	return nil
}

func set(which config.Scope, dir, lock, name, value string) (store.Change, error) {
	before, after, err := config.Set(which, dir, lock, name, value)
	if errors.Is(err, config.ErrInvalid) {
		err = Invalid(err)
	}
	return store.Change{Action: "config edit", Target: name, Before: before, After: after}, err
}

// InvalidError is a mistake of who asked, not of the program.
type InvalidError struct{ error }

func (e InvalidError) Unwrap() error { return e.error }

func Invalid(err error) error { return InvalidError{err} }
