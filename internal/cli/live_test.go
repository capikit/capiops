package cli

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/proto"
	"github.com/capikit/capiops/internal/store"
	"github.com/charmbracelet/x/ansi"
)

func TestLive(t *testing.T) {
	stopped := make(chan bool, 2)
	l := newLive(store.Run{Hosts: strings.Fields("a b c d e f g h i"), Steps: 2, Started: time.Now()}, true, func() { stopped <- true })
	step := func(host string, s proto.Status) {
		l.Update(app.Event{Event: core.Event{Host: host, Result: &proto.Result{Status: s}}})
	}
	step("i", proto.OK)
	step("a", proto.Failed)
	step("b", proto.OK)
	step("b", proto.Changed)
	l.Update(app.Event{Event: core.Event{Host: "c", Error: "no answer"}})
	got := ansi.Strip(l.View().Content)
	for _, want := range []string{"step 2 of 2", "3 of 9 hosts", "Ctrl+C stops"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if lines := strings.Split(got, "\n"); !strings.Contains(lines[0], " i ") || len(lines) != liveHosts+1 {
		t.Errorf("the one at work comes first:\n%s", got)
	}
	l.Update(tea.WindowSizeMsg{Width: 20})
	for line := range strings.SplitSeq(l.View().Content, "\n") {
		if ansi.StringWidth(line) > 20 {
			t.Errorf("too wide: %q", line)
		}
	}
	ctrlC := tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	l.Update(ctrlC)
	l.Update(ctrlC)
	<-stopped
	time.Sleep(20 * time.Millisecond)
	if len(stopped) > 0 || !l.stopping {
		t.Error("it stops once")
	}
	if l.Update(liveEnd{}); l.View().Content != "" {
		t.Error("something is left at the end")
	}
}

func TestTame(t *testing.T) {
	for in, want := range map[string]string{
		"plain é 😀":                    "plain é 😀",
		"10%\r50%\r100%\r":             "100%",
		"a\tb":                         "a    b",
		"\x1b[31mred":                  "\x1b[31mred\x1b[0m",
		"\x1b[2J\x1b[10;1Hhi\x1b[?25l": "hi",
		"\x1b]0;title\x07hi":           "hi",
		"\x1b]52;c;aGk=\x1b\\hi":       "hi",
		"be\x07ll\x1bc":                "bell",
	} {
		if got := tame(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

// The step at work comes with its time, and only when it is the one that the
// events have reached.
func TestLiveStep(t *testing.T) {
	l := newLive(store.Run{Hosts: []string{"a"}, Steps: 3, Started: time.Now()}, true, func() {})
	began := func(name string, before int, took time.Duration) {
		l.Update(app.Began{Host: "a", Began: proto.Began{Name: name}, Before: before, For: took})
	}
	see := func(want, not string) {
		t.Helper()
		line, _, _ := strings.Cut(ansi.Strip(l.View().Content), "\n")
		if !strings.Contains(line, want) || not != "" && strings.Contains(line, not) {
			t.Errorf("%q, and not %q, in %q", want, not, line)
		}
	}
	see("waiting for the first answer", "")
	began("install nginx", 0, 12*time.Second)
	see("step 1 of 3: install nginx   12s", "waiting")
	began("install nginx", 0, 125*time.Second)
	see("install nginx   2m5s", "")
	began("config", 1, 0) // its event comes before the end of the first
	see("step 1 of 3", "config")
	l.Update(app.Event{Event: core.Event{Host: "a", Result: &proto.Result{Status: proto.OK}}})
	see("step 2 of 3: config", "0")
	l.Update(tea.WindowSizeMsg{Width: 40})
	began(strings.Repeat("long ", 20), 1, 5*time.Second)
	see("…   5s", "")
}
