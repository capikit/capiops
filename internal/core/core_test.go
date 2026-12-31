package core

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/project/tasktest"
	"github.com/capikit/capiops/internal/proto"
	"github.com/capikit/capiops/internal/remote"
)

// local runs the real bootstrap and the real helper on this computer, as if it
// were the server. Only ssh is left out. Run `make helpers` before.
func local(ctx context.Context, _ *project.Host, script string) *exec.Cmd {
	return exec.CommandContext(ctx, "sh", "-c", "echo aviso do login; "+script)
}

func run(t *testing.T, ctx context.Context, task string, check bool) (*Summary, []proto.Result) {
	t.Helper()
	return runWith(t, ctx, Request{Check: check}, map[string]string{"tasks/t.yaml": task})
}

func runWith(t *testing.T, ctx context.Context, r Request, files map[string]string) (*Summary, []proto.Result) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, project.HostsFile), []byte("hosts: {a: }"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(tasktest.List(name, text)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := p.Task("t")
	if err != nil {
		t.Fatal(err)
	}
	var got []proto.Result
	r.Task, r.Remote = tk, remote.Options{Command: local}
	r.Secret = func(string) (string, error) { return "s3nh4-longa", nil }
	job, err := Prepare(p, r)
	if err != nil {
		t.Fatal(err)
	}
	sum := job.Run(ctx, func(e Event) {
		if e.Result != nil {
			got = append(got, *e.Result)
		}
	})
	return sum, got
}

func statuses(rs []proto.Result) string {
	var s []string
	for _, r := range rs {
		s = append(s, string(r.Status))
	}
	return strings.Join(s, " ")
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	task := `
hosts: a
vars: {perigo: '$(touch ` + dir + `/invadido)', dir: '` + dir + `'}
steps:
  - name: novo
    file: {content: "oi", path: '${{ dir }}/novo/x', mode: 0600, state: present}
  - if_changed: novo
    run: echo "${{ perigo }}" > "${{ dir }}/dito"
  - run: {script: 'echo 1 > "${{ dir }}/uma_vez"', creates: '${{ dir }}/uma_vez'}
  - if: test -e /nao/existe
    run: exit 1
`
	if _, got := run(t, t.Context(), task, true); statuses(got) != "changed unknown changed skipped" {
		t.Errorf("check: %s", statuses(got))
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Fatalf("check changed the server: %v", left)
	}
	if sum, got := run(t, t.Context(), task, false); statuses(got) != "changed ran changed skipped" || sum.Failed() != 0 {
		t.Errorf("first: %s %+v", statuses(got), got)
	}
	if _, got := run(t, t.Context(), task, false); statuses(got) != "ok skipped ok skipped" {
		t.Errorf("second: %s", statuses(got))
	}
	if _, err := os.Stat(filepath.Join(dir, "invadido")); err == nil {
		t.Error("a variable was run as a command")
	}
	info, err := os.Stat(filepath.Join(dir, "novo/x"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode: %v, %v", info, err)
	}
}

func TestSecretsAreHidden(t *testing.T) {
	_, got := run(t, t.Context(), "hosts: a\nvars: {senha: '${{ vault.x }}'}\nsteps:\n  - name: usa ${{ senha }}\n    run: x=${{ senha }}; test ${#x} = 11 && echo \"tenho ${{ senha }}\"\n", false)
	if len(got) != 1 || got[0].Name != "usa ***" || got[0].Output != "tenho ***" {
		t.Errorf("%+v", got)
	}
}

func TestFailureStops(t *testing.T) {
	sum, got := run(t, t.Context(), "hosts: a\nsteps:\n  - run: |\n      echo antes\n      false\n      echo depois\n  - run: echo nunca\n", false)
	if statuses(got) != "failed" || got[0].Output != "antes" || sum.Failed() != 1 {
		t.Errorf("%+v", got)
	}
}

func TestCheckOwnerNotCreatedYet(t *testing.T) {
	task := "hosts: a\nsteps: [{file: {content: x, path: " + filepath.Join(t.TempDir(), "f") + ", owner: ninguem-ainda, state: present}}]"
	if sum, got := run(t, t.Context(), task, true); sum.Failed() != 0 || len(got) != 1 || got[0].Status != proto.Changed {
		t.Errorf("check: %+v", got)
	}
	if sum, _ := run(t, t.Context(), task, false); sum.Failed() != 1 {
		t.Error("without check it has to fail")
	}
}

// What a script creates has the usual permissions, not the ones of the helper.
func TestPermissionsOfNewFiles(t *testing.T) {
	dir := t.TempDir()
	run(t, t.Context(), "hosts: a\nsteps:\n  - run: echo x > "+dir+"/f\n  - file: {content: x, path: "+dir+"/nova/g, state: present}\n", false)
	for name, want := range map[string]os.FileMode{"f": 0o644, "nova": 0o755, "nova/g": 0o644} {
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: %v %v", name, info, err)
		}
	}
}

func TestBigFile(t *testing.T) {
	dir := t.TempDir()
	big := strings.Repeat("0123456789abcdef", 1<<18)
	src := filepath.Join(dir, "grande")
	if err := os.WriteFile(src, []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}
	_, got := run(t, t.Context(), "hosts: a\nsteps:\n  - copy: {from: "+src+", to: "+dir+"/copia}\n", false)
	b, _ := os.ReadFile(filepath.Join(dir, "copia"))
	if statuses(got) != "changed" || string(b) != big {
		t.Errorf("%s, %d bytes", statuses(got), len(b))
	}
}

// A step that fails in a host is not a host that cannot be reached.
func TestUnmet(t *testing.T) {
	if sum, _ := run(t, t.Context(), "hosts: a\nsteps:\n  - run: exit 1\n", false); !sum.Hosts[0].Failed || sum.Hosts[0].Unmet {
		t.Errorf("%+v", sum.Hosts[0])
	}
	t.Setenv("PATH", t.TempDir()) // where there is no ssh
	if sum, _ := run(t, t.Context(), "hosts: a\nsteps:\n  - run: exit 1\n", false); !sum.Hosts[0].Failed || !sum.Hosts[0].Unmet {
		t.Errorf("%+v", sum.Hosts[0])
	}
}

// When it was capiops that was closed, nobody stopped the run: it failed.
func TestClosed(t *testing.T) {
	ctx, cancel := context.WithTimeoutCause(t.Context(), time.Second, ErrClosed)
	defer cancel()
	sum, _ := run(t, ctx, "hosts: a\nsteps:\n  - run: sleep 20\n", false)
	if h := sum.Hosts[0]; sum.Failed() != 1 || sum.Stopped() != 0 || h.Error != ErrClosed.Error() {
		t.Errorf("%+v", h)
	}
}

// Stopping here has to stop there too, including what the script started.
func TestInterrupt(t *testing.T) {
	alive := filepath.Join(t.TempDir(), "vivo")
	ctx, cancel := context.WithTimeout(t.Context(), 1500*time.Millisecond)
	defer cancel()
	sum, _ := run(t, ctx, "hosts: a\nsteps:\n  - run: |\n      (while true; do date +%N > "+alive+"; sleep 0.1; done) &\n      wait\n", false)
	if sum.Failed() != 0 || sum.Stopped() != 1 || sum.Well() || sum.Hosts[0].Error != "interrupted" {
		t.Errorf("%+v", sum.Hosts[0])
	}
	time.Sleep(500 * time.Millisecond)
	one, err := os.ReadFile(alive)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(400 * time.Millisecond)
	if two, _ := os.ReadFile(alive); string(one) != string(two) {
		t.Error("the script is still running")
	}
}

// Who watches knows the step at work, with the secrets out of its name.
func TestBegan(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, project.HostsFile), "hosts: {a: }")
	if err := os.Mkdir(filepath.Join(dir, "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "tasks/t.yaml"), tasktest.List("tasks/t.yaml", "hosts: a\nsteps:\n  - name: uses ${{ vault.x }}\n    run: 'true'\n  - name: not this one\n    run: 'true'\n    if: 'false'\n  - name: here\n    run: 'true'\n    here: true\n"))
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := p.Task("t")
	if err != nil {
		t.Fatal(err)
	}
	job, err := Prepare(p, Request{Task: tk, Remote: remote.Options{Command: local}, Secret: func(string) (string, error) { return "s3nh4-longa", nil }})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	job.OnBegan = func(host string, step proto.Began, before int) {
		got = append(got, fmt.Sprint(host, " ", step.Name, " ", before))
	}
	job.Run(t.Context(), func(Event) {})
	if want := "a uses *** 0, a here 2"; strings.Join(got, ", ") != want {
		t.Errorf("%q, and not %q", strings.Join(got, ", "), want)
	}
}

func TestDoing(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"hosts.yaml":               "hosts: {a: {address: 127.0.0.1}}\n",
		"tasks/t.yaml":             tasktest.List("tasks/t.yaml", "hosts: a\nsteps:\n  - name: b\n    module.copy: {from: \"${{ vault.x }}\"}\n"),
		"modules/copy/module.yaml": "module: copy\nrun: copy\nparams:\n  from: {description: A place}\n",
		"modules/copy/copy":        "#!/bin/sh\necho '{\"jsonrpc\":\"2.0\",\"method\":\"progress\",\"params\":{\"percent\":140,\"message\":\"'\"$(printf %0190d 0)$from\"' and more text\\\\nlast\"}}'\nsleep 1\necho '{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":false}}'\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, name), text)
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := p.Task("t")
	if err != nil {
		t.Fatal(err)
	}
	job, err := Prepare(p, Request{Task: tk, Remote: remote.Options{Command: local}, Secret: func(string) (string, error) { return "s3nh4-longa", nil }})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	job.OnBegan = func(_ string, step proto.Began, _ int) {
		if step.Doing != "" {
			got = append(got, step.Doing)
		}
	}
	job.Run(t.Context(), func(Event) {})
	if len(got) != 1 || got[0] != strings.Repeat("0", 190)+"*** and mo 100%" {
		t.Errorf("%q", got)
	}
}
