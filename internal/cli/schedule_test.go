package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSchedule(t *testing.T) {
	onlyHome(t)
	h, server, print := far(t)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"hosts.yaml": "hosts: {web1: , web2: }", "tasks/x.yaml": "- {name: backup, hosts: all, vars: {days: '7', to: /mnt}, steps: [{run: id}]}"} {
		if err := os.WriteFile(filepath.Join(a.Dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	bad := func(want string, args ...string) {
		t.Helper()
		if out, err := typed(t, "", args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
	good := func(want string, args ...string) {
		t.Helper()
		if out, err := typed(t, "", args...); err != nil || !strings.Contains(out, want) {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
	bad("only for a capiops installed on a server", "schedule", "list")
	if out, err := typed(t, ownerToken+"\n", "login", server, "--name", "office", "--trust", print); err != nil {
		t.Fatal(out, err)
	}
	good("", "use", "shop")
	bad("--task", "schedule", "create", "nightly")
	bad("--when", "schedule", "create", "nightly", "--task", "backup")
	bad("not a time", "schedule", "create", "nightly", "--task", "backup", "--when", "tomorrow")
	bad("no host was given", "schedule", "create", "nightly", "--task", "backup", "--when", "every day at 3:00", "--on", "")
	good("The next time: ", "schedule", "create", "nightly", "--task", "backup", "--when", "every day at 3:00", "--on", "web1", "--var", "days=30", "--var", "to=/srv")
	good("every day at 3:00", "schedules", "ls")
	// The data of a server, for other programs, never has the key.
	for _, line := range []string{"use", "status", "user list", "key list", "schedule list", "schedule show nightly", "project list"} {
		out, err := typed(t, "", append(strings.Fields(line), "-o", "json")...)
		if err != nil || !json.Valid([]byte(out)) || strings.Contains(out, ownerToken) {
			t.Errorf("%s: %q %v", line, out, err)
		}
	}
	good("nightly\n", "schedule", "list", "-o", "jsonpath=$[*].name")
	bad("say what changes", "schedule", "edit", "nightly")
	bad("no host was given", "schedule", "edit", "nightly", "--pause", "--on", " ")
	bad("unknown schedule", "schedule", "edit", "other", "--pause")
	bad("no host was given", "user", "create", "maria", "--role", "operator", "--all-projects", "--on", "")
	// Only what was said changes.
	good("is paused", "schedule", "edit", "nightly", "--pause", "--var", "to=")
	good("days", "schedule", "show", "nightly")
	good("web1", "schedule", "show", "nightly")
	if out, _ := typed(t, "", "schedule", "show", "nightly"); strings.Contains(out, "/srv") || !strings.Contains(out, "paused") {
		t.Error(out)
	}
	good("The next time: ", "schedule", "edit", "nightly", "--resume", "--task-hosts", "--when", "*/20 * * * *")
	good("the ones of the task", "schedule", "show", "nightly")
	good("", "schedule", "delete", "nightly")
	bad("unknown schedule", "schedule", "show", "nightly")
}
