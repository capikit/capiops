package app

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/capikit/capiops/internal/store"
)

// Recheck is how often the ones with a long answer are looked at again.
var Recheck = 2 * time.Second

// ErrLeft is of somebody that had the beginning of a long answer, and cannot have
// the rest. Why is in it too.
var ErrLeft = errors.New("who asked cannot have the rest")

// still says, while an answer goes on, whether who asked can have the rest: their
// key or session is good, they have at least this role, and the project is the
// same one. It can be called all the time, because it only looks now and then.
// Without a project, the role is the one in all of them.
func (s *Service) still(least Role, a *App) func() error {
	last := time.Now()
	look := func() error {
		if time.Since(last) < Recheck {
			return nil
		}
		last = time.Now()
		who := s.by.Who
		if s.by.Again != nil {
			var err error
			if who, err = s.by.Again(); err != nil {
				return err
			}
		}
		c := who.Everywhere()
		if a != nil {
			now, err := s.home.Project(a.Name)
			if err != nil {
				return err
			}
			if now != a {
				return fmt.Errorf("the project %q: %w", a.Name, store.ErrNotFound)
			}
			c = who.In(a.Name)
		}
		if !c.Role.Includes(least) {
			return denied("this needs the role %s", least)
		}
		return nil
	}
	return func() error {
		if err := look(); err != nil {
			return errors.Join(err, ErrLeft)
		}
		return nil
	}
}

// checked is a file that comes or goes while still says so.
type checked struct {
	io.Reader
	still func() error
}

func (g checked) Read(p []byte) (int, error) {
	if err := g.still(); err != nil {
		return 0, err
	}
	return g.Reader.Read(p)
}
