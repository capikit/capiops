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
func (a *App) SaveSchedule(ctx context.Context, x store.Schedule, create bool) error {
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
	if !x.Paused {
		if _, err := a.Plan(ctx, scheduled(x)); err != nil {
			return err
		}
	}
	x.When = times.String()
	next := times.Next(time.Now())
	x.Next = &next
	c := store.Change{Action: "schedule create", Target: x.Name, After: scheduleText(x)}
	if create {
		err = a.Store.AddSchedule(ctx, x)
	} else {
		c.Action = "schedule edit"
		if c.Before, err = a.scheduleNow(ctx, x.Name); err == nil {
			err = a.Store.EditSchedule(ctx, x)
		}
	}
	if err != nil {
		return err
	}
	return a.changed(ctx, c)
}

// DeleteSchedule leaves what it ran in the history.
func (a *App) DeleteSchedule(ctx context.Context, name string) error {
	before, err := a.scheduleNow(ctx, name)
	if err == nil {
		err = a.Store.DeleteSchedule(ctx, name)
	}
	if err != nil {
		return err
	}
	return a.changed(ctx, store.Change{Action: "schedule delete", Target: name, Before: before})
}

func (a *App) scheduleNow(ctx context.Context, name string) (string, error) {
	all, err := a.Store.Schedules(ctx)
	if err != nil {
		return "", err
	}
	for _, x := range all {
		if x.Name == name {
			return scheduleText(x), nil
		}
	}
	return "", store.ErrNotFound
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
	return RunRequest{Task: x.Task, Hosts: x.Hosts, Vars: x.Vars, By: Caller{Role: Admin}, schedule: x.Name}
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
	} else if id, err := a.Start(ctx, scheduled(x)); err != nil {
		why = err.Error()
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
