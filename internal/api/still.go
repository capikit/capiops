package api

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// againKey is of a function that says again who asks, as the door did.
type againKey struct{}

// recheck is how often the ones with a long answer are looked at again.
var recheck = 2 * time.Second

// still says, while an answer goes on, whether who asked can have the rest: their
// key or session is good, they have at least this role, and the project is the
// same one. It can be called all the time, because it only looks now and then.
// Without a project, the role is the one in all of them.
func (s *server) still(r *http.Request, least app.Role, a *app.App) func() error {
	again, _ := r.Context().Value(againKey{}).(func() (app.Who, error))
	last := time.Now()
	return func() error {
		if time.Since(last) < recheck {
			return nil
		}
		last = time.Now()
		who := caller(r)
		if again != nil {
			var err error
			if who, err = again(); err != nil {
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
			return fmt.Errorf("%w: this needs the role %s", app.ErrDenied, least)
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
