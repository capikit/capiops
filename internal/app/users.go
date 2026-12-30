package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
)

// ErrTaken is for the name of a user that exists.
var ErrTaken = errors.New("there is already a user with this name")

// AddUser returns their first key. It is not kept, so this is the only time.
func (h *Home) AddUser(ctx context.Context, u store.User) (token string, err error) {
	if err := project.CheckVar(u.Name); err != nil {
		return "", Invalid(fmt.Errorf("the name of a user: %w", err))
	}
	if err := h.checkAccess(u.Access); err != nil {
		return "", err
	}
	token, k := newKey(u.Name, firstKey, false)
	added, err := h.Store.AddUser(ctx, u, k, Hash(token))
	if err == nil && !added {
		err = ErrTaken
	}
	if err != nil {
		return "", err
	}
	return token, nil
}

func (h *Home) EditUser(ctx context.Context, u store.User) error {
	if err := h.checkAccess(u.Access); err != nil {
		return err
	}
	return h.Store.EditUser(ctx, u)
}

// RenewToken gives a user another key, and all of the ones before stop working.
func (h *Home) RenewToken(ctx context.Context, name string) (token string, err error) {
	token, k := newKey(name, firstKey, false)
	if err := h.Store.ReplaceKeys(ctx, k, Hash(token)); err != nil {
		return "", err
	}
	return token, nil
}

func (h *Home) checkAccess(all []store.Access) error {
	if len(all) == 0 {
		return Invalid(errors.New("say in which project, and with which role"))
	}
	seen := map[string]bool{}
	for _, a := range all {
		if seen[a.Project] {
			return Invalid(fmt.Errorf("the project %q appears twice", a.Project))
		}
		seen[a.Project] = true
		if !slices.Contains(Roles, Role(a.Role)) {
			return Invalid(fmt.Errorf("unknown role %q: use viewer, operator or admin", a.Role))
		}
		if Role(a.Role) != Operator && len(a.On) > 0 {
			return Invalid(errors.New("only an operator has hosts of their own: a viewer runs nothing, and an admin runs everywhere"))
		}
		if Role(a.Role) == Operator && len(a.On) == 0 {
			return Invalid(errors.New("say where the operator can run: hosts, groups or all"))
		}
		if a.Project == All {
			if Role(a.Role) == Operator && !slices.Equal(a.On, []string{"all"}) {
				return Invalid(errors.New("an operator of all projects runs on all hosts: to choose some, give one project at a time"))
			}
			continue
		}
		p, err := h.Project(a.Project)
		if errors.Is(err, store.ErrNotFound) {
			return Invalid(fmt.Errorf("there is no project %q", a.Project))
		}
		if err != nil {
			return Invalid(err)
		}
		if Role(a.Role) != Operator {
			continue
		}
		files, err := p.Project()
		if err != nil {
			return Invalid(err)
		}
		if _, err := files.Select(a.On); err != nil {
			return Invalid(err)
		}
	}
	return nil
}

// Cancel stops a run. An operator stops only the ones that they started.
func (a *App) Cancel(ctx context.Context, by Caller, id int64) error {
	run, err := a.Store.Run(ctx, id)
	if err != nil {
		return err
	}
	if !by.Role.Includes(Admin) && (!by.Role.Includes(Operator) || run.By != by.Name) {
		return denied("only who started it, or an admin, can stop it")
	}
	return a.Store.CancelRun(ctx, id)
}
