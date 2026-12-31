package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/official/officialtest"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
)

func withModules(t *testing.T) (*officialtest.GitHub, *App) {
	t.Helper()
	g := officialtest.New(t)
	h, _ := newHome(t)
	h.Version = "v0.5.0"
	if err := h.Create("p", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("p")
	if err != nil {
		t.Fatal(err)
	}
	return g, a
}

func state(t *testing.T, a *App, name string, online bool) ModuleState {
	t.Helper()
	p, err := a.Project()
	if err != nil {
		t.Fatal(err)
	}
	var l *official.List
	if online {
		got, err := a.home.Official(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		l = &got
	}
	all, err := a.ModuleStates(p, l)
	if err != nil {
		t.Fatal(err)
	}
	return all[name]
}

func says(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
		t.Helper()
		t.Errorf("%v, and not %q", err, want)
	}
}

func text(t *testing.T, path ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// only is that nothing was left behind by the ones that did not work.
func only(t *testing.T, a *App, names ...string) {
	t.Helper()
	if got := (&project.Project{Dir: a.Dir}).Modules(); !slices.Equal(got, names) {
		t.Errorf("modules/ has %q", got)
	}
	left, _ := filepath.Glob(filepath.Join(a.Dir, ".capiops", "module-*"))
	if len(left) > 0 {
		t.Error("left behind:", left)
	}
}

func TestOfficialModules(t *testing.T) {
	g, a := withModules(t)
	ctx := t.Context()
	g.Add("wall", "1.0.0", "", "one")
	g.Add("future", "1.0.0", "v0.6.0", "later")
	g.Publish(1)
	do := func(update bool, names ...string) ([]ModuleChange, error) {
		return a.OfficialModules(ctx, ModuleAsk{Names: names, Update: update})
	}
	one := func(want ModuleChange, update bool, names ...string) {
		t.Helper()
		got, err := do(update, names...)
		if err != nil || len(got) != 1 || got[0] != want {
			t.Errorf("%+v %v", got, err)
		}
	}
	if s := state(t, a, "wall", true); !s.Available || s.Source != Official || s.Version != "1.0.0" {
		t.Errorf("%+v", s)
	}
	if s := state(t, a, "future", true); !s.Available || !strings.Contains(s.Problem, "needs capiops v0.6.0") {
		t.Errorf("%+v", s)
	}
	one(ModuleChange{Name: "wall", To: "1.0.0"}, false, "module.wall")
	one(ModuleChange{Name: "wall", From: "1.0.0", To: "1.0.0"}, false, "wall")
	one(ModuleChange{Name: "wall", From: "1.0.0", To: "1.0.0"}, true)
	only(t, a, "wall")
	if got := text(t, a.Dir, project.ModulesFile); !strings.Contains(got, "wall:\n    version: 1.0.0\n    official: true\n    sha256: ") {
		t.Error(got)
	}
	if info, err := os.Stat(filepath.Join(a.Dir, "modules/wall/wall")); err != nil || info.Mode().Perm() != 0o755 {
		t.Error(info, err)
	}
	for name, want := range map[string]string{"future": "run `cops update` first", "nope": "no official module", "wall@9.9.9": "no version", "wall@": "after @", "../wall": "no official module"} {
		_, err := do(false, name)
		says(t, err, want)
	}

	// A newer one comes only when somebody asks for it.
	g.Add("wall", "1.1.0", "", "two")
	g.Publish(2)
	if s := state(t, a, "wall", true); s.Newer != "1.1.0" || s.Version != "1.0.0" || s.Changed {
		t.Errorf("%+v", s)
	}
	_, err := do(false, "wall")
	says(t, err, "cops module update wall")
	one(ModuleChange{Name: "wall", From: "1.0.0", To: "1.1.0"}, true, "wall")
	one(ModuleChange{Name: "wall", From: "1.1.0", To: "1.0.0"}, false, "wall@1.0.0")

	// What the person changed is never lost.
	save(t, filepath.Join(a.Dir, "modules/wall/mine.txt"), "mine")
	if s := state(t, a, "wall", false); !s.Changed || s.Newer != "" {
		t.Errorf("%+v", s)
	}
	got, err := do(true)
	if err != nil || len(got) != 1 || !strings.Contains(got[0].Kept, "modules/my-wall") || got[0].To != "1.0.0" {
		t.Errorf("%+v %v", got, err)
	}
	_, err = do(true, "wall")
	says(t, err, "was changed in this project")
	if text(t, a.Dir, "modules/wall/mine.txt") != "mine" {
		t.Error("it was lost")
	}
	says(t, os.Remove(filepath.Join(a.Dir, "modules/wall/mine.txt")), "")

	// One of the project has the same name.
	save(t, filepath.Join(a.Dir, "modules/future/module.yaml"), "module: future\nrun: x\n")
	_, err = do(false, "future")
	says(t, err, "is not the official one")
	if s := state(t, a, "future", true); s.Source != Yours || s.Available {
		t.Errorf("%+v", s)
	}
	says(t, a.DeleteModule(ctx, "future"), "")

	// Not what the list says, or not a list: nothing changes.
	before := text(t, a.Dir, project.ModulesFile)
	good := g.Files["wall-1.1.0.tar.gz"]
	g.Files["wall-1.1.0.tar.gz"] = g.Module("wall", "1.1.0", "bad")
	_, err = do(true)
	if !errors.Is(err, official.ErrUntrusted) {
		t.Error(err)
	}
	g.Files["wall-1.1.0.tar.gz"] = good
	g.Publish(1)
	if _, err = do(true); !errors.Is(err, official.ErrUntrusted) {
		t.Error("an older list:", err)
	}
	g.Off = true
	if _, err = do(true); !errors.Is(err, official.ErrOffline) {
		t.Error(err)
	}
	if text(t, a.Dir, project.ModulesFile) != before {
		t.Error("something changed")
	}
	only(t, a, "wall")

	all, err := a.home.Store.Changes(ctx, store.WhichChanges{Project: "p"}, 100)
	if err != nil {
		t.Fatal(err)
	}
	var said []string
	for _, c := range all {
		if strings.HasPrefix(c.Action, "module") {
			said = append(said, c.Action+" "+c.Target+" "+c.Before+">"+c.After)
		}
	}
	slices.Reverse(said)
	if want := []string{"module install wall >1.0.0", "module update wall 1.0.0>1.1.0", "module update wall 1.1.0>1.0.0", "module delete future >"}; !slices.Equal(said, want) {
		t.Errorf("%q", said)
	}
}

// modules.yaml is enough to have the same modules in another copy.
func TestModulesOfAClone(t *testing.T) {
	g, a := withModules(t)
	ctx := t.Context()
	g.Add("wall", "1.0.0", "", "one")
	g.Publish(1)
	if _, err := a.OfficialModules(ctx, ModuleAsk{Names: []string{"wall"}}); err != nil {
		t.Fatal(err)
	}
	g.Add("wall", "1.1.0", "", "two")
	g.Publish(2)
	save(t, filepath.Join(a.Dir, "tasks/t.yaml"), "- name: t\n  hosts: all\n  steps:\n    - name: x\n      module.wall: {}\n")
	lint := func() string {
		t.Helper()
		all, err := a.Lint(ctx, []string{"tasks/t.yaml"})
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		for _, p := range all {
			out += p.Message + "\n"
		}
		return out
	}
	if got := lint(); strings.Contains(got, "wall") {
		t.Error(got)
	}
	if err := os.RemoveAll(filepath.Join(a.Dir, "modules")); err != nil {
		t.Fatal(err)
	}
	if got := lint(); !strings.Contains(got, "To bring them: cops module install\n") {
		t.Error(got)
	}
	if s := state(t, a, "wall", false); !s.Missing || s.Version != "1.0.0" || !slices.Equal(s.UsedBy, []string{"t"}) {
		t.Errorf("%+v", s)
	}
	yaml := text(t, a.Dir, project.ModulesFile)
	if got, err := a.OfficialModules(ctx, ModuleAsk{}); err != nil || len(got) != 1 || got[0] != (ModuleChange{Name: "wall", To: "1.0.0"}) {
		t.Errorf("%+v %v", got, err)
	}
	if text(t, a.Dir, project.ModulesFile) != yaml || strings.Contains(lint(), "wall") {
		t.Error("it is not the same as before")
	}

	// The sum in the project is not the one that was signed.
	if err := os.RemoveAll(filepath.Join(a.Dir, "modules")); err != nil {
		t.Fatal(err)
	}
	i := strings.Index(yaml, "sha256: ") + 8
	save(t, filepath.Join(a.Dir, project.ModulesFile), yaml[:i]+strings.Repeat("0", 64)+yaml[i+64:])
	if _, err := a.OfficialModules(ctx, ModuleAsk{}); !errors.Is(err, official.ErrUntrusted) {
		t.Error(err)
	}
	only(t, a)
	// Nor is one whose version has a defect brought, and who has it is told.
	save(t, filepath.Join(a.Dir, project.ModulesFile), yaml)
	m := &g.List.Modules[0]
	m.Versions[1].Defect = "it closes SSH"
	g.Publish(3)
	if got, err := a.OfficialModules(ctx, ModuleAsk{}); err != nil || !strings.Contains(got[0].Kept, "it closes SSH. To have another version: cops module update wall") {
		t.Errorf("%+v %v", got, err)
	}
	if s := state(t, a, "wall", false); s.Defect != "it closes SSH" {
		t.Errorf("%+v", s)
	}
	if got, err := a.OfficialModules(ctx, ModuleAsk{Update: true}); err != nil || got[0].To != "1.1.0" {
		t.Errorf("%+v %v", got, err)
	}
	if s := state(t, a, "wall", false); s.Defect != "" {
		t.Errorf("%+v", s)
	}
}

func TestDisabledModule(t *testing.T) {
	_, a := withModules(t)
	ctx := t.Context()
	save(t, filepath.Join(a.Dir, "modules/mine/module.yaml"), "module: mine\nrun: x\n")
	save(t, filepath.Join(a.Dir, "modules/mine/x"), "#!/bin/sh\n")
	save(t, filepath.Join(a.Dir, "hosts.yaml"), "hosts: {a: }\n")
	save(t, filepath.Join(a.Dir, "tasks/in.yaml"), "- name: in\n  hosts: all\n  steps:\n    - name: x\n      module.mine: {}\n")
	save(t, filepath.Join(a.Dir, "tasks/out.yaml"), "- name: out\n  hosts: all\n  steps:\n    - name: y\n      task: in\n")
	const want = `the module "module.mine" is disabled in this project. To use it again: cops module enable mine`
	says(t, a.DisableModule(ctx, "mine", true), "")
	says(t, a.DisableModule(ctx, "module.mine", true), "") // again
	if got := text(t, a.Dir, project.ModulesFile); !strings.HasSuffix(got, "modules:\n  mine:\n    disabled: true\n") {
		t.Error(got)
	}
	// Alone, by another task and only to look: before anything runs.
	for _, task := range []string{"in", "out"} {
		for _, check := range []bool{false, true} {
			_, err := a.Start(ctx, RunRequest{Task: task, Check: check, By: Caller{Role: Admin}})
			says(t, err, want)
		}
	}
	all, err := a.Lint(ctx, nil)
	if err != nil || !slices.ContainsFunc(all, func(p project.Problem) bool { return strings.Contains(p.Message, want) }) {
		t.Errorf("%+v %v", all, err)
	}
	if s := state(t, a, "mine", false); !s.Disabled || s.Source != Yours || !slices.Equal(s.UsedBy, []string{"in"}) {
		t.Errorf("%+v", s)
	}
	says(t, a.DisableModule(ctx, "file", true), "built in")
	says(t, a.DisableModule(ctx, "core.file", true), "built in")
	says(t, a.DisableModule(ctx, "nope", true), "not found")
	says(t, a.DeleteModule(ctx, "../tasks"), "not found")
	says(t, a.DisableModule(ctx, "mine", false), "")
	if all, err := a.Lint(ctx, []string{"tasks/in.yaml"}); err != nil || slices.ContainsFunc(all, func(p project.Problem) bool { return strings.Contains(p.Message, "disabled") }) {
		t.Errorf("%+v %v", all, err)
	}

	// When nobody can know what is disabled, nothing of the project is used.
	save(t, filepath.Join(a.Dir, project.ModulesFile), "modules: [\n")
	_, err = a.Start(ctx, RunRequest{Task: "in", By: Caller{Role: Admin}})
	says(t, err, "not known which modules are disabled")
	says(t, a.DisableModule(ctx, "mine", true), project.ModulesFile)
}

func TestModuleFromAFile(t *testing.T) {
	g, a := withModules(t)
	ctx := t.Context()
	give := func(b []byte, ask ModuleAsk, act bool, trust string) (ModuleFile, error) {
		return a.ModuleFrom(ctx, bytes.NewReader(b), ask, act, trust)
	}
	b := g.Module("mine", "0.1.0", "hello")
	got, err := give(b, ModuleAsk{}, false, "")
	if err != nil || got.Name != "mine" || len(got.Files) != 2 || !got.Files[0].Program || len(got.Changes) > 0 {
		t.Errorf("%+v %v", got, err)
	}
	only(t, a)
	_, err = give(b, ModuleAsk{}, false, strings.Repeat("0", 64))
	says(t, err, "not the file that was shown")
	only(t, a)
	_, err = give(b, ModuleAsk{Names: []string{"mine"}}, true, "")
	says(t, err, official.Everything)
	if got, err := give(b, ModuleAsk{}, false, got.SHA256); err != nil || len(got.Changes) != 1 {
		t.Errorf("%+v %v", got, err)
	}
	if s := state(t, a, "mine", false); s.Source != FromFile || s.Version != "0.1.0" || s.Changed {
		t.Errorf("%+v", s)
	}
	_, err = give(b, ModuleAsk{}, false, got.SHA256)
	says(t, err, "nothing takes its place")

	// All the official ones, with no internet at all.
	g.Add("wall", "1.0.0", "", "one")
	g.Add("wall", "1.1.0", "", "two")
	g.Publish(1)
	all := g.Everything()
	g.Off = true
	if got, err := give(all, ModuleAsk{}, false, ""); err != nil || len(got.Official) != 1 || !got.Official[0].Available {
		t.Errorf("%+v %v", got, err)
	}
	if got, err := give(all, ModuleAsk{Names: []string{"wall"}}, true, ""); err != nil || len(got.Changes) != 1 || got.Changes[0].To != "1.1.0" {
		t.Errorf("%+v %v", got, err)
	}
	if s := state(t, a, "wall", false); s.Source != Official {
		t.Errorf("%+v", s)
	}
	only(t, a, "mine", "wall")

	// A link in the project does not take it to another place.
	says(t, a.DeleteModule(ctx, "mine"), "")
	says(t, a.DeleteModule(ctx, "wall"), "")
	out := t.TempDir()
	if err := errors.Join(os.Remove(filepath.Join(a.Dir, "modules")), os.Symlink(out, filepath.Join(a.Dir, "modules"))); err != nil {
		t.Fatal(err)
	}
	if _, err := give(all, ModuleAsk{Names: []string{"wall"}}, true, ""); err == nil {
		t.Error("it followed the link")
	}
	if left, _ := os.ReadDir(out); len(left) > 0 {
		t.Error("it wrote outside of the project")
	}
}

// A backup has the modules, and what is known about them.
func TestModulesInTheBackup(t *testing.T) {
	g, a := withModules(t)
	ctx := t.Context()
	g.Add("wall", "1.0.0", "", "one")
	g.Publish(1)
	if _, err := a.OfficialModules(ctx, ModuleAsk{Names: []string{"wall"}}); err != nil {
		t.Fatal(err)
	}
	says(t, a.DisableModule(ctx, "wall", true), "")
	save(t, filepath.Join(a.Dir, ".capiops/module-HALF/x"), "left by one that was cut")
	f, err := a.home.Backup(ctx, "a good password", "p")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h, _ := newHome(t)
	if _, err := h.Restore(ctx, f, "a good password", ""); err != nil {
		t.Fatal(err)
	}
	b, err := h.Project("p")
	if err != nil {
		t.Fatal(err)
	}
	g.Off = true
	if s := state(t, b, "wall", false); s.Source != Official || !s.Disabled || s.Changed || s.Missing {
		t.Errorf("%+v", s)
	}
	if info, err := os.Stat(filepath.Join(b.Dir, "modules/wall/wall")); err != nil || info.Mode().Perm() != 0o755 {
		t.Error(info, err)
	}
	only(t, b, "wall")
}
