package api

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/mcp"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/project/tasktest"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// fakeSSH puts in the PATH an ssh that runs the command on this computer. The
// helper that it starts is the real one: run `make helpers` before.
func fakeSSH(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\nfor last; do :; done\nexec sh -c \"$last\"\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("CAPIOPS_KEEP_HELPER", "false") // the host is this computer
}

func newProject(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "projects", "p")
	if err := os.MkdirAll(filepath.Join(dir, "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		project.HostsFile:   "hosts: {a: }",
		"tasks/lento.yaml":  "hosts: a\nsteps: [{run: echo um}, {run: sleep 20}]",
		"tasks/senha.yaml":  "hosts: a\nvars: {s: '${{ vault.x }}'}\nsteps: [{run: 'echo tenho ${{ s }}'}]",
		"tasks/errado.yaml": "steps: [{nada: }]",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(tasktest.List(name, text)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// openHome is the home where a project is, opened once more, as another program would.
func openHome(t *testing.T, dir, password string) *app.Home {
	t.Helper()
	t.Setenv(vault.EnvPassword, password)
	h, err := app.OpenHome(filepath.Dir(filepath.Dir(dir)), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	opened = h
	return h
}

// opened is the last home of openHome.
var opened *app.Home

// newUser is one that already chose a password, with the key of a terminal.
func newUser(t *testing.T, owner *Client, u User) (key string) {
	t.Helper()
	ctx, h, hash := t.Context(), opened, app.Hash("a code of "+u.Name)
	if err := owner.Do(ctx, http.MethodPost, "/users", u, nil); err != nil {
		t.Fatal(err)
	}
	key = app.NewToken()
	if err := errors.Join(h.Store.Invite(ctx, u.Name, hash, time.Now().Add(time.Hour)), h.Store.SetPassword(ctx, u.Name, "not a hash", hash),
		h.Store.AddKey(ctx, store.Key{User: u.Name, Name: "laptop", Prefix: key[:len(app.KeyPrefix)+4]}, app.Hash(key))); err != nil {
		t.Fatal(err)
	}
	return key
}

func client(t *testing.T, dir, password string) *Client {
	t.Helper()
	return Local(New(openHome(t, dir, password))).In(filepath.Base(dir))
}

// home is the same client, for what is of all projects.
func home(c *Client) *Client { return &Client{Base: c.Base, HTTP: c.HTTP} }

func code(err error) string {
	var e *app.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func watch(t *testing.T, c *Client, id string) (*store.Run, []app.Event) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	var events []app.Event
	run, err := c.see(ctx, c.project, id, func(e app.Event) { events = append(events, e) })
	if err != nil {
		t.Fatal(err)
	}
	return run, events
}

func TestVaultAndRuns(t *testing.T) {
	fakeSSH(t)
	ctx, dir := t.Context(), newProject(t)
	c := client(t, dir, "")
	start := func(c *Client, r app.RunRequest) error { return c.Do(ctx, http.MethodPost, "/runs", r, &Started{}) }

	// Without a vault, this program sees the output and another one knows
	// that there was one.
	if err := start(c, app.RunRequest{Command: "echo oi", Hosts: []string{"a"}}); err != nil {
		t.Fatal(err)
	}
	if run, e := watch(t, c, "1"); len(e) != 1 || e[0].Result.Output != "oi" || run.Summary.Failed() != 0 {
		t.Errorf("%+v %+v", run, e)
	}
	if _, e := watch(t, client(t, dir, ""), "1"); len(e) != 1 || e[0].Result.Output != "" || !e[0].NoOutput || e[0].Sealed {
		t.Errorf("%+v", e)
	}

	if err := c.Do(ctx, http.MethodPut, "/secrets/x", Value{"v4lor-secreto"}, nil); code(err) != app.CodeNoVault {
		t.Errorf("no vault: %v", err)
	}
	if err := home(c).Do(ctx, http.MethodPost, "/vault", Password{"senha mestra boa"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Do(ctx, http.MethodPut, "/secrets/x", Value{"v4lor-secreto"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := start(client(t, dir, ""), app.RunRequest{Task: "senha"}); code(err) != app.CodeLocked {
		t.Errorf("locked: %v", err)
	}
	if err := start(client(t, dir, "outra senha mestra"), app.RunRequest{Task: "senha"}); code(err) != app.CodePassword {
		t.Errorf("wrong password: %v", err)
	}

	other := client(t, dir, "senha mestra boa")
	if err := start(other, app.RunRequest{Task: "senha"}); err != nil {
		t.Fatal(err)
	}
	// With the vault open, the output reaches the other program too, masked.
	if _, e := watch(t, c, "2"); len(e) != 1 || e[0].Result.Output != "tenho ***" {
		t.Errorf("%+v", e)
	}
	// With it closed, it is said that the output is kept, but not what it was.
	if _, e := watch(t, client(t, dir, ""), "2"); len(e) != 1 || e[0].Result.Output != "" || !e[0].NoOutput || !e[0].Sealed {
		t.Errorf("%+v", e)
	}
	// What is behind the steps comes only when asked, masked too, and only from
	// the program that ran it: it is never saved.
	if err := start(other, app.RunRequest{Command: "echo ${{ vault.x }}", Hosts: []string{"a"}, Trace: true}); err != nil {
		t.Fatal(err)
	}
	if err := start(other, app.RunRequest{Task: "senha", Trace: true}); err != nil {
		t.Fatal(err)
	}
	watch(t, other, "3") // it can end after the other one
	_, e := watch(t, other, "4")
	// The list says which command it was, without the secret.
	var runs []store.Run
	if err := c.Do(ctx, http.MethodGet, "/runs", nil, &runs); err != nil || len(runs) != 4 ||
		runs[3].Command != "echo oi" || strings.Contains(runs[1].Command, "v4lor") || !strings.HasPrefix(runs[1].Command, "echo ") || runs[0].Command != "" {
		t.Errorf("%v %+v", err, runs)
	}
	if len(e) != 1 {
		t.Fatalf("%+v", e)
	}
	told := strings.Join(append(e[0].Way, e[0].Trace...), "\n")
	for _, want := range []string{"$ ssh ", "connected in ", "sent the helper", "$ bash: ", "→ ok"} {
		if !strings.Contains(told, want) {
			t.Errorf("no %q in\n%s", want, told)
		}
	}
	if strings.Contains(told, "v4lor") {
		t.Errorf("the secret is there:\n%s", told)
	}
	if _, e := watch(t, c, "4"); len(e) != 1 || e[0].Way != nil || e[0].Trace != nil {
		t.Errorf("it was saved: %+v", e)
	}
	if _, e := watch(t, other, "2"); e[0].Way != nil || e[0].Trace != nil {
		t.Errorf("nobody asked: %+v", e)
	}
	var secrets []app.SecretView
	if err := c.Do(ctx, http.MethodGet, "/secrets", nil, &secrets); err != nil || len(secrets) != 1 || secrets[0].Used == nil || len(secrets[0].Uses) != 1 {
		t.Errorf("%+v, %v", secrets, err)
	}
	if !slices.Equal(runs[1].Secrets, []string{"x"}) || len(runs[3].Secrets) != 0 {
		t.Errorf("the history does not say which secrets a run used: %+v", runs)
	}
}

func TestStopFromAnotherProgram(t *testing.T) {
	fakeSSH(t)
	dir := newProject(t)
	c := client(t, dir, "")
	if err := c.Do(t.Context(), http.MethodPost, "/runs", app.RunRequest{Task: "lento"}, nil); err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(500*time.Millisecond, func() {
		_ = client(t, dir, "").Do(context.Background(), http.MethodPost, "/runs/1/cancel", nil, nil)
	})
	run, _ := watch(t, client(t, dir, ""), "1")
	if run.Summary == nil || run.Summary.Stopped() != 1 || run.Summary.Failed() != 0 {
		t.Errorf("%+v", run)
	}
}

func TestRefusals(t *testing.T) {
	ctx, c := t.Context(), client(t, newProject(t), "")
	for _, x := range []struct {
		method, path string
		in           any
		code         string
	}{
		{http.MethodPost, "/runs", app.RunRequest{}, "invalid"},
		{http.MethodPost, "/runs", app.RunRequest{Task: "errado", Hosts: []string{"a"}}, "invalid"},
		{http.MethodPost, "/runs", app.RunRequest{Task: "lento", Hosts: []string{""}}, "invalid"},
		{http.MethodPost, "/runs", app.RunRequest{Task: "lento", Hosts: []string{"a", " "}}, "invalid"},
		{http.MethodPost, "/plan", app.RunRequest{Task: "../hosts"}, "invalid"},
		{http.MethodPost, "/plan", app.RunRequest{Command: "ls", Hosts: []string{"a"}, Vars: map[string]string{"PATH": "x"}}, "invalid"},
		{http.MethodPost, "/plan", map[string]string{"taks": "x"}, "invalid"},
		{http.MethodPut, "/settings/forks", Value{"zero"}, "invalid"},
		{http.MethodPut, "/settings/nada", Value{"1"}, "invalid"},
		{http.MethodPut, "/settings/listen", Value{"1"}, "invalid"},
		{http.MethodGet, "/runs/9", nil, "not_found"},
		{http.MethodDelete, "/secrets/nada", nil, "not_found"},
		{http.MethodGet, "/nada", nil, "not_found"},
	} {
		if err := c.Do(ctx, x.method, x.path, x.in, nil); code(err) != x.code {
			t.Errorf("%s %s %v: %v", x.method, x.path, x.in, err)
		}
	}
	if err := home(c).Do(ctx, http.MethodPost, "/vault", Password{"curta"}, nil); code(err) != "invalid" {
		t.Error(err)
	}
	for _, name := range []string{"nope", "..", ".capiops", "p%2Ftasks", "%2e%2e"} {
		if err := home(c).Do(ctx, http.MethodGet, "/projects/"+name+"/hosts", nil, nil); code(err) != "not_found" {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestFiles(t *testing.T) {
	ctx, dir := t.Context(), newProject(t)
	c := client(t, dir, "")
	put := func(name, text, mark string) (app.File, error) {
		var out app.File
		err := c.Do(ctx, http.MethodPut, "/files/"+name, app.File{Text: text, Mark: mark}, &out)
		return out, err
	}
	var f app.File
	if err := c.Do(ctx, http.MethodGet, "/files/hosts.yaml", nil, &f); err != nil || f.Text != "hosts: {a: }" {
		t.Fatalf("%+v, %v", f, err)
	}
	saved, err := put("hosts.yaml", "hosts: {a: , b: }", f.Mark)
	if err != nil || saved.Mark == f.Mark {
		t.Errorf("%+v, %v", saved, err)
	}
	if _, err := put("hosts.yaml", "hosts: {c: }", f.Mark); code(err) != "conflict" {
		t.Errorf("an old version: %v", err)
	}
	if _, err := put("tasks/lento.yaml", tasktest.List("tasks/lento.yaml", "hosts: a\nsteps: [{run: x}]"), ""); code(err) != "conflict" {
		t.Errorf("new over one that exists: %v", err)
	}
	if out, err := put("tasks/nova.yaml", tasktest.List("tasks/nova.yaml", "hosts: a\nsteps: [{run: ls}]"), ""); err != nil || out.Warning != "" {
		t.Errorf("%+v, %v", out, err)
	}
	if out, err := put("tasks/aviso.yaml", tasktest.List("tasks/aviso.yaml", "hosts: longe\nsteps: [{run: ls}]"), ""); err != nil || out.Warning == "" {
		t.Errorf("a warning was expected: %+v, %v", out, err)
	}

	if err := os.Symlink("/etc/hostname", filepath.Join(dir, "tasks/fora.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := c.Do(ctx, http.MethodGet, "/files/tasks/fora.yaml", nil, nil); code(err) != "invalid" {
		t.Errorf("a link out of the project: %v", err)
	}
	for name, text := range map[string]string{
		"tasks/quebrada.yaml":    "steps: [",
		"tasks/vazia.yaml":       "hosts: a",
		"tasks/..%2f..%2fx.yaml": "steps: [{run: ls}]",
		"config.yaml":            "nada: 1",
		".capiops/project.db":    "x",
		"modules/m/module.yaml":  "x",
		"tasks/.escondida.yaml":  "steps: [{run: ls}]",
	} {
		if _, err := put(name, tasktest.List(name, text), ""); code(err) != "invalid" {
			t.Errorf("%s: %v", name, err)
		}
	}
	left, _ := filepath.Glob(filepath.Join(dir, "tasks/.*"))
	if len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

// The editor of the browser gets the same help as the one of the terminal.
func TestEditor(t *testing.T) {
	ctx, c := t.Context(), client(t, newProject(t), "")
	text := "- name: olá\n  hosts: a\n  steps:\n    - fil"
	in := app.Open{File: "tasks/novo.yaml", Text: text, Line: 4, Column: 9}
	var found []app.Suggestion
	if err := c.Do(ctx, http.MethodPost, "/editor/complete", in, &found); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(found, func(s app.Suggestion) bool { return s.Label == "file" })
	if i < 0 || found[i].From != 6 || found[i].To != 9 || found[i].Kind != "module" || found[i].Source != "built in" || found[i].Detail == "" {
		t.Errorf("%+v", found)
	}
	in.Text = strings.Replace(text, "fil", "fila: x", 1)
	var wrong []project.Problem
	if err := c.Do(ctx, http.MethodPost, "/editor/problems", in, &wrong); err != nil || len(wrong) == 0 || wrong[0].Line != 4 || !strings.Contains(wrong[0].Message, "fila") {
		t.Errorf("%+v, %v", wrong, err)
	}
	in.Text = strings.Replace(text, "fil", "file: {path: /x}", 1)
	var help app.Help
	if err := c.Do(ctx, http.MethodPost, "/editor/help", in, &help); err != nil || help.Text == "" || help.From != 6 || help.To != 10 {
		t.Errorf("%+v, %v", help, err)
	}
	in.Line = 99
	if err := c.Do(ctx, http.MethodPost, "/editor/complete", in, &found); err != nil || len(found) != 0 {
		t.Errorf("a line that does not exist: %+v, %v", found, err)
	}
	for _, name := range []string{"../x.yaml", "/etc/passwd", "tasks/../../x.yaml", ".capiops/state.db"} {
		for _, what := range []string{"problems", "complete", "help"} {
			if err := c.Do(ctx, http.MethodPost, "/editor/"+what, app.Open{File: name, Line: 1}, nil); code(err) != "invalid" {
				t.Errorf("%s of %s: %v", what, name, err)
			}
		}
	}
}

// The name in the list is the one that a step has, and a person can ask by any.
func TestModules(t *testing.T) {
	dir := newProject(t)
	for name, text := range map[string]string{"module.yaml": "module: file\ndescription: Mine\nrun: go\n", "go": "#!/bin/sh\n"} {
		if err := os.MkdirAll(filepath.Join(dir, "modules/file"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "modules/file", name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var all []app.Module
	if err := client(t, dir, "").Do(t.Context(), http.MethodGet, "/modules", nil, &all); err != nil {
		t.Fatal(err)
	}
	for asked, want := range map[string]string{"file": "file", "core.file": "file", "module.file": "module.file"} {
		m, err := mcp.FindModule(all, asked)
		if err != nil || m.Name != want || m.BuiltIn == strings.HasPrefix(want, "module.") || (m.Help == "Mine") == m.BuiltIn {
			t.Errorf("%s: %+v %v", asked, m, err)
		}
	}
	for asked, want := range map[string]string{"core.nope": "is not one of capiops", "module.copy": "The one of capiops is written copy"} {
		if _, err := mcp.FindModule(all, asked); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", asked, err)
		}
	}
}

// A module with parts is one line of the list, and each part is found by its name.
func TestModuleParts(t *testing.T) {
	dir := newProject(t)
	at := filepath.Join(dir, "modules/lib")
	if err := os.MkdirAll(at, 0o755); err != nil {
		t.Fatal(err)
	}
	text := "module: lib\ndescription: Two things\nparts:\n  disk: {description: A disk, params: {size: {type: size, required: true}}, returns: {path: Where it is}}\n  net:\nrun: go\n"
	if err := os.WriteFile(filepath.Join(at, "module.yaml"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	var all []app.Module
	if err := client(t, dir, "").Do(t.Context(), http.MethodGet, "/modules", nil, &all); err != nil {
		t.Fatal(err)
	}
	m, err := mcp.FindModule(all, "module.lib")
	if err != nil || m.Help != "Two things" || m.Source != "yours" || len(m.Options) != 0 || len(m.Parts) != 2 || m.Parts[0].Name != "module.lib.disk" {
		t.Errorf("%+v %v", m, err)
	}
	m, err = mcp.FindModule(all, "module.lib.disk")
	if err != nil || m.Name != "module.lib.disk" || m.Help != "A disk" || m.Source != "yours" || len(m.Parts) != 0 || len(m.Options) != 1 || !m.Options[0].Required || len(m.Returns) != 1 {
		t.Errorf("%+v %v", m, err)
	}
	if _, err := mcp.FindModule(all, "module.lib.other"); err == nil {
		t.Error("there is no such part")
	}
	// The parts are of one module, so nobody disables only one.
	err = client(t, dir, "").Do(t.Context(), http.MethodPut, "/modules/module.lib.disk", ModuleUse{Disabled: true}, nil)
	if err == nil || !strings.Contains(err.Error(), "is a part of the module lib") {
		t.Error(err)
	}
}

func TestSettings(t *testing.T) {
	ctx, c := t.Context(), client(t, newProject(t), "")
	forks := func() string {
		var all []config.Setting
		if err := c.Do(ctx, http.MethodGet, "/settings", nil, &all); err != nil {
			t.Fatal(err)
		}
		return all[0].Value
	}
	if forks() != "50" {
		t.Error("the default should be 50")
	}
	if err := c.Do(ctx, http.MethodPut, "/settings/forks", Value{"7"}, nil); err != nil || forks() != "7" {
		t.Errorf("saved: %s, %v", forks(), err)
	}
	t.Setenv("CAPIOPS_FORKS", "9")
	if forks() != "9" {
		t.Error("the environment should win")
	}
}

// What a run left to do is still there for another program, later.
func TestDebtsStay(t *testing.T) {
	fakeSSH(t)
	dir := newProject(t)
	out := t.TempDir()
	task := "hosts: a\nvars: {d: " + out + "}\nsteps:\n  - {name: conf, file: {path: '${{ d }}/conf', content: x, state: present}}\n  - run: test -e \"${{ d }}/good\"\n  - {name: reload, if_changed: conf, run: id}\n"
	if err := os.WriteFile(filepath.Join(dir, "tasks/debt.yaml"), []byte(tasktest.List("tasks/debt.yaml", task)), 0o644); err != nil {
		t.Fatal(err)
	}
	do := func(id string, check bool, want string) {
		t.Helper()
		c := client(t, dir, "")
		if err := c.Do(t.Context(), http.MethodPost, "/runs", app.RunRequest{Task: "debt", Check: check}, &Started{}); err != nil {
			t.Fatal(err)
		}
		_, events := watch(t, c, id)
		var got []string
		for _, e := range events {
			got = append(got, string(e.Result.Status))
		}
		if strings.Join(got, " ") != want {
			t.Errorf("run %s: %v, not %s", id, got, want)
		}
	}
	do("1", false, "changed failed")
	if err := os.WriteFile(filepath.Join(out, "good"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	do("2", true, "ok unknown unknown")
	do("3", false, "ok ran ran")
	do("4", false, "ok ran skipped")
}

func TestCloseVault(t *testing.T) {
	fakeSSH(t)
	ctx, c := t.Context(), client(t, newProject(t), "")
	closeIt := func() error { return home(c).Do(ctx, http.MethodPost, "/vault/close", nil, nil) }
	if err := closeIt(); code(err) != app.CodeNoVault {
		t.Errorf("no vault: %v", err)
	}
	pass := Password{"a good master password"}
	if err := home(c).Do(ctx, http.MethodPost, "/vault", pass, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Do(ctx, http.MethodPut, "/secrets/x", Value{"1"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := closeIt(); err != nil {
		t.Fatal(err)
	}
	if err := c.Do(ctx, http.MethodPut, "/secrets/x", Value{"2"}, nil); code(err) != app.CodeLocked {
		t.Errorf("closed: %v", err)
	}
	if err := home(c).Do(ctx, http.MethodPost, "/vault/open", pass, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Do(ctx, http.MethodPut, "/secrets/x", Value{"2"}, nil); err != nil {
		t.Errorf("open again: %v", err)
	}
}
