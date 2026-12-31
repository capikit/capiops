package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
)

func TestUserTasks(t *testing.T) {
	onlyHome(t)
	h, server, print := far(t)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"hosts.yaml": "hosts: {web1: , web2: }", "tasks/x.yaml": "- {name: restart nginx, description: Again, hosts: all, steps: [{run: id}]}\n- {name: check-disk, hosts: all, steps: [{run: id}]}\n- {name: deploy, hosts: all, steps: [{run: id}]}\n"} {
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
	good := func(want string, args ...string) string {
		t.Helper()
		out, err := typed(t, "", args...)
		if err != nil || !strings.Contains(out, want) {
			t.Errorf("%v: %q %v", args, out, err)
		}
		return out
	}
	tasks := func(want string) {
		t.Helper()
		if got := good("", "user", "list", "-o", "jsonpath=$[0].access[0].tasks[*]"); strings.TrimSpace(got) != want {
			t.Errorf("%q, not %q", got, want)
		}
	}
	if out, err := typed(t, ownerToken+"\n", "login", server, "--name", "office", "--trust", print); err != nil {
		t.Fatal(out, err)
	}
	good("", "use", "shop")
	create := []string{"user", "create", "maria", "--role", "operator", "--on", "web1"}
	for _, empty := range []string{"", " ", ",", " \n"} {
		bad("no task was given", append(create, "--tasks", empty)...)
	}
	bad("no task was given", append(create, "--tasks", "check-disk", "--tasks", "")...)
	bad(`no task "nope"`, append(create, "--tasks", "nope")...)
	bad("only an operator has tasks", "user", "create", "maria", "--role", "viewer", "--tasks", "check-disk")
	bad("only an operator has tasks", "user", "create", "maria", "--role", "admin", "--tasks", "all")
	good("", append(create, "--tasks", "restart nginx, check-disk")...)
	tasks("restart nginx\ncheck-disk")
	good("restart nginx, check-disk", "user", "list")

	// Only what was said changes.
	good("", "user", "edit", "maria", "--on", "web2")
	tasks("restart nginx\ncheck-disk")
	bad("no task was given", "user", "edit", "maria", "--tasks", "")
	bad("say what changes", "user", "edit", "maria")
	good("", "user", "edit", "maria", "--tasks", "all")
	tasks("all")
	good("", "user", "edit", "maria", "--tasks", "check-disk")
	tasks("check-disk")
	good("web2", "user", "list")

	for typing, want := range map[string]string{"": "all\tevery task", "check-disk,": "check-disk,restart nginx\tAgain"} {
		if out := good(want, "__complete", "user", "edit", "maria", "--tasks", typing); typing != "" && strings.Contains(out, "check-disk,check-disk") {
			t.Error(out)
		}
	}

	// A viewer has none, and who is an operator again starts with what is said.
	good("", "user", "edit", "maria", "--role", "viewer")
	tasks("")
	good("", "user", "edit", "maria", "--role", "operator", "--on", "web2", "--tasks", "check-disk")
	tasks("check-disk")

	// To look after the vault is given, stays with other changes, and is taken back.
	vault := func(want string) {
		t.Helper()
		if got := good("", "user", "list", "-o", "jsonpath=$[0].access[0].vault"); strings.TrimSpace(got) != want {
			t.Errorf("%q, not %q", got, want)
		}
	}
	vault("")
	good("", "user", "edit", "maria", "--vault")
	good("", "user", "edit", "maria", "--on", "web2")
	vault("true")
	bad("already looks after the vault", "user", "edit", "maria", "--role", "admin", "--vault")
	good("", "user", "edit", "maria", "--vault=false")
	vault("")

	// As Maria, the terminal gets the same answer as everybody.
	if out := good("I have a code", "user", "invite", "maria"); !strings.Contains(out, server) || strings.Contains(out, "#") {
		t.Error(out)
	}
	good("invited", "user", "list")
	token, err := h.AddKey(t.Context(), app.Who{Name: "maria"}, "laptop", false)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := typed(t, token+"\n", "login", server, "--name", "maria", "--trust", print, "--with-token"); err != nil {
		t.Fatal(out, err)
	}
	good("", "use", "shop")
	for _, args := range [][]string{{"run", "deploy"}, {"run", "deploy", "--check"}, {"run", "deploy", "--on", "web2"}} {
		bad(`cannot run the task "deploy", only: check-disk`, args...)
	}
	good("not given to you", "task", "list")
	if out := good("check-disk", "__complete", "run", ""); strings.Contains(out, "deploy") {
		t.Error(out)
	}
}
