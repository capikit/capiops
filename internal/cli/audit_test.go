package cli

import (
	"strings"
	"testing"
	"time"
)

func TestAudit(t *testing.T) {
	onlyHome(t)
	h, server, print := far(t)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	line := func(args ...string) string {
		t.Helper()
		out, err := typed(t, "", args...)
		if err != nil {
			t.Fatalf("%v: %q %v", args, out, err)
		}
		return out
	}
	if out, err := typed(t, ownerToken+"\n", "login", server, "--name", "office", "--trust", print); err != nil {
		t.Fatal(out, err)
	}
	line("use", "shop")
	line("user", "create", "maria", "--role", "viewer")
	line("config", "edit", "forks", "7")
	line("config", "edit", "forks", "8")
	many := func(args ...string) int {
		t.Helper()
		return strings.Count(line(append([]string{"audit", "list", "-o", "jsonpath=$[*].action"}, args...)...), "\n")
	}
	for args, want := range map[string]int{"": 3, "--limit 1": 1, "--user maria": 0, "--user owner": 3, "--project shop": 2, "--project shop --limit 1": 1, "--since 1h": 3, "--since 2100-01-01": 0, "--until 1h": 0, "--until 2100-01-01": 3} {
		if got := many(strings.Fields(args)...); got != want {
			t.Errorf("%q: %d", args, got)
		}
	}
	out := line("audit", "list")
	for _, want := range []string{"WHEN", "FROM", "the owner", "127.0.0.1", "shop", "user create maria", "shop: viewer", "config edit forks", "7 → 8"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in %s", want, out)
		}
	}
	for args, want := range map[string]string{"--since soon": "--since takes", "--until soon": "--until takes", "--limit 0": "from 1 to 500", "--limit 501": "from 1 to 500", "x": "unexpected"} {
		if out, err := typed(t, "", append([]string{"audit", "list"}, strings.Fields(args)...)...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %q %v", args, out, err)
		}
	}
	if out := line("__complete", "audit", "list", "--user", ""); !strings.Contains(out, "maria") {
		t.Error(out)
	}
}

func TestSince(t *testing.T) {
	now := time.Date(2026, 12, 30, 15, 0, 0, 0, time.Local)
	for text, want := range map[string]time.Time{
		"7d":               time.Date(2026, 12, 23, 15, 0, 0, 0, time.Local),
		"90m":              time.Date(2026, 12, 30, 13, 30, 0, 0, time.Local),
		"2026-12-01":       time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local),
		"2026-12-01 14:00": time.Date(2026, 12, 1, 14, 0, 0, 0, time.Local),
	} {
		if got, err := ago("since", text, now, 0); err != nil || !got.Equal(want) {
			t.Errorf("%s: %v %v", text, got, err)
		}
	}
	if got, err := ago("until", "2026-12-01", now, 1); err != nil || !got.Equal(time.Date(2026, 12, 2, 0, 0, 0, 0, time.Local)) {
		t.Error(got, err)
	}
	for _, text := range []string{"", "-2h", "0", "d", "2026-13-01", "yesterday"} {
		if got, err := ago("since", text, now, 0); err == nil {
			t.Errorf("%q: %v", text, got)
		}
	}
}
