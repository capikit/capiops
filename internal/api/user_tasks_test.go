package api

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// An operator runs only the tasks that they were given, in every way to ask.
func TestOperatorTasks(t *testing.T) {
	fakeSSH(t)
	t.Setenv(vault.EnvPassword, "")
	ctx, root := t.Context(), filepath.Join(t.TempDir(), "projects")
	const tasks = `
- {name: check disk, hosts: web, steps: [{run: echo disk}]}
- {name: deploy, hosts: web, steps: [{run: echo deployed}]}
- {name: all, hosts: web, steps: [{run: echo oi}]}
- {name: both, hosts: web, steps: [{task: deploy}]}
`
	write := func(project, name, text string) {
		t.Helper()
		at := filepath.Join(root, project, name)
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"p", "other"} {
		write(p, project.HostsFile, "hosts: {web1: {groups: [web]}, db: }")
		write(p, "tasks/x.yaml", tasks)
	}
	h := openHome(t, filepath.Join(root, "p"), "")
	srv := httptest.NewServer(Serve(h, Network{Token: "the-owner", Central: true, Log: slog.New(slog.DiscardHandler)}))
	defer srv.Close()
	owner := as(srv.URL, "the-owner")
	in := func(project string, tasks []string) store.Access {
		return store.Access{Project: project, Role: "operator", On: []string{"web"}, Tasks: tasks}
	}
	create := func(name string, a ...store.Access) *Client {
		t.Helper()
		var out Token
		if err := owner.Do(ctx, http.MethodPost, "/users", User{Name: name, Access: a}, &out); err != nil {
			t.Fatal(err)
		}
		return as(srv.URL, out.Token)
	}
	of := func(name, project string) []string {
		t.Helper()
		var all []store.User
		if err := owner.Do(ctx, http.MethodGet, "/users", nil, &all); err != nil {
			t.Fatal(err)
		}
		for _, u := range all {
			for _, a := range u.Access {
				if u.Name == name && a.Project == project {
					return a.Tasks
				}
			}
		}
		return nil
	}
	edit := func(a ...store.Access) error {
		return owner.Do(ctx, http.MethodPut, "/users/maria", User{Access: a}, nil)
	}
	plan := func(c *Client, project, task string) error {
		return c.Do(ctx, http.MethodPost, "/projects/"+project+"/plan", app.RunRequest{Task: task}, nil)
	}

	// What is said wrong gives nothing, and never all.
	everywhere := in("all", []string{"deploy"})
	everywhere.On = []string{"all"}
	for want, a := range map[string]store.Access{
		"say which tasks":              in("p", []string{}),
		`no task "nope"`:               in("p", []string{"deploy", "nope"}),
		`no task ""`:                   in("p", []string{""}),
		"it goes alone":                in("p", []string{"all", "deploy"}),
		"runs all the tasks":           everywhere,
		"a viewer runs nothing":        {Project: "p", Role: "viewer", Tasks: []string{"deploy"}},
		"and an admin runs everything": {Project: "p", Role: "admin", Tasks: []string{"all"}},
	} {
		if err := owner.Do(ctx, http.MethodPost, "/users", User{Name: "x", Access: []store.Access{a}}, nil); code(err) != "invalid" || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}

	// Maria has one in p, all in other. Joao has all everywhere, but one in p.
	maria := create("maria", in("p", []string{"check disk", "both"}), in("other", nil))
	joao := create("joao", store.Access{Project: "all", Role: "operator", On: []string{"all"}}, in("p", []string{"check disk"}))
	if got := of("maria", "other"); !slices.Equal(got, []string{"all"}) {
		t.Errorf("without tasks: %v", got)
	}
	a, err := h.Project("p")
	if err != nil {
		t.Fatal(err)
	}
	id, err := a.Store.StartRun(ctx, store.Run{Task: "deploy", Hosts: []string{"web1"}}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Store.EndRun(ctx, id, &core.Summary{Hosts: []core.HostSummary{{Host: "web1", Failed: true}}}); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]*Client{"maria": maria, "joao": joao} {
		for what, r := range map[string]app.RunRequest{
			"run": {Task: "deploy"}, "check": {Task: "deploy", Check: true}, "failed": {Task: "deploy", Failed: true},
			"with a host": {Task: "deploy", Hosts: []string{"web1"}}, "the one called all": {Task: "all"}, "command": {Command: "id", Hosts: []string{"web1"}},
		} {
			for _, path := range []string{"/runs", "/plan"} {
				if err := c.Do(ctx, http.MethodPost, "/projects/p"+path, r, nil); code(err) != "forbidden" {
					t.Errorf("%s, %s in %s: %v", name, what, path, err)
				}
			}
		}
		if err := plan(c, "p", "check disk"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if err := plan(c, "other", "deploy"); err != nil {
			t.Errorf("%s in the other: %v", name, err)
		}
	}
	if err := plan(maria, "p", "deploy"); err == nil || !strings.Contains(err.Error(), `maria cannot run the task "deploy", only: check disk, both`) {
		t.Error(err)
	}
	if runs, err := a.Store.Runs(ctx, store.Which{}, 10); err != nil || len(runs) != 1 {
		t.Errorf("something ran: %+v %v", runs, err)
	}
	// One that calls another runs whole.
	var started Started
	if err := maria.Do(ctx, http.MethodPost, "/projects/p/runs", app.RunRequest{Task: "both"}, &started); err != nil {
		t.Fatal(err)
	}
	if run, events := watch(t, maria.In("p"), "2"); run.Summary.Failed() != 0 || !strings.Contains(events[len(events)-1].Result.Output+events[0].Result.Output, "deployed") {
		t.Errorf("%+v %+v", run, events)
	}

	// The list says which ones, only to an operator.
	for c, want := range map[*Client][]string{maria: {"all", "deploy"}, joao: {"all", "both", "deploy"}, owner: nil} {
		var all []Task
		if err := c.Do(ctx, http.MethodGet, "/projects/p/tasks", nil, &all); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, x := range all {
			if x.NotGiven {
				got = append(got, x.Name)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("not given: %v, not %v", got, want)
		}
	}
	var seen []Project
	if err := maria.Do(ctx, http.MethodGet, "/projects", nil, &seen); err != nil || len(seen) != 2 || !slices.Equal(seen[1].Runs, []string{"check disk", "both"}) {
		t.Errorf("%+v %v", seen, err)
	}

	// Another name for the task takes it away, and does not get in the way of
	// changing the rest. A new one with the old name is allowed.
	write("p", "tasks/x.yaml", strings.Replace(tasks, "check disk", "look at the disk", 1))
	if err := plan(maria, "p", "look at the disk"); code(err) != "forbidden" {
		t.Errorf("another name: %v", err)
	}
	if err := plan(maria, "p", "check disk"); err == nil {
		t.Error("a task that is not there")
	}
	moved := in("p", []string{"check disk"})
	moved.On = []string{"web", "db"}
	if err := edit(moved); err != nil {
		t.Error(err)
	}
	if err := owner.Do(ctx, http.MethodPost, "/users", User{Name: "x", Access: []store.Access{moved}}, nil); code(err) != "invalid" {
		t.Errorf("for another user: %v", err)
	}
	write("p", "tasks/x.yaml", tasks)
	if err := plan(maria, "p", "check disk"); err != nil {
		t.Errorf("the name is back: %v", err)
	}

	// A program that does not know about the tasks does not give more of them.
	if err := edit(in("p", nil)); err != nil || !slices.Equal(of("maria", "p"), []string{"check disk"}) {
		t.Errorf("%v %v", of("maria", "p"), err)
	}
	if err := edit(in("p", []string{})); code(err) != "invalid" {
		t.Errorf("an empty list: %v", err)
	}
	if err := plan(maria, "p", "deploy"); code(err) != "forbidden" {
		t.Errorf("after the edits: %v", err)
	}
	if err := edit(in("p", []string{"all"})); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"deploy", "check disk", "all"} {
		if err := plan(maria, "p", name); err != nil {
			t.Errorf("with all, %s: %v", name, err)
		}
	}
}

// With nothing said of the tasks, nothing runs, and an admin that a limit makes
// an operator runs them all.
func TestCallerTasks(t *testing.T) {
	if (app.Caller{Role: app.Operator}).Given("x") || (app.Caller{Role: app.Viewer, Tasks: []string{"all"}}).Given("x") || (app.Caller{}).Given("x") {
		t.Error("given by mistake")
	}
	if (app.Caller{Role: app.Operator, Tasks: []string{"all", "y"}}).Given("x") {
		t.Error("all is only for the word alone")
	}
	for _, who := range []app.Who{{Owner: true, Most: app.Operator}, {Access: []store.Access{{Project: "all", Role: "admin"}}, Most: app.Operator}} {
		if c := who.In("p"); c.Role != app.Operator || !c.Given("x") {
			t.Errorf("%+v", c)
		}
	}
	some := app.Who{Access: []store.Access{{Project: "p", Role: "operator", On: []string{"web"}, Tasks: []string{"x"}}}, Most: app.Operator}
	if c := some.In("p"); !c.Given("x") || c.Given("y") {
		t.Errorf("%+v", c)
	}
	some.Most = app.Viewer
	if some.In("p").Given("x") {
		t.Error("a viewer runs nothing")
	}
}

// An agent is told which ones it can run, and why it cannot run another.
func TestAgentTasks(t *testing.T) {
	h, owner, v := agentServer(t, true)
	a, err := h.Project("p")
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(os.MkdirAll(filepath.Join(a.Dir, "tasks"), 0o755), os.WriteFile(filepath.Join(a.Dir, "tasks", "agent.yaml"),
		[]byte("- {name: mine, hosts: a, steps: [{run: id}]}\n- {name: theirs, hosts: a, steps: [{run: id}]}\n"), 0o644)); err != nil {
		t.Fatal(err)
	}
	var out Token
	if err := owner.Do(t.Context(), http.MethodPost, "/users", User{Name: "maria", Access: []store.Access{{Project: "p", Role: "operator", On: []string{"a"}, Tasks: []string{"mine"}}}}, &out); err != nil {
		t.Fatal(err)
	}
	key, _ := v.enter(as(owner.Base, out.Token), AgentAnswer{Approve: true})
	for _, most := range []string{"admin", "operator"} {
		if err := h.SetSetting(t.Context(), config.Agents, most); err != nil {
			t.Fatal(err)
		}
		s, err := v.use(key)
		if err != nil {
			t.Fatal(err)
		}
		if out, ok := call(t, s, "list_tasks", nil); !ok || strings.Count(out, `"not_given":true`) != strings.Count(out, `"name":`)-1 {
			t.Error(out)
		}
		for _, tool := range []string{"run_task", "preview_task"} {
			if out, ok := call(t, s, tool, map[string]any{"task": "theirs"}); ok || !strings.Contains(out, `cannot run the task "theirs", only: mine`) {
				t.Errorf("up to %s, %s: %s", most, tool, out)
			}
		}
	}
}
