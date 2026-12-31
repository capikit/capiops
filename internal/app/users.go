package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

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
	if err := h.checkAccess(u.Access, nil); err != nil {
		return "", err
	}
	token, k := newKey(u.Name, firstKey, false)
	c := store.Change{Action: "user create", Target: u.Name, After: accessText(u.Access)}
	err = h.changing(ctx, c, func(ctx context.Context) error {
		added, err := h.Store.AddUser(ctx, u, k, Hash(token))
		if err == nil && !added {
			err = ErrTaken
		}
		return err
	})
	if err != nil {
		return "", err
	}
	h.out.set(outUser(u.Name), false) // there was one with this name before
	return token, nil
}

// EditUser changes all of what a user can do.
func (h *Home) EditUser(ctx context.Context, u store.User) error {
	before, err := h.Store.Access(ctx, u.Name)
	if err != nil {
		return err
	}
	if err := h.checkAccess(u.Access, before); err != nil {
		return err
	}
	// The check completed what the request did not say, so this is what is kept.
	c := store.Change{Action: "user edit", Target: u.Name, Before: accessText(before), After: accessText(u.Access)}
	return h.changing(ctx, c, func(ctx context.Context) error { return h.Store.EditUser(ctx, u) })
}

// DeleteUser also ends their keys.
func (h *Home) DeleteUser(ctx context.Context, name string) error {
	before, err := h.Store.Access(ctx, name)
	if err != nil {
		return err
	}
	c := store.Change{Action: "user delete", Target: name, Before: accessText(before)}
	return h.takingBack(ctx, c, outUser(name), func(ctx context.Context) error { return h.Store.DeleteUser(ctx, name) })
}

// RenewToken gives a user another key, and all of the ones before stop working.
func (h *Home) RenewToken(ctx context.Context, name string) (token string, err error) {
	token, k := newKey(name, firstKey, false)
	c, replace := store.Change{Action: "user token", Target: name}, func(ctx context.Context) error { return h.Store.ReplaceKeys(ctx, k, Hash(token)) }
	if who, _ := ctx.Value(askerKey{}).(Asker); who.Name == name {
		err = h.changing(ctx, c, replace) // without the new one, they could not come in to try again
	} else {
		err = h.takingBack(ctx, c, outUser(name), replace)
	}
	if err != nil {
		return "", err
	}
	return token, nil
}

// checkAccess also writes which tasks an operator runs, when nobody said it: the
// ones that they had before in the project, or all for who is new there. A
// program that does not know about the tasks never gives more of them this way.
func (h *Home) checkAccess(all, before []store.Access) error {
	if len(all) == 0 {
		return Invalid(errors.New("say in which project, and with which role"))
	}
	seen := map[string]bool{}
	for i := range all {
		a := &all[i]
		var had []string
		for _, b := range before {
			if b.Project == a.Project && Role(b.Role) == Operator {
				had = b.Tasks
			}
		}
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
		if Role(a.Role) != Operator && len(a.Tasks) > 0 {
			return Invalid(errors.New("only an operator has tasks of their own: a viewer runs nothing, and an admin runs everything"))
		}
		if Role(a.Role) == Operator && len(a.On) == 0 {
			return Invalid(errors.New("say where the operator can run: hosts, groups or all"))
		}
		if Role(a.Role) == Operator {
			if a.Tasks == nil {
				if a.Tasks = had; len(had) == 0 {
					a.Tasks = []string{All}
				}
			}
			if len(a.Tasks) == 0 {
				return Invalid(errors.New("say which tasks the operator can run: their names, or all"))
			}
			if !allTasks(a.Tasks) && slices.Contains(a.Tasks, All) {
				return Invalid(errors.New("all is every task, so it goes alone. To give only a task that has this name, change its name first"))
			}
		}
		if a.Project == All {
			if Role(a.Role) == Operator && !slices.Equal(a.On, []string{"all"}) {
				return Invalid(errors.New("an operator of all projects runs on all hosts: to choose some, give one project at a time"))
			}
			if Role(a.Role) == Operator && !allTasks(a.Tasks) {
				return Invalid(errors.New("an operator of all projects runs all the tasks: to choose some, give one project at a time"))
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
		if err := checkTasks(files, a.Tasks, had); err != nil {
			return Invalid(err)
		}
	}
	return nil
}

// checkTasks refuses a name that no task has, which would be a mistake. One that
// they already had can be of a task that is not there anymore: it does not get
// in the way of changing something else.
func checkTasks(p *project.Project, names, had []string) error {
	if allTasks(names) {
		return nil
	}
	known := []string{}
	for _, t := range p.Tasks() {
		if t.Name != "" && !slices.Contains(known, t.Name) {
			known = append(known, t.Name)
		}
	}
	for _, name := range names {
		if slices.Contains(known, name) || slices.Contains(had, name) {
			continue
		}
		if len(known) == 0 {
			return fmt.Errorf("there is no task %q: the project has none yet", name)
		}
		return fmt.Errorf("there is no task %q (known: %s)", name, strings.Join(known, ", "))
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
	a.mu.Lock()
	stop := a.stops[id]
	a.mu.Unlock()
	if stop != nil { // at once, also when nothing can be written
		stop()
	} else if err := a.Store.CancelRun(ctx, id); err != nil || run.State != store.Running {
		return err
	}
	return a.changed(ctx, store.Change{Action: "execution stop", Target: strconv.FormatInt(id, 10), Detail: cmp.Or(run.Task, "exec")})
}
