package app

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/config"
)

// On a server, a task runs on the server itself only after a person allows it.
func TestHostsHereOnServer(t *testing.T) {
	h := at(t, t.TempDir(), true)
	ctx := t.Context()
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	save(t, filepath.Join(a.Dir, "hosts.yaml"), "hosts: {web1: {address: 127.0.0.1, port: 1}}")
	save(t, filepath.Join(a.Dir, "tasks/x.yaml"), "- {name: local, hosts: here, steps: [{run: id}]}")
	plan := func(by Caller) (*Planned, error) {
		return a.Plan(ctx, RunRequest{Task: "local", By: by})
	}
	me := Caller{Role: Admin}
	if _, err := plan(me); err == nil || !strings.Contains(err.Error(), "run_here true") {
		t.Error(err)
	}
	if err := h.SetSetting(Asking(ctx, Asker{Agent: true}), config.RunHere, "true"); !errors.Is(err, ErrDenied) {
		t.Error(err)
	}
	if err := h.SetSetting(ctx, config.RunHere, "true"); err != nil {
		t.Fatal(err)
	}
	if job, err := plan(me); err != nil || len(job.Waits) != 0 {
		t.Error(job, err)
	}
	// All the hosts are not this one, for who was given only them.
	if _, err := plan(Caller{Name: "ana", Role: Operator, Tasks: []string{All}, On: []string{All}}); !errors.Is(err, ErrDenied) {
		t.Error(err)
	}
	if err := a.SetSetting(ctx, config.Approval, "all"); err != nil {
		t.Fatal(err)
	}
	if job, err := plan(me); err != nil || strings.Join(job.Waits, " ") != "here" {
		t.Error(job, err)
	}
}
