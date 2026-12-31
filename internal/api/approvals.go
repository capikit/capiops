package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// Reason is why somebody refuses a request.
type Reason struct {
	Reason string `json:"reason,omitempty"`
}

// Asked is the number of the request that something waits for, if it does.
type Asked struct {
	Approval int64 `json:"approval,omitempty"`
}

var errNoApprovals = errors.New("approvals are only in a capiops that is installed on a server, where another person can say yes")

// approvals are only in a server, as the schedules. No tool of the MCP calls the
// routes that answer one, and an agent that finds them is refused.
func (s *server) approvals() {
	on := func(route string, do func(r *http.Request, a *app.App) (any, error)) {
		s.on(strings.Replace(route, " ", " "+inProject, 1), func(r *http.Request) (any, error) {
			if !s.central {
				return nil, errNoApprovals
			}
			return do(r, at(r))
		})
	}
	// one also has the number of the request.
	one := func(route string, do func(r *http.Request, a *app.App, id int64) (any, error)) {
		on(route, func(r *http.Request, a *app.App) (any, error) {
			id, err := number(r)
			if err != nil {
				return nil, err
			}
			return do(r, a, id)
		})
	}
	on("GET /approvals", func(r *http.Request, a *app.App) (any, error) {
		limit, err := strconv.Atoi(r.FormValue("limit"))
		if err != nil || limit < 1 || limit > 500 {
			limit = 20
		}
		return a.Approvals(r.Context(), store.Decision(r.FormValue("state")), limit)
	})
	one("GET /approvals/{id}", func(r *http.Request, a *app.App, id int64) (any, error) { return a.Approval(r.Context(), id) })
	one("POST /approvals/{id}/check", func(r *http.Request, a *app.App, id int64) (any, error) {
		run, err := a.CheckApproval(r.Context(), caller(r).In(a.Name), id)
		return Started{ID: run}, err
	})
	one("POST /approvals/{id}/approve", func(r *http.Request, a *app.App, id int64) (any, error) {
		by := caller(r).In(a.Name)
		run, err := a.Approve(r.Context(), by, id)
		if err == nil {
			s.log.Info("approved", "project", a.Name, "approval", id, "by", store.Change{By: by.Name}.Who(), "execution", run)
		}
		return Started{ID: run}, err
	})
	one("POST /approvals/{id}/refuse", func(r *http.Request, a *app.App, id int64) (any, error) {
		var in Reason
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, a.Refuse(r.Context(), caller(r).In(a.Name), id, in.Reason)
	})
}
