package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/vault"
)

// shop is a project with three hosts, which are all this computer.
func shop(t *testing.T) {
	t.Helper()
	user := onlyHome(t)
	bin, dir := filepath.Join(user, "bin"), filepath.Join(user, "shop")
	for _, d := range []string{bin, dir} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("CAPIOPS_KEEP_HELPER", "false")
	t.Chdir(dir)
	if out, err := typed(t, "", "init"); err != nil {
		t.Fatal(out, err)
	}
	for name, text := range map[string]string{
		filepath.Join(bin, "ssh"): "#!/bin/sh\nfor last; do :; done\nexec sh -c \"$last\"\n",
		"hosts.yaml":              "hosts: {web1: , web2: , db: }",
		"tasks/look.yaml":         "- {name: look, hosts: all, steps: [{run: echo here}]}",
	} {
		if err := os.WriteFile(name, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// An empty list is a mistake of a script, and never all the hosts of the task.
func TestWhereItRuns(t *testing.T) {
	shop(t)
	for _, args := range [][]string{
		{"run", "look", "--on", ""},
		{"run", "look", "--on="},
		{"run", "look", "--on", " \n"},
		{"run", "look", "--on", ","},
		{"run", "look", "--on", "web1", "--on", ""},
		{"exec", "", "--", "id"},
		{"exec", " , ", "--", "id"},
	} {
		if out, err := typed(t, "", args...); err == nil || !strings.Contains(err.Error(), "no host was given") {
			t.Errorf("%q: %q %v", args, out, err)
		}
	}
	if out, err := typed(t, "", "execution", "list"); err != nil || strings.Count(out, "\n") != 1 {
		t.Errorf("something ran: %q %v", out, err)
	}
	for _, names := range []string{"web1,web2", "web1, web2", "web1 web2", "web1\nweb2\n", "web1\r\nweb2", ",web1,,web2,"} {
		for _, args := range [][]string{{"run", "look", "--on", names}, {"exec", names, "--", "id"}} {
			out, err := typed(t, "", args...)
			if err != nil || !strings.Contains(out, "web1 ") || !strings.Contains(out, "web2 ") || strings.Contains(out, "db ") {
				t.Errorf("%q: %q %v", args, out, err)
			}
		}
	}
	if out, err := typed(t, "", "run", "look", "--on", "web1\nnope"); err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Errorf("%q %v", out, err)
	}
}

// web+production is who is in both, also in the hosts of a task and with Tab.
func TestInBothGroups(t *testing.T) {
	shop(t)
	for name, text := range map[string]string{
		"hosts.yaml":      "hosts: {web1: {groups: [web, production]}, web2: {groups: [web]}, db: {groups: [production]}}",
		"tasks/both.yaml": "- {name: both, hosts: web+production, steps: [{run: echo here}]}",
	} {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"run", "look", "--on", "web+production"}, {"run", "look", "--on", "web + production"},
		{"run", "both"}, {"exec", "web+production", "--", "id"},
	} {
		out, err := typed(t, "", args...)
		if err != nil || !strings.Contains(out, "web1 ") || strings.Contains(out, "web2 ") || strings.Contains(out, "db ") {
			t.Errorf("%q: %q %v", args, out, err)
		}
	}
	for typing, want := range map[string]string{"web+": "web+production", "web1,web+": "web1,web+production", "web,": "web,production"} {
		if out, _ := typed(t, "", "__complete", "run", "look", "--on", typing); !strings.Contains(out, want+"\t") || strings.Contains(out, "+web\t") {
			t.Errorf("%s: %q", typing, out)
		}
	}
}

func TestExecutionsThatAreNotThere(t *testing.T) {
	shop(t)
	if out, err := typed(t, "", "execution", "stop"); err != nil || out != "Nothing is running.\n" {
		t.Errorf("%q %v", out, err)
	}
	for _, verb := range []string{"show", "stop"} {
		for number, want := range map[string]string{"99": "the execution 99: not found", "abc": `"abc" is not the number of an execution`} {
			out, err := typed(t, "", "execution", verb, number)
			if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "`cops execution list`") {
				t.Errorf("%s %s: %q %v", verb, number, out, err)
			}
		}
	}
	if out, err := typed(t, "", "exec", "web1", "--", "echo here"); err != nil {
		t.Fatal(out, err)
	}
	if out, err := typed(t, "", "execution", "stop", "1"); err != nil || out != "Execution 1 had already ended.\n" {
		t.Errorf("%q %v", out, err)
	}
}

func TestOutputThatIsNotShown(t *testing.T) {
	shop(t)
	good := func(want string, args ...string) {
		t.Helper()
		out, err := typed(t, "", args...)
		if err != nil || !strings.Contains(out, want) || want != "s3cret" && strings.Contains(out, "s3cret") {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
	// A command takes the password out of the environment when it starts.
	open := func() { t.Setenv(vault.EnvPassword, "a good master password") }
	good("s3cret", "exec", "web1", "--", "printf s3%s cret")
	good("it was not kept", "execution", "show", "1")
	open()
	good("Vault created", "vault", "init")
	open()
	good("s3cret", "exec", "web1", "--", "printf s3%s cret")
	good("To see it: cops vault open", "execution", "show", "2")
	good("it was not kept", "execution", "show", "1")
	open()
	good("s3cret", "execution", "show", "2")
	open()
	good("it was not kept", "execution", "show", "1")
}
