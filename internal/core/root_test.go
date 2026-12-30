package core

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// What only root can test. `make test-root` runs it in a container.
func TestRootIsNotSentElsewhere(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	d := t.TempDir()
	run1 := func(step string) string {
		_, got := run(t, t.Context(), "hosts: a\nvars: {d: "+d+"}\nsteps:\n  - "+step, false)
		return statuses(got)
	}
	for _, dir := range []string{"/etc", "/app"} {
		if err := os.Mkdir(d+dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, d+"/etc/shadow", "secret")
	for name, target := range map[string]string{"/app/dir": d + "/etc", "/app/file": d + "/etc/shadow"} {
		if err := os.Symlink(target, d+name); err != nil {
			t.Fatal(err)
		}
		if err := os.Lchown(d+name, 1000, 1000); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chown(d+"/app", 1000, 1000); err != nil {
		t.Fatal(err)
	}
	for _, step := range []string{
		`directory: {path: "${{ d }}/app/dir", owner: "1000", mode: "0777", state: present}`,
		`file: {path: "${{ d }}/app/file", owner: "1000", state: present}`,
		`file: {path: "${{ d }}/app/file", content: x, state: present}`,
		`file: {path: "${{ d }}/app/dir/new", content: x, state: present}`,
		`file: {path: "${{ d }}/app/dir/shadow", state: absent}`,
		`lines: {path: "${{ d }}/app/file", content: x, state: present}`,
	} {
		if got := run1(step); got != "failed" {
			t.Errorf("%s: %s", step, got)
		}
	}
	info, err := os.Stat(d + "/etc/shadow")
	if err != nil || info.Sys().(*syscall.Stat_t).Uid != 0 || read(t, d+"/etc/shadow") != "secret" {
		t.Errorf("%v %v", info, err)
	}
	// A link of root is followed, and what is of the user can still be managed.
	if err := os.Symlink("etc", d+"/mine"); err != nil {
		t.Fatal(err)
	}
	for _, step := range []string{
		`file: {path: "${{ d }}/mine/new", content: x, state: present}`,
		`directory: {path: "${{ d }}/app/uploads", owner: "1000", group: "1000", state: present}`,
		`file: {path: "${{ d }}/app/file", state: absent}`,
	} {
		if got := run1(step); got != "changed" {
			t.Errorf("%s: %s", step, got)
		}
	}
}

// A repository of another user has settings that run programs.
func TestRootDoesNotRunTheirGit(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	d := t.TempDir()
	if err := errors.Join(os.Chmod(filepath.Dir(d), 0o755), os.Chmod(d, 0o755)); err != nil {
		t.Fatal(err)
	}
	sh := func(script string) {
		t.Helper()
		c := exec.Command("sh", "-ec", script)
		c.Dir = d
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	sh(`git init -q -b main repo; cd repo; git config user.name x; git config user.email x@x
echo 1 > f; git add .; git commit -qm 1; mkdir ../app ../seen; chown 1000:1000 ../app; chmod 777 ../seen`)
	step := "hosts: a\nvars: {d: " + d + "}\nsteps:\n  - git: {repo: \"file://${{ d }}/repo\", to: \"${{ d }}/app\"}"
	if _, got := run(t, t.Context(), step, false); statuses(got) != "changed" {
		t.Fatalf("%+v", got)
	}
	if info, err := os.Stat(d + "/app/f"); err != nil || info.Sys().(*syscall.Stat_t).Uid != 1000 {
		t.Errorf("%v %v", info, err)
	}
	sh(`cd app; printf '#!/bin/sh\nid -u >> ` + d + `/seen/who\n' > .git/hooks/post-checkout
chmod 755 .git/hooks/post-checkout; chown -R 1000:1000 .
cd ../repo; echo 2 > f; git commit -qam 2`)
	if _, got := run(t, t.Context(), step, false); statuses(got) != "changed" {
		t.Fatalf("%+v", got)
	}
	who := read(t, d+"/seen/who")
	for _, id := range strings.Fields(who) {
		if id != "1000" {
			t.Errorf("a program of the user ran as %s", id)
		}
	}
	if who == "" {
		t.Error("the test does not test anything: nothing ran")
	}
}
