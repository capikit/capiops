package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
)

// The hosts of a batch only start when all of the ones before worked.
func TestBatches(t *testing.T) {
	dir := t.TempDir()
	marks := t.TempDir()
	write(t, dir+"/hosts.yaml", "hosts:\n  a: {groups: [g]}\n  b: {groups: [g]}\n  c: {groups: [g]}\n  d: {groups: [g]}\n")
	if err := os.Mkdir(dir+"/tasks", 0o755); err != nil {
		t.Fatal(err)
	}
	try := func(options, bad string, check bool) (ended, ran string) {
		t.Helper()
		write(t, dir+"/tasks/t.yaml", "- name: t\n  "+options+"\n  steps:\n    - run: touch "+marks+"/${{ host.name }}; test ${{ host.name }} != '"+bad+"'\n")
		p, err := project.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		tk, err := p.Task("t")
		if err != nil {
			t.Fatal(err)
		}
		job, err := Prepare(p, Request{Task: tk, Check: check, Remote: remote.Options{Command: local}})
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range job.Run(t.Context(), func(Event) {}).Hosts {
			how := "+"
			if h.Failed {
				how = "x"
			} else if h.NotRun {
				how = "-"
			}
			ended += h.Host + how
		}
		names, _ := filepath.Glob(marks + "/*")
		for _, n := range names {
			ran += filepath.Base(n)
			_ = os.Remove(n)
		}
		return ended, ran
	}
	for _, x := range []struct {
		options, bad, ended, ran string
	}{
		{"hosts: g", "a", "axb+c+d+", "abcd"},
		{"hosts: g\n  batches: [1, all]", "", "a+b+c+d+", "abcd"},
		{"hosts: g\n  batches: [1, all]", "a", "axb-c-d-", "a"},
		{"hosts: g\n  batches: 2", "b", "a+bxc-d-", "ab"},
		{"hosts: g\n  batches: 2", "d", "a+b+c+dx", "abcd"},
		{"hosts: [c, g]\n  batches: [1, all]", "c", "cxa-b-d-", "c"},
	} {
		if ended, ran := try(x.options, x.bad, false); ended != x.ended || ran != x.ran {
			t.Errorf("%s, %s fails: %s %s", strings.ReplaceAll(x.options, "\n", ""), x.bad, ended, ran)
		}
	}
	if ended, _ := try("hosts: g\n  batches: 1", "", true); strings.Contains(ended, "-") {
		t.Error("check looks at all of them:", ended)
	}
}
