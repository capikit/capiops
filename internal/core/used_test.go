package core

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/project/tasktest"
)

// A job knows each file of the tasks and modules that it uses, also of a task
// that another one calls, and no other.
func TestFilesOfAJob(t *testing.T) {
	dir := t.TempDir()
	texts := map[string]string{
		"hosts.yaml":                "hosts: {a: }",
		"tasks/site.yaml":           "hosts: a\nsteps: [{task: other}, {m: {}}]",
		"tasks/other.yaml":          "steps: [{run: id}]",
		"tasks/apart.yaml":          "steps: [{run: id}]",
		"modules/m/module.yaml":     "module: m\nrun: main.sh\n",
		"modules/m/main.sh":         "#!/bin/sh\necho '{}'",
		"modules/apart/module.yaml": "module: apart\nrun: main.sh\n",
		"modules/apart/main.sh":     "#!/bin/sh\necho '{}'",
	}
	for name, text := range texts {
		texts[name] = tasktest.List(name, text)
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(texts[name]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := p.Task("site")
	if err != nil {
		t.Fatal(err)
	}
	job, err := Prepare(p, Request{Task: tk})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"modules/m/main.sh", "modules/m/module.yaml", "tasks/other.yaml", "tasks/site.yaml"}
	got := job.Files()
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i, f := range got {
		sum := sha256.Sum256([]byte(texts[want[i]]))
		if f.File != want[i] || f.Mark != hex.EncodeToString(sum[:]) {
			t.Errorf("%+v", f)
		}
	}
}
