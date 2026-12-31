package app

import (
	"context"
	"errors"

	"github.com/capikit/capiops/internal/config"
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
	c, err := set(config.Project, a.Dir, a.Dir, name, value)
	if err != nil || c.Before == c.After {
		return err
	}
	return a.changed(ctx, c)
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
