package app

import (
	"errors"

	"github.com/capikit/capiops/internal/config"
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
func (a *App) SetSetting(name, value string) error {
	return set(config.Project, a.Dir, a.Dir, name, value)
}

func set(which config.Scope, dir, lock, name, value string) error {
	err := config.Set(which, dir, lock, name, value)
	if errors.Is(err, config.ErrInvalid) {
		return Invalid(err)
	}
	return err
}

// InvalidError is a mistake of who asked, not of the program.
type InvalidError struct{ error }

func (e InvalidError) Unwrap() error { return e.error }

func Invalid(err error) error { return InvalidError{err} }
