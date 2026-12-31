package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/proto"
)

// A whole task can run on this computer: without ssh, without hosts in the
// project, and in its directory.
func TestHostsHere(t *testing.T) {
	t.Setenv("CAPIOPS_MASTER_PASSWORD", "s3nh4")
	t.Setenv("PATH", noSSH(t)+":"+os.Getenv("PATH"))
	dir := t.TempDir()
	write(t, dir+"/hosts.yaml", "hosts:\n")
	if err := os.MkdirAll(dir+"/tasks", 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir+"/note", "hello")
	write(t, dir+"/tasks/t.yaml", `- name: t
  hosts: here
  steps:
    - {name: a, run: 'cat note; echo " ${{ host.name }} [$CAPIOPS_MASTER_PASSWORD]"', save_as: v}
    - {name: b, file: {path: `+dir+`/made, content: "${{ saved.v }}", state: present}}
`)
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if found := project.Problems(dir, "tasks/t.yaml", read(t, dir+"/tasks/t.yaml"), nil); len(found) != 0 {
		t.Error(found)
	}
	tk, err := p.Task("t")
	if err != nil {
		t.Fatal(err)
	}
	job, err := Prepare(p, Request{Task: tk})
	if err != nil || !job.Here || strings.Join(job.Hosts, " ") != "here" {
		t.Fatal(job, err)
	}
	var got []proto.Result
	sum := job.Run(t.Context(), func(e Event) {
		if e.Result != nil {
			got = append(got, *e.Result)
		}
	})
	if !sum.Well() || statuses(got) != "ran changed" || strings.TrimSpace(read(t, dir+"/made")) != "hello here []" {
		t.Errorf("%+v %+v", sum, got)
	}
}

// noSSH has an ssh that always fails.
func noSSH(t *testing.T) string {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\nexit 9\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}
