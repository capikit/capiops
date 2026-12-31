package app

import (
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// A schedule on protected hosts runs only as somebody approved it.
func TestScheduleWaits(t *testing.T) {
	h := at(t, t.TempDir(), true)
	h.Central = true
	ctx, log := t.Context(), slog.New(slog.DiscardHandler)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	hosts := func(address string) {
		save(t, filepath.Join(a.Dir, "hosts.yaml"), "hosts: {web1: {address: "+address+", port: 1}}")
	}
	task := func(what string) {
		save(t, filepath.Join(a.Dir, "tasks/x.yaml"), "- {name: clean, hosts: all, steps: [{run: "+what+"}]}")
	}
	hosts("127.0.0.1")
	task("id")
	me := Caller{Role: Admin}
	nightly := store.Schedule{Name: "nightly", Task: "clean", When: "every day at 03:00"}
	if err := a.SaveSchedule(ctx, me, nightly, "", true); err != nil {
		t.Fatal(err)
	}
	// fire is the next time of it, and why it did not run.
	fire := func() string {
		t.Helper()
		x, err := a.scheduleOf(ctx, "nightly")
		if err != nil {
			t.Fatal(err)
		}
		h.runDue(ctx, *x.Next, log)
		a.runs.Wait()
		if x, err = a.scheduleOf(ctx, "nightly"); err != nil {
			t.Fatal(err)
		}
		if (x.Last.State == store.Missed) != (x.Last.Note != "") {
			t.Errorf("%+v", x.Last)
		}
		return x.Last.Note
	}
	ask := func() int64 {
		t.Helper()
		var waits WaitsError
		if err := a.SaveSchedule(ctx, me, nightly, "", false); !errors.As(err, &waits) {
			t.Fatal("it did not wait:", err)
		}
		return waits.ID
	}
	approve := func(id int64) {
		t.Helper()
		if run, err := a.Approve(ctx, me, id); err != nil || run != 0 {
			t.Fatal(run, err)
		}
	}
	misses := func(want string) {
		t.Helper()
		if why := fire(); !strings.Contains(why, want) {
			t.Errorf("%q is not %q", why, want)
		}
	}

	if why := fire(); why != "" {
		t.Fatal(why)
	}
	// One that was there before the setting has to be approved too.
	if err := a.SetSetting(ctx, "approval", "web1"); err != nil {
		t.Fatal(err)
	}
	misses("nobody approved it")
	id := ask()
	misses("still waits for approval")
	approve(id)
	if why := fire(); why != "" {
		t.Error(why)
	}
	all, err := a.Store.Runs(ctx, store.Which{}, 1)
	if err != nil || all[0].Approval != id || all[0].Approver() != "the owner" || all[0].Schedule != "nightly" {
		t.Errorf("%+v %v", all, err)
	}
	if why := fire(); why != "" {
		t.Error("it runs each time, and not only once:", why)
	}

	// Its task, or its host, is not the one that was approved.
	task("uptime")
	misses("changed after it was approved: tasks/x.yaml")
	approve(ask())
	hosts("127.0.0.2")
	misses("changed after it was approved: hosts.yaml (web1)")
	id = ask()
	if err := a.Refuse(ctx, Caller{Name: "maria", Role: Admin}, id, "no"); err != nil {
		t.Fatal(err)
	}
	misses("was not approved (refused)")

	// Nobody answered, and the minute of the schedules ends it.
	id = ask()
	h.runDue(ctx, time.Now().Add(store.ApprovalTime+time.Minute), log)
	if x, err := a.Store.Approval(ctx, id); err != nil || x.State != store.Expired {
		t.Errorf("%+v %v", x, err)
	}
}

// A file that changes in the middle of what was approved is not used.
func TestPinned(t *testing.T) {
	h := at(t, t.TempDir(), true)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	save(t, filepath.Join(a.Dir, "hosts.yaml"), "hosts: {web1: {address: 127.0.0.1, port: 1}}")
	save(t, filepath.Join(a.Dir, "tasks/x.yaml"), "- {name: clean, hosts: all, steps: [{run: id}]}")
	p, err := a.Project()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Task("clean"); err != nil {
		t.Fatal(err)
	}
	p.Pin()
	save(t, filepath.Join(a.Dir, "tasks/x.yaml"), "- {name: clean, hosts: all, steps: [{run: uptime}]}")
	if _, err := p.Task("clean"); err == nil || !strings.Contains(err.Error(), "changed after it was approved") {
		t.Error(err)
	}
}

// After a restart, a request still waits, also while the vault is closed. One
// that was approved before it does not run again.
func TestApprovalAfterRestart(t *testing.T) {
	dir, ctx := t.TempDir(), t.Context()
	open := func() (*Home, *App) {
		t.Helper()
		h := at(t, dir, false)
		h.Central = true
		a, err := h.Project("shop")
		if err != nil {
			t.Fatal(err)
		}
		return h, a
	}
	if err := at(t, dir, false).Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	h, a := open()
	save(t, filepath.Join(a.Dir, "hosts.yaml"), "hosts: {web1: {address: 127.0.0.1, port: 1}}")
	save(t, filepath.Join(a.Dir, "tasks/x.yaml"), "- {name: say, hosts: all, vars: {word: }, steps: [{run: 'echo ${{ word }}'}]}")
	if err := h.Vault.Create(ctx, "a long password for this"); err != nil {
		t.Fatal(err)
	}
	me := Caller{Role: Admin}
	if err := a.SetSetting(ctx, "approval", "web1"); err != nil {
		t.Fatal(err)
	}
	var waits WaitsError
	if _, err := a.Start(ctx, RunRequest{Task: "say", Vars: map[string]string{"word": "hello"}, By: me}); !errors.As(err, &waits) {
		t.Fatal(err)
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}

	h, a = open()
	h.Vault.Forget(ctx)
	if _, err := a.Approve(ctx, me, waits.ID); !errors.Is(err, vault.ErrLocked) || !strings.Contains(err.Error(), "the request still waits") {
		t.Fatal(err)
	}
	if x, err := a.Approval(ctx, waits.ID); err != nil || x.State != store.Waiting {
		t.Fatalf("%+v %v", x, err)
	}
	if err := h.Vault.Open(ctx, "a long password for this"); err != nil {
		t.Fatal(err)
	}
	if run, err := a.Approve(ctx, me, waits.ID); err != nil || run == 0 {
		t.Fatal(run, err)
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}

	_, a = open()
	if _, err := a.Approve(ctx, me, waits.ID); !errors.Is(err, store.ErrDecided) {
		t.Error("it ran again:", err)
	}
	if all, err := a.Store.Runs(ctx, store.Which{}, 5); err != nil || len(all) != 1 {
		t.Errorf("%+v %v", all, err)
	}
}
