package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/when"
)

// A schedule is a thing of a server, and not of a task: the task is the same in
// the computer of a person, where nobody would be there to run it at night.

// late is how much later than its time one still runs, so that a restart of the
// server does not lose it. After that it waits for the next time.
const late = time.Minute

// SaveSchedule makes a schedule, or changes one that exists. What it would run
// is checked now, instead of at night. One that is paused can be about a task
// that is not there anymore.
//
// On protected hosts it is saved, and gives a WaitsError: by asks for another
// person to approve it, and until then it does not run.
func (a *App) SaveSchedule(ctx context.Context, by Caller, x store.Schedule, reason string, create bool) error {
	if !projectName.MatchString(x.Name) {
		return Invalid(fmt.Errorf("%q cannot be the name of a schedule: use lowercase letters, numbers, - and _, as in nightly-backup", x.Name))
	}
	times, err := when.Parse(x.When)
	if err != nil {
		return Invalid(err)
	}
	if x.Task == "" {
		return Invalid(errors.New("say which task it runs"))
	}
	if err := project.CheckTargets(x.Hosts); err != nil {
		return Invalid(err)
	}
	x.When = times.String()
	x.Approval = nil
	old, err := a.scheduleOf(ctx, x.Name)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	if err == nil {
		x.Approval = old.Approval
	}
	asks := false
	r := scheduled(x)
	var job *Planned
	if !x.Paused {
		if job, err = a.Plan(ctx, r); err != nil {
			return err
		}
		if len(job.Waits) > 0 {
			yes, _, err := a.approved(ctx, x, job)
			if err != nil {
				return err
			}
			asks = yes == nil
		}
	}
	next := times.Next(time.Now())
	x.Next = &next
	c := store.Change{Action: "schedule create", Target: x.Name, After: scheduleText(x)}
	if create {
		err = a.Store.AddSchedule(ctx, x)
	} else {
		c.Action = "schedule edit"
		if err = store.ErrNotFound; old != nil {
			c.Before = scheduleText(*old)
			err = a.Store.EditSchedule(ctx, x)
		}
	}
	if err != nil {
		return err
	}
	if err := a.changed(ctx, c); err != nil || !asks {
		return err
	}
	// From here on it is saved, and does not run before somebody approves it.
	r.By, r.Reason = by, reason
	err = a.ask(ctx, r, job)
	if w := (WaitsError{}); errors.As(err, &w) && x.Approval != nil && x.Approval.State == store.Waiting && x.Approval.ID != w.ID {
		return errors.Join(err, a.replaced(ctx, x.Approval.ID, by.Name))
	}
	return err
}

// replaced ends a request about a schedule that is another one now, or is gone.
func (a *App) replaced(ctx context.Context, id int64, by string) error {
	err := a.Store.Decide(ctx, id, store.Outdated, by, "the schedule changed, or was deleted")
	if errors.Is(err, store.ErrDecided) {
		return nil
	}
	return err
}

// DeleteSchedule leaves what it ran in the history.
func (a *App) DeleteSchedule(ctx context.Context, name string) error {
	old, err := a.scheduleOf(ctx, name)
	if err == nil {
		err = a.Store.DeleteSchedule(ctx, name)
	}
	if err != nil {
		return err
	}
	before := scheduleText(*old)
	if old.Approval != nil && old.Approval.State == store.Waiting {
		if err := a.replaced(ctx, old.Approval.ID, askerOf(ctx).Name); err != nil {
			return err
		}
	}
	return a.changed(ctx, store.Change{Action: "schedule delete", Target: name, Before: before})
}

func (a *App) scheduleOf(ctx context.Context, name string) (*store.Schedule, error) {
	all, err := a.Store.Schedules(ctx)
	if err != nil {
		return nil, err
	}
	for _, x := range all {
		if x.Name == name {
			return &x, nil
		}
	}
	return nil, store.ErrNotFound
}

// scheduleText has only the names of the variables: somebody can have written a
// password in one.
func scheduleText(x store.Schedule) string {
	out := x.Task + ", " + x.When
	if len(x.Hosts) > 0 {
		out += ", on " + strings.Join(x.Hosts, ", ")
	}
	if len(x.Vars) > 0 {
		out += ", with the variables " + strings.Join(slices.Sorted(maps.Keys(x.Vars)), ", ")
	}
	if x.Paused {
		out += ", paused"
	}
	return out
}

// scheduled is what one runs. Only an admin makes one, so it can do what an
// admin does.
func scheduled(x store.Schedule) RunRequest {
	return RunRequest{Task: x.Task, Hosts: x.Hosts, Vars: x.Vars, By: Caller{Role: Admin}, schedule: x.Name, when: x.When}
}

// RunSchedules starts what has its time, in all projects, until the end of ctx.
func (h *Home) RunSchedules(ctx context.Context, log *slog.Logger) {
	for {
		h.runDue(ctx, time.Now(), log)
		now := time.Now()
		wait := time.NewTimer(now.Truncate(time.Minute).Add(time.Minute).Sub(now))
		select {
		case <-ctx.Done():
			wait.Stop()
			return
		case <-wait.C:
		}
	}
}

func (h *Home) runDue(ctx context.Context, now time.Time, log *slog.Logger) {
	all, err := h.Projects()
	if err != nil {
		log.Error("could not see the schedules", "error", err)
		return
	}
	for _, name := range all {
		a, err := h.Project(name)
		if err != nil {
			log.Debug("could not see the schedules", "project", name, "error", err)
			continue
		}
		a.expire(ctx, now, log)
		due, err := a.Store.Due(ctx, now)
		if err != nil {
			log.Error("could not see the schedules", "project", name, "error", err)
			continue
		}
		for _, x := range due {
			if err := a.runSchedule(ctx, x, now, log); err != nil && ctx.Err() == nil {
				log.Error("could not run the schedule", "project", name, "schedule", x.Name, "error", err)
			}
		}
	}
}

func (a *App) runSchedule(ctx context.Context, x store.Schedule, now time.Time, log *slog.Logger) error {
	times, err := when.Parse(x.When)
	if err != nil {
		return err
	}
	mine, err := a.Store.Take(ctx, x, times.Next(now))
	if err != nil {
		a.stuck[x.Name] = err // its time stays, and the next minute tries again
		return err
	}
	stuck := a.stuck[x.Name]
	delete(a.stuck, x.Name)
	if !mine {
		return nil
	}
	why := ""
	if now.Sub(*x.Next) > late && stuck != nil {
		why = "the server could not save anything at that time: " + stuck.Error()
	} else if now.Sub(*x.Next) > late {
		why = "the server was closed at that time"
	} else if busy, err := a.Store.Busy(ctx, x.Name); err != nil {
		return err
	} else if busy {
		why = "the execution before it had not ended"
	} else if id, not, err := a.startSchedule(ctx, x); err != nil {
		why = err.Error()
	} else if not != "" {
		why = not
	} else {
		log.Info("execution started", "project", a.Name, "id", id, "schedule", x.Name, "task", x.Task)
		return nil
	}
	log.Warn("the schedule did not run", "project", a.Name, "schedule", x.Name, "why", why)
	keep := 100
	if conf, err := config.Load(config.Project, a.Dir); err == nil {
		keep = conf.GetInt(config.KeepRuns)
	}
	return a.Store.MissRun(ctx, x, why, keep)
}

// startSchedule is Start for a schedule. On protected hosts, it says why not
// when nobody approved it as it is now.
func (a *App) startSchedule(ctx context.Context, x store.Schedule) (id int64, not string, err error) {
	r := scheduled(x)
	job, err := a.Plan(ctx, r)
	if err != nil {
		return 0, "", err
	}
	run := store.Run{}
	if len(job.Waits) > 0 {
		yes, not, err := a.approved(ctx, x, job)
		if err != nil || yes == nil {
			return 0, not, err
		}
		run.Approval, run.ApprovedBy = yes.ID, yes.DecidedBy
	}
	id, err = a.begin(ctx, job, run, r)
	return id, "", err
}
