package cli

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/proto"
	"github.com/charmbracelet/x/ansi"
)

func TestAnswerOfACommand(t *testing.T) {
	rule := func(head string) string { return head + strings.Repeat("─", 72-ansi.StringWidth(head)) + "\n" }
	for _, x := range []struct {
		status      proto.Status
		output      string
		person, raw string
	}{
		{proto.Ran, "up 2 days", rule("── web1 ") + "  up 2 days\n", "web1           up 2 days\n"},
		{proto.Ran, " 10:00 up", rule("── web1 ") + "  10:00 up\n", "web1            10:00 up\n"},
		{proto.Ran, "", rule("── web1 ") + "  (no output)\n", ""},
		{proto.Ran, "a\n  b\n", rule("── web1 ") + "  a\n    b\n", "web1           a\nweb1             b\nweb1           \n"},
		{proto.Failed, "not found", rule("── web1 ✗ exited with code 1 ") + "  not found\n", "web1           failed   run        id (exited with code 1)\nweb1           not found\n"},
		{proto.Failed, "", rule("── web1 ✗ exited with code 1 "), "web1           failed   run        id (exited with code 1)\n"},
	} {
		r := &proto.Result{Name: "id", Module: "run", Status: x.status, Output: x.output}
		if x.status == proto.Failed {
			r.Detail = "exited with code 1"
		}
		null, err := os.Open(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		s := &screen{file: null, verbose: true, command: true}
		e := app.Event{Event: core.Event{Host: "web1", Result: r}}
		if got := s.lines(e); got != x.raw {
			t.Errorf("%q for a program: %q", x.output, got)
		}
		s.fancy = true
		if got := ansi.Strip(s.lines(e)); got != x.person {
			t.Errorf("%q for a person:\n%s", x.output, got)
		}
		null.Close()
	}
}

func TestWhatIsBehindACommand(t *testing.T) {
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	s := &screen{file: null, verbose: true, command: true, fancy: true}
	r := &proto.Result{Name: "id", Module: "run", Status: proto.Ran, Output: "root"}
	e := app.Event{Event: core.Event{Host: "web1", Result: r, Way: []string{"$ ssh " + strings.Repeat("option ", 14)}, Trace: []string{"$ id\n→ ok"}}}
	name, rest, _ := strings.Cut(ansi.Strip(s.lines(e)), "\n")
	lines := strings.Split(rest, "\n")
	if !strings.HasPrefix(name, "── web1 ──") || !strings.HasPrefix(lines[0], "  · $ ssh option") || !strings.HasPrefix(lines[1], "    option") ||
		!strings.HasSuffix(rest, "\n  · $ id\n  · → ok\n\n  root\n") {
		t.Errorf("%s\n%s", name, rest)
	}
	e.Result, e.Error, e.Trace = nil, "no answer", nil
	if got := ansi.Strip(s.lines(e)); !strings.HasPrefix(got, "── web1 ──") || !strings.HasSuffix(got, "\n\n  ✗ no answer\n") {
		t.Errorf("%s", got)
	}
}

func TestResultsForAPerson(t *testing.T) {
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	step := func(host, name string, s proto.Status, detail string) app.Event {
		return app.Event{Event: core.Event{Host: host, Result: &proto.Result{Name: name, Module: "file", Status: s, Detail: detail}}}
	}
	fresh := func(hosts string, steps int) *screen {
		s := &screen{file: null, fancy: true}
		s.begin(strings.Fields(hosts), steps)
		return s
	}
	see := func(s *screen, e app.Event) string { return ansi.Strip(s.lines(e)) }

	// Some hosts and some steps: each host comes whole.
	s := fresh("a b c", 2)
	if got := see(s, step("a", "/x", proto.OK, "")) + see(s, step("b", "/x", proto.Changed, "created it")); got != "" {
		t.Errorf("too early: %q", got)
	}
	got := see(s, step("a", "/y", proto.Changed, "created it"))
	if !strings.HasPrefix(got, "── a ──") || strings.Count(got, "\n") != 4 || strings.Contains(got, "── b") {
		t.Errorf("a:\n%s", got)
	}
	if got := see(s, step("b", "/y", proto.Failed, "no space")); !strings.Contains(got, "✗ failed") || !strings.Contains(got, "/x") {
		t.Errorf("b:\n%s", got)
	}
	see(s, step("c", "/x", proto.OK, ""))
	if got := ansi.Strip(s.rest()); !strings.HasPrefix(got, "── c ──") || s.rest() != "" {
		t.Errorf("what was left:\n%s", got)
	}

	// One host: at once, with its name only at the start.
	s = fresh("a", 2)
	if got := see(s, step("a", "/x", proto.OK, "")); !strings.HasPrefix(got, "── a ──") {
		t.Errorf("%q", got)
	}
	if got := see(s, step("a", "/y", proto.OK, "")); got != "  ✓ ok       file       /y\n" {
		t.Errorf("%q", got)
	}

	// One step: a line for each host.
	s = fresh("a long", 1)
	e := step("a", "/x", proto.OK, "")
	e.Way, e.Trace = []string{"$ ssh a"}, []string{"$ id\n→ ok"}
	if got := see(s, e); got != "        · $ ssh a\na     ✓ ok       file       /x\n        · $ id\n        · → ok\n" {
		t.Errorf("%q", got)
	}
	if got := see(s, app.Event{Event: core.Event{Host: "long", Error: "no answer"}}); got != "long  ✗ no answer\n" {
		t.Errorf("%q", got)
	}
}

// With more than one host, the answers can be compared, and there is an ending.
func TestACommandInManyHosts(t *testing.T) {
	f, err := os.Create(t.TempDir() + "/out")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s := &screen{file: f, out: f, verbose: true, command: true, fancy: true}
	s.begin([]string{"db", "web1", "web2"}, 1)
	ran := func(host, output string) app.Event {
		return app.Event{Event: core.Event{Host: host, Result: &proto.Result{Name: "id", Module: "run", Status: proto.Ran, Output: output}}}
	}
	s.event(ran("db", "root"))
	s.event(ran("web1", "a\nb"))
	s.event(app.Event{Event: core.Event{Host: "web2", Error: "no answer"}})
	s.summary(&core.Summary{Took: 2 * time.Second, Hosts: []core.HostSummary{{Host: "db", Ran: 1}, {Host: "web1", Ran: 1}, {Host: "web2", Failed: true, Error: "no answer"}}})
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	want := "db    ✓ root\n\n── web1 " + strings.Repeat("─", 64) + "\n  a\n  b\n\nweb2  ✗ no answer\n\n✗ 1 of 3 hosts failed, in 2.0s\n  web2  no answer\n"
	if got := ansi.Strip(string(b)); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// In a pipe there is only text, for grep and awk.
func TestTextForOtherPrograms(t *testing.T) {
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	for _, command := range []bool{false, true} {
		s := &screen{file: null, verbose: true, command: command}
		s.begin([]string{"web1"}, 2)
		for _, status := range []proto.Status{proto.OK, proto.Changed, proto.Ran, proto.Skipped, proto.Unknown, proto.Failed} {
			got := s.lines(app.Event{Event: core.Event{Host: "web1", Result: &proto.Result{Name: "a step", Module: "run", Status: status, Detail: "why", Output: "one\ntwo"}}})
			for line := range strings.Lines(got) {
				if !strings.HasPrefix(line, "web1 ") || strings.ContainsFunc(line, func(r rune) bool { return r > 126 || r < 32 && r != '\n' }) {
					t.Errorf("%q", line)
				}
			}
			if words := strings.Fields(got); !command && status != proto.Unknown && words[1] != looks[status].word {
				t.Errorf("the result is not the second word: %q", got)
			}
		}
		if got := s.lines(app.Event{Event: core.Event{Host: "web1", Error: "no answer"}}); got != "web1           failed   -          no answer\n" {
			t.Errorf("%q", got)
		}
	}
}

// What comes after a module with a long name stays below it.
func TestLongModuleNames(t *testing.T) {
	s := &screen{fancy: true, module: 0}
	at := func(module string) int {
		line := ansi.Strip(s.row(app.Event{Event: core.Event{Host: "a", Result: &proto.Result{Name: "HERE", Module: module, Status: proto.OK}}}, false))
		return strings.Index(line, "HERE")
	}
	short, long := at("run"), at("module.libs.volume")
	if after := at("run"); long <= short || after != long {
		t.Error(short, long, after)
	}
}
