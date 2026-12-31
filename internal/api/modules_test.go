package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/official/officialtest"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
)

func find(t *testing.T, all []Module, name string) Module {
	t.Helper()
	for _, m := range all {
		if m.Name == name {
			return m
		}
	}
	t.Errorf("there is no %s", name)
	return Module{}
}

func TestOfficialModules(t *testing.T) {
	g := officialtest.New(t)
	g.Add("wall", "1.0.0", "", "one")
	g.Publish(1)
	dir := newProject(t)
	c, ctx := client(t, dir, ""), t.Context()

	all, unseen, err := c.Modules(ctx, true)
	if err != nil || unseen != nil {
		t.Fatal(unseen, err)
	}
	if m := find(t, all, "module.wall"); !m.Available || m.BuiltIn || m.Help != "It says one" {
		t.Errorf("%+v", m)
	}
	if m := find(t, all, "file"); !m.BuiltIn || m.Source != app.BuiltIn || len(m.Options) == 0 {
		t.Errorf("%+v", m)
	}
	if err := c.Do(ctx, http.MethodPost, "/modules", ModuleNames{[]string{"wall"}}, nil); err != nil {
		t.Fatal(err)
	}

	// Without internet, all the rest is there.
	g.Off = true
	all, unseen, err = c.Modules(ctx, true)
	if code(unseen) != CodeOffline || err != nil {
		t.Error(unseen, err)
	}
	if m := find(t, all, "module.wall"); m.Available || m.Version != "1.0.0" || len(m.Options) != 1 {
		t.Errorf("%+v", m)
	}
	if err := c.Do(ctx, http.MethodPost, "/modules/update", ModuleNames{}, nil); code(err) != CodeOffline {
		t.Error(err)
	}
	g.Off = false
	g.List.Modules = nil
	g.Publish(0) // older than the one that was seen
	if err := c.Do(ctx, http.MethodPost, "/modules/update", ModuleNames{}, nil); code(err) != "untrusted" {
		t.Error(err)
	}

	// The form has to end with the file, and nothing else is taken.
	if err := c.Do(ctx, http.MethodPost, "/modules/file", nil, nil); code(err) != "invalid" {
		t.Error(err)
	}
	if err := c.Upload(ctx, "/modules/file", nil, strings.NewReader("hello"), new(app.ModuleFile)); code(err) != "invalid" {
		t.Error(err)
	}
}

// Only an admin of the project changes what runs on its hosts.
func TestWhoChangesModules(t *testing.T) {
	g := officialtest.New(t)
	g.Add("wall", "1.0.0", "", "one")
	g.Publish(1)
	h := openHome(t, newProject(t), "")
	srv := httptest.NewServer(Serve(h, Network{Token: "the-owner", Central: true, Log: h.Log}))
	defer srv.Close()
	owner := as(srv.URL, "the-owner")
	ctx := t.Context()
	for name, access := range map[string][]store.Access{"looks": can(app.Viewer), "runs": can(app.Operator, "a")} {
		var token Token
		if err := owner.Do(ctx, http.MethodPost, "/users", User{Name: name, Access: access}, &token); err != nil {
			t.Fatal(err)
		}
		who := as(srv.URL, token.Token).In("p")
		if _, unseen, err := who.Modules(ctx, true); err != nil || unseen != nil {
			t.Error(name, "sees them:", unseen, err)
		}
		for what, err := range map[string]error{
			"install": who.Do(ctx, http.MethodPost, "/modules", ModuleNames{[]string{"wall"}}, nil),
			"update":  who.Do(ctx, http.MethodPost, "/modules/update", ModuleNames{}, nil),
			"file":    who.Upload(ctx, "/modules/file", nil, bytes.NewReader(g.Module("x", "1.0.0", "x")), nil),
			"disable": who.Do(ctx, http.MethodPut, "/modules/wall", ModuleUse{true}, nil),
			"delete":  who.Do(ctx, http.MethodDelete, "/modules/wall", nil, nil),
		} {
			if code(err) != "forbidden" {
				t.Errorf("%s: %s: %v", name, what, err)
			}
		}
	}
}

func TestAgentAndModules(t *testing.T) {
	g := officialtest.New(t)
	g.Add("wall", "1.0.0", "", "one")
	g.Publish(1)
	dir := newProject(t)
	ask, _, _ := agent(t, dir)
	must := func(tool string, in map[string]any, want string) {
		t.Helper()
		if out, ok := ask(tool, in); !ok || !strings.Contains(out, want) {
			t.Errorf("%s: %v %.300s", tool, ok, out)
		}
	}
	must("list_modules", map[string]any{"available": true}, `"module.wall"`)
	must("install_modules", map[string]any{"names": []string{"wall"}}, `"to":"1.0.0"`)
	if _, err := os.Stat(filepath.Join(dir, "modules/wall/wall")); err != nil {
		t.Error(err)
	}
	must("enable_module", map[string]any{"name": "wall", "enabled": false}, "Changed")
	must("list_modules", nil, `"disabled":true`)
	must("enable_module", map[string]any{"name": "wall", "enabled": true}, "Changed")
	g.Add("wall", "1.1.0", "", "two")
	g.Publish(2)
	must("update_modules", nil, `"to":"1.1.0"`)
	must("delete_module", map[string]any{"name": "wall"}, "Deleted")
	g.Off = true
	must("list_modules", map[string]any{"available": true}, "could not be seen")
	if out, ok := ask("enable_module", map[string]any{"name": "file", "enabled": false}); ok {
		t.Error("a built-in one:", out)
	}
}

// A request to run on a protected host is about the module as it was.
func TestApprovalAndModules(t *testing.T) {
	hub := officialtest.New(t)
	hub.Add("wall", "1.0.0", "", "one")
	hub.Add("other", "1.0.0", "", "one")
	hub.Publish(1)
	g := newGuarded(t)
	must := func(method, path string, in any) {
		t.Helper()
		if err := g.do(g.maria, method, path, in, nil); err != nil {
			t.Fatal(method, path, err)
		}
	}
	must(http.MethodPost, "/modules", ModuleNames{[]string{"wall"}})
	g.write("tasks/wall.yaml", "- {name: wall, hosts: production, steps: [{name: x, module.wall: {}}]}")
	run := app.RunRequest{Task: "wall"}

	id := g.ask(g.joao, run)
	must(http.MethodPost, "/modules", ModuleNames{[]string{"other"}})
	if x := g.approval(id); x.State != store.Waiting {
		t.Error("another module ended it:", x.State)
	}
	ended := func(what string) {
		t.Helper()
		if x := g.approval(id); x.State != store.Outdated {
			t.Errorf("after %s it is %s", what, x.State)
		}
		if _, err := g.approve(g.maria, id); err == nil {
			t.Errorf("after %s it was approved", what)
		}
	}
	hub.Add("wall", "1.1.0", "", "two")
	hub.Publish(2)
	must(http.MethodPost, "/modules/update", ModuleNames{[]string{"wall"}})
	ended("an update")

	id = g.ask(g.joao, run)
	must(http.MethodPut, "/modules/wall", map[string]bool{"disabled": true})
	ended("it was disabled")
	must(http.MethodPut, "/modules/wall", map[string]bool{"disabled": false})
	ended("it was enabled again")

	// Somebody wrote in modules.yaml by hand, and the files are the same.
	id = g.ask(g.joao, run)
	at := filepath.Join(g.a.Dir, project.ModulesFile)
	was, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	g.write(project.ModulesFile, "modules: {wall: {disabled: true}}")
	g.refused(id, "disabled")
	g.write(project.ModulesFile, string(was))

	// Installed again, after somebody took it out.
	id = g.ask(g.joao, run)
	must(http.MethodDelete, "/modules/wall", nil)
	must(http.MethodPost, "/modules", ModuleNames{[]string{"wall"}})
	ended("it was installed again")
}
