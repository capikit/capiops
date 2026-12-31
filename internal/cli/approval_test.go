package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

func TestApproval(t *testing.T) {
	onlyHome(t)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte("#!/bin/sh\nfor last; do :; done\nexec sh -c \"$last\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("CAPIOPS_KEEP_HELPER", "false")
	h, server, print := far(t)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"hosts.yaml": "hosts: {web1: {groups: [production]}, test1: }", "config.yaml": "approval: [production]\n",
		"tasks/x.yaml": "- {name: site, hosts: web1, steps: [{run: echo done}]}",
	} {
		if err := os.WriteFile(filepath.Join(a.Dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	bad := func(want string, args ...string) string {
		t.Helper()
		out, err := typed(t, "", args...)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %q %v", args, out, err)
		}
		return out
	}
	good := func(want string, args ...string) {
		t.Helper()
		if out, err := typed(t, "", args...); err != nil || !strings.Contains(out, want) {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
	bad("only for a capiops installed on a server", "approval", "list")
	if out, err := typed(t, ownerToken+"\n", "login", server, "--name", "office", "--trust", print); err != nil {
		t.Fatal(out, err)
	}
	good("", "use", "shop")

	out, err := typed(t, "", "run", "site", "--reason", "a new page")
	if !errors.Is(err, errWaits) || !strings.Contains(out, "as the request 1, because it reaches a protected host: web1") || !strings.Contains(out, "cops approval approve 1") {
		t.Errorf("%q %v", out, err)
	}
	if out, err = typed(t, "", "run", "site", "-o", "json"); !errors.Is(err, errWaits) || !strings.Contains(out, `"state": "waiting"`) {
		t.Errorf("%q %v", out, err)
	}
	good("done", "exec", "test1", "--", "echo done")
	good("a new page", "approval", "show", "1")
	good("site", "approvals", "ls", "--state", "waiting")
	good("yes: what runs there", "host", "show", "web1")
	for _, line := range []string{"approval list", "approval show 1"} {
		out, err := typed(t, "", append(strings.Fields(line), "-o", "json")...)
		if err != nil || !json.Valid([]byte(out)) {
			t.Errorf("%s: %q %v", line, out, err)
		}
	}
	good("1\tsite, by the owner", "__complete", "approval", "approve", "")
	good("refused", "__complete", "approval", "list", "--state", "")
	bad("unknown state", "approval", "list", "--state", "nope")
	bad("only a person approves", "approval", "approve", "1") // without a terminal
	bad("not the number", "approval", "show", "site")
	good("", "approval", "show", "1", "--check")
	good("Request 1 was withdrawn", "approval", "refuse", "1", "--reason", "no")
	good("no", "approval", "show", "1")
	bad("not the number", "approval", "refuse", "nope")

	// --wait ends as the answer is.
	askAgain = 10 * time.Millisecond
	t.Cleanup(func() { askAgain = 2 * time.Second })
	owner := app.Caller{Role: app.Admin}
	answer := func(do func(id int64) error) {
		for t.Context().Err() == nil {
			if all, err := a.Approvals(t.Context(), store.Waiting, 1); err == nil && len(all) == 1 {
				if err := do(all[0].ID); err != nil {
					t.Error(err)
				}
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	go answer(func(id int64) error { _, err := a.Approve(t.Context(), owner, id); return err })
	good("Approved by the owner", "run", "site", "--wait")
	good("approved by the owner (request 2)", "execution", "show")
	go answer(func(id int64) error {
		return a.Refuse(t.Context(), app.Caller{Name: "maria", Role: app.Admin}, id, "on Monday")
	})
	bad("the request 3 is refused: on Monday", "exec", "web1", "--wait", "--", "id")

	good("does not run before an admin approves it", "schedule", "create", "nightly", "--task", "site", "--when", "every day at 03:00")
	good("waiting, request 4", "schedule", "show", "nightly")
	good("", "schedule", "delete", "nightly")
}
