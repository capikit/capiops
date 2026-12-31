package app

import (
	"database/sql"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/store"
	"github.com/uptrace/bun/driver/sqliteshim"
)

func TestSchedules(t *testing.T) {
	h, _ := newHome(t)
	ctx, log := t.Context(), slog.New(slog.DiscardHandler)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	save(t, filepath.Join(a.Dir, "hosts.yaml"), "hosts: {web1: {address: 127.0.0.1, port: 1}}")
	save(t, filepath.Join(a.Dir, "tasks/x.yaml"), "- {name: clean, hosts: all, vars: {days: }, steps: [{run: \"echo ${{ days }}\"}]}")
	nightly := store.Schedule{Name: "nightly", Task: "clean", When: "every day at 03:00", Vars: map[string]string{"days": "7"}}

	for want, x := range map[string]store.Schedule{
		"cannot be the name": {Name: "A b", Task: "clean", When: nightly.When, Vars: nightly.Vars},
		"not a time":         {Name: "x", Task: "clean", When: "soon", Vars: nightly.Vars},
		"which task":         {Name: "x", When: nightly.When},
		"nope":               {Name: "x", Task: "nope", When: nightly.When},
		"days":               {Name: "x", Task: "clean", When: nightly.When},
		"other":              {Name: "x", Task: "clean", When: nightly.When, Vars: nightly.Vars, Hosts: []string{"other"}},
	} {
		if err := a.SaveSchedule(ctx, Caller{Role: Admin}, x, "", true); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	if err := a.SaveSchedule(ctx, Caller{Role: Admin}, nightly, "", false); err == nil {
		t.Error("changed one that is not there")
	}
	if err := a.SaveSchedule(ctx, Caller{Role: Admin}, nightly, "", true); err != nil {
		t.Fatal(err)
	}
	if err := a.SaveSchedule(ctx, Caller{Role: Admin}, nightly, "", true); err == nil {
		t.Error("the same name twice")
	}

	one := func() store.Schedule {
		t.Helper()
		all, err := a.Store.Schedules(ctx)
		if err != nil || len(all) != 1 {
			t.Fatal(all, err)
		}
		return all[0]
	}
	runs := func() []store.Run {
		t.Helper()
		all, err := a.Store.Runs(ctx, store.Which{}, 100)
		if err != nil {
			t.Fatal(err)
		}
		return all
	}

	// Before its time, nothing. At its time, once.
	first := *one().Next
	h.runDue(ctx, first.Add(-time.Second), log)
	if len(runs()) != 0 {
		t.Fatal("ran before its time")
	}
	h.runDue(ctx, first.Add(time.Second), log)
	h.runDue(ctx, first.Add(2*time.Second), log)
	x := one()
	if len(runs()) != 1 || x.Last == nil || x.Last.Schedule != "nightly" || x.Last.Who() != "the schedule nightly" || x.Last.State == store.Missed {
		t.Fatalf("%+v %+v", runs(), x.Last)
	}
	if !x.Next.After(first) {
		t.Errorf("the next is %s, after %s", x.Next, first)
	}
	a.runs.Wait()

	// The server was closed then: it is not run late, however many times it missed.
	second := *x.Next
	h.runDue(ctx, second.Add(50*time.Hour), log)
	x = one()
	if len(runs()) != 2 || x.Last.State != store.Missed || !strings.Contains(x.Last.Note, "closed") || !x.Last.Started.Equal(second) || !x.Next.After(second.Add(50*time.Hour)) {
		t.Fatalf("%+v %s", x.Last, x.Next)
	}

	// Not on top of itself.
	if _, err := a.Store.StartRun(ctx, store.Run{Schedule: "nightly", Task: "clean", Hosts: []string{"web1"}}, 100); err != nil {
		t.Fatal(err)
	}
	h.runDue(ctx, *x.Next, log)
	if x = one(); !strings.Contains(x.Last.Note, "had not ended") {
		t.Errorf("%+v", x.Last)
	}

	// Its task is gone: the history says so, and it can still be paused.
	if err := a.Store.EndRun(ctx, runs()[1].ID, nil); err != nil {
		t.Fatal(err)
	}
	save(t, filepath.Join(a.Dir, "tasks/x.yaml"), "- {name: other, hosts: all, steps: [{run: id}]}")
	h.runDue(ctx, *x.Next, log)
	if x = one(); x.Last.State != store.Missed || !strings.Contains(x.Last.Note, "clean") {
		t.Errorf("%+v", x.Last)
	}
	nightly.Paused = true
	if err := a.SaveSchedule(ctx, Caller{Role: Admin}, nightly, "", false); err != nil {
		t.Fatal(err)
	}
	before := len(runs())
	h.runDue(ctx, time.Now().AddDate(1, 0, 0), log)
	if x = one(); x.Next != nil || len(runs()) != before {
		t.Errorf("a paused one ran: %+v", x)
	}
	if err := a.Store.DeleteSchedule(ctx, "nightly"); err != nil {
		t.Fatal(err)
	}
	if len(runs()) != before {
		t.Error("its executions went away")
	}
}

// With a full disk nothing is saved. When there is place again, the history says
// how a run ended, and the true reason of a schedule that did not run.
func TestFullDisk(t *testing.T) {
	before := again
	again = 20 * time.Millisecond
	t.Cleanup(func() { again = before })
	h, _ := newHome(t)
	ctx, log := t.Context(), slog.New(slog.DiscardHandler)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	save(t, filepath.Join(a.Dir, "hosts.yaml"), "hosts: {web1: {address: 127.0.0.1, port: 1}}")
	save(t, filepath.Join(a.Dir, "tasks/x.yaml"), "- {name: clean, hosts: all, steps: [{run: id}]}")
	if err := a.SaveSchedule(ctx, Caller{Role: Admin}, store.Schedule{Name: "nightly", Task: "clean", When: "every day at 03:00"}, "", true); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open(sqliteshim.ShimName, "file:"+filepath.Join(a.Dir, files.Private, files.Database)+"?_pragma=busy_timeout(10000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	do := func(text string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, text); err != nil {
			t.Fatal(err)
		}
	}
	do("CREATE TRIGGER full_runs BEFORE UPDATE OF ended ON runs BEGIN SELECT RAISE(ABORT, 'disk is full'); END")
	do("CREATE TRIGGER full_events BEFORE INSERT ON events BEGIN SELECT RAISE(ABORT, 'disk is full'); END")
	do("CREATE TRIGGER full_schedules BEFORE UPDATE ON schedules BEGIN SELECT RAISE(ABORT, 'disk is full'); END")

	id, err := a.Start(ctx, RunRequest{Task: "clean", By: Owner.In("shop")})
	if err != nil {
		t.Fatal(err)
	}
	all, err := a.Store.Schedules(ctx)
	if err != nil {
		t.Fatal(err)
	}
	first := *all[0].Next
	h.runDue(ctx, first, log)
	time.Sleep(5 * again)
	do("DROP TRIGGER full_runs")
	do("DROP TRIGGER full_events")
	do("DROP TRIGGER full_schedules")

	h.runDue(ctx, first.Add(2*time.Minute), log)
	if all, err = a.Store.Schedules(ctx); err != nil || all[0].Last == nil || !strings.Contains(all[0].Last.Note, "disk is full") {
		t.Errorf("%+v %v", all[0].Last, err)
	}
	a.runs.Wait()
	if run, err := a.Store.Run(ctx, id); err != nil || run.State != store.Ended || run.Summary == nil || run.Summary.Unsaved != 1 {
		t.Errorf("%+v %v", run, err)
	}
}
