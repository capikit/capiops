package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/project/tasktest"
	"github.com/capikit/capiops/internal/remote"
)

func TestTrace(t *testing.T) {
	dir, d := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, project.HostsFile), "hosts: {a: }")
	// The secret goes in a value, and also written by hand in the script.
	write(t, filepath.Join(dir, "tasks/t.yaml"), tasktest.List("tasks/t.yaml", `hosts: a
vars: {key: "${{ vault.x }}"}
steps:
  - if: test -n "${{ key }}"
    run: true "${{ key }}" s3nh4-longa `+strings.Repeat("x", 3965)+`s3nh4-longa `+strings.Repeat("y", 900)+`
  - file: {path: `+d+`/f, content: "${{ key }}", state: present}
  - {if: "false", run: id}
`))
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	task, err := p.Task("t")
	if err != nil {
		t.Fatal(err)
	}
	for _, ask := range []bool{true, false} {
		job, err := Prepare(p, Request{Task: task, Trace: ask, Remote: remote.Options{Command: local},
			Secret: func(string) (string, error) { return "s3nh4-longa", nil }})
		if err != nil {
			t.Fatal(err)
		}
		var told []string
		job.Run(t.Context(), func(e Event) {
			told = append(told, strings.Join(append(e.Way, e.Trace...), "\n"))
			if e.Result != nil && e.Result.Trace != nil {
				t.Error("it is told twice")
			}
		})
		all := strings.Join(told, "\n")
		if !ask {
			if all != "\n\n" {
				t.Errorf("nobody asked: %q", all)
			}
			continue
		}
		if strings.Contains(all, "longa") || strings.Contains(all, "s3nh") {
			t.Errorf("the secret is there:\n%s", all)
		}
		for i, want := range []string{"1 value of capiops, not shown", "received a file", "$ bash: false\n→ exited with code 1"} {
			if !strings.Contains(told[i], want) {
				t.Errorf("no %q in\n%s", want, told[i])
			}
		}
	}
}
