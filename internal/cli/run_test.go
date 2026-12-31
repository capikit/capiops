package cli

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
	"github.com/uptrace/bun/driver/sqliteshim"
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

// What --failed runs is only where it failed, and never all the hosts because
// there was nothing to repeat.
func TestOnlyWhereItFailed(t *testing.T) {
	shop(t)
	broken := t.TempDir()
	set := func(names ...string) {
		t.Helper()
		for _, h := range []string{"web1", "web2", "db"} {
			path := filepath.Join(broken, h)
			if slices.Contains(names, h) {
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
		}
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("tasks/site.yaml", "- {name: site, hosts: all, steps: [{run: 'test ! -e "+broken+"/${{ host.name }}'}]}")
	write("tasks/turns.yaml", "- {name: turns, hosts: [web2, web1, db], batches: 1, steps: [{run: 'test ! -e "+broken+"/${{ host.name }}'}]}")
	// Each one that runs is one more in the history.
	ran := 0
	history := func() []store.Run {
		t.Helper()
		out, err := typed(t, "", "execution", "list", "-o", "json")
		var all []store.Run
		if err := errors.Join(err, json.Unmarshal([]byte(out), &all)); err != nil {
			t.Fatal(out, err)
		}
		return all
	}
	on := func(want string, args ...string) {
		t.Helper()
		out, _ := typed(t, "", args...)
		ran++
		if all := history(); len(all) != ran || strings.Join(all[0].Hosts, " ") != want {
			t.Fatalf("%q ran on %v, and not on %s: %s", args, all[0].Hosts, want, out)
		}
	}
	nothing := func(want string, fails bool, args ...string) string {
		t.Helper()
		out, err := typed(t, "", args...)
		said := out
		if err != nil {
			said += err.Error()
		}
		if !strings.Contains(said, want) || (err != nil) != fails {
			t.Errorf("%q: %q %v", args, out, err)
		}
		if all := history(); len(all) != ran {
			t.Fatalf("%q ran on %v", args, all[0].Hosts)
		}
		return out
	}

	nothing("no execution of site that has ended", true, "run", "site", "--failed")
	nothing("there is no task", true, "run", "nope", "--failed")
	set("web1", "db")
	on("db web1 web2", "run", "site", "--check")
	nothing("no execution of site that has ended", true, "run", "site", "--failed")
	on("db web1 web2", "run", "site")
	on("db web1 web2", "run", "look") // of another task
	on("db web1", "run", "site", "--failed", "--check")
	nothing("none of the others can be", true, "run", "site", "--failed", "--on", "web2")
	set("web1")
	on("db web1", "run", "site", "--failed")
	on("web1", "run", "site", "--failed")

	// A host that is not there anymore, even with its name in a group.
	hosts, err := os.ReadFile("hosts.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"hosts: {web2: , db: }", "hosts: {web2: {groups: [web1]}, db: }"} {
		write("hosts.yaml", text)
		nothing("on web1, which is not a host of hosts.yaml anymore", true, "run", "site", "--failed")
	}
	write("hosts.yaml", string(hosts))

	set()
	on("web1", "run", "site", "--failed")
	const well = "Nothing to repeat: execution 7, the last one of site, ended well on all its hosts\n"
	if out := nothing(well, false, "run", "site", "--failed"); out != well {
		t.Errorf("%q", out)
	}
	nothing(well, false, "run", "site", "--failed", "--check")
	nothing("null\n", false, "run", "site", "--failed", "-o", "json")
	nothing("null\n", false, "run", "site", "--failed", "-o", "yaml")
	nothing(well, false, "run", "site", "--failed", "-o", "jsonpath=$.results[*].host")

	// The ones that did not run because of it, in the same order.
	set("web1")
	on("web2 web1 db", "run", "turns")
	on("web1 db", "run", "turns", "--failed")

	// Without its end, nobody knows where it failed.
	set("web1", "db")
	on("db web1 web2", "run", "site")
	forget(t, ran)
	nothing("stopped without notice", true, "run", "site", "--failed")
	if out, err := typed(t, "", "execution", "list", "site", "--failed"); err != nil || strings.Count(out, "\n") != 5 || strings.Contains(out, "turns") || strings.Contains(out, " ok ") {
		t.Errorf("%q %v", out, err)
	}
	for want, args := range map[string][]string{
		"No executions of look that failed\n": {"look", "--failed"},
		"No executions of nope\n":             {"nope"},
	} {
		if out, err := typed(t, "", append([]string{"execution", "list", "-o", "pretty"}, args...)...); err != nil || out != want {
			t.Errorf("%q %v", out, err)
		}
	}
}

// forget leaves an execution as if its program had died in the middle.
func forget(t *testing.T, id int) {
	t.Helper()
	var db string
	_ = filepath.WalkDir(os.Getenv("HOME"), func(path string, d fs.DirEntry, _ error) error {
		if d != nil && d.Name() == files.Database {
			db = path
		}
		return nil
	})
	x, err := sql.Open(sqliteshim.ShimName, db)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	if _, err := x.Exec("UPDATE runs SET ended = NULL, summary = NULL, alive = 0 WHERE id = ?", id); err != nil {
		t.Fatal(err)
	}
}

func TestWrong(t *testing.T) {
	bad, halt, not := core.HostSummary{Failed: true}, core.HostSummary{Stopped: true}, core.HostSummary{NotRun: true}
	for want, hosts := range map[string][]core.HostSummary{
		"ok":                             {{}},
		"1 stopped":                      {{}, halt},
		"1 failed, 1 stopped, 2 not run": {not, halt, bad, not},
	} {
		if got := result(store.Run{State: store.Ended, Summary: &core.Summary{Hosts: hosts}}); got != want {
			t.Errorf("%q is not %q", got, want)
		}
	}
}

func TestAgain(t *testing.T) {
	ok, bad, not := core.HostSummary{Host: "a"}, core.HostSummary{Host: "b", Failed: true}, core.HostSummary{Host: "c", NotRun: true}
	halt := core.HostSummary{Host: "d", Stopped: true, Error: "interrupted"}
	line := "Run it again only there: cops run site --failed\n"
	for _, x := range []struct {
		want  string
		check bool
		o     options
		hosts []core.HostSummary
	}{
		{line, false, options{}, []core.HostSummary{ok, bad}},
		{line, false, options{}, []core.HostSummary{bad, not}},
		{line, false, options{}, []core.HostSummary{ok, halt}},
		{"", false, options{}, []core.HostSummary{halt, halt}},
		{"", false, options{}, []core.HostSummary{ok}},
		{"", false, options{}, []core.HostSummary{bad, bad}},
		{"", true, options{}, []core.HostSummary{ok, bad}},
		{strings.TrimSpace(line) + ", with the same --var, --project\n", false, options{vars: []string{"a=b"}, project: "shop"}, []core.HostSummary{ok, bad}},
	} {
		if got := x.o.again(&store.Run{Task: "site", Check: x.check, Summary: &core.Summary{Hosts: x.hosts}}); got != x.want {
			t.Errorf("%+v: %q", x.hosts, got)
		}
	}
	if got := new(options).again(&store.Run{Task: "my site", Summary: &core.Summary{Hosts: []core.HostSummary{ok, bad}}}); !strings.Contains(got, `run "my site" --failed`) {
		t.Errorf("%q", got)
	}
}
