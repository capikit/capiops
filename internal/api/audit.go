package api

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// audit only reads. No route changes what is written there.
func (s *server) audit() {
	s.on("GET /audit", func(r *http.Request) (any, error) {
		limit, err := strconv.Atoi(r.FormValue("limit"))
		if err != nil || limit < 1 || limit > 500 {
			limit = 20
		}
		which := store.WhichChanges{Project: r.FormValue("project"), User: r.FormValue("user")}
		if which.Since, err = moment(r, "since", 0); err != nil {
			return nil, err
		}
		if which.Until, err = moment(r, "until", 1); err != nil {
			return nil, err
		}
		return s.home.Changes(r.Context(), caller(r), which, limit)
	})
}

// moment is a time as JSON has it, or only a day, in the clock of capiops. A day
// begins or, with 1, ends there.
func moment(r *http.Request, name string, day int) (time.Time, error) {
	s := r.FormValue(name)
	if s == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation(time.DateOnly, s, time.Local); err == nil {
		return t.AddDate(0, 0, day), nil
	}
	return time.Time{}, app.Invalid(fmt.Errorf("%s has to be a day, like 2026-12-01, or a time, like 2026-12-01T14:00:00Z", name))
}
