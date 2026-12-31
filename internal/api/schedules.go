package api

import (
	"errors"
	"net/http"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// Schedule is what is said to create or edit one.
type Schedule struct {
	Name   string            `json:"name,omitempty"`
	Task   string            `json:"task"`
	Hosts  []string          `json:"hosts,omitempty"`
	Vars   map[string]string `json:"vars,omitempty"`
	When   string            `json:"when"`
	Paused bool              `json:"paused,omitempty"`
	// Reason is for who approves it, on protected hosts. It is not kept in it.
	Reason string `json:"reason,omitempty"`
}

func (x Schedule) stored() store.Schedule {
	return store.Schedule{Name: x.Name, Task: x.Task, Hosts: x.Hosts, Vars: x.Vars, When: x.When, Paused: x.Paused}
}

// save says also whether the schedule waits for somebody to approve it.
func save(r *http.Request, in Schedule, create bool) (any, error) {
	a := at(r)
	err := a.SaveSchedule(r.Context(), caller(r).In(a.Name), in.stored(), in.Reason, create)
	if waits := (app.WaitsError{}); errors.As(err, &waits) {
		return Asked{Approval: waits.ID}, nil
	}
	return Asked{}, err
}

// schedules are only in a server, that is there when their time comes.
func (s *server) schedules() {
	on := func(route string, do func(r *http.Request) (any, error)) {
		s.on(route, func(r *http.Request) (any, error) {
			if !s.central {
				return nil, errNoSchedules
			}
			return do(r)
		})
	}
	on("GET /projects/{project}/schedules", func(r *http.Request) (any, error) { return at(r).Store.Schedules(r.Context()) })
	on("POST /projects/{project}/schedules", func(r *http.Request) (any, error) {
		var in Schedule
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return save(r, in, true)
	})
	on("PUT /projects/{project}/schedules/{name}", func(r *http.Request) (any, error) {
		var in Schedule
		if err := read(r, &in); err != nil {
			return nil, err
		}
		name := param(r, "name")
		if in.Name != "" && in.Name != name {
			return nil, app.Invalid(errors.New("the name of a schedule does not change"))
		}
		in.Name = name
		return save(r, in, false)
	})
	on("DELETE /projects/{project}/schedules/{name}", func(r *http.Request) (any, error) {
		return nil, at(r).DeleteSchedule(r.Context(), param(r, "name"))
	})
}

var errNoSchedules = errors.New("schedules are only in a capiops that is installed on a server, because it is always on. On this computer, cron can call `cops run`")
