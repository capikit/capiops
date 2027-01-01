package api

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// The service of this computer and the client of a server are the same app.API:
// for the same thing they give the same answer, and the same error.
func TestBothSidesAreTheSame(t *testing.T) {
	fakeSSH(t)
	h := openHome(t, newProject(t), "")
	h.Central = true
	here, there := app.API(h.For(app.By{Who: app.Owner})), app.API(Local(New(h)))
	ctx := t.Context()
	if err := here.CreateVault(ctx, "a good master one"); err != nil {
		t.Fatal(err)
	}
	if _, err := there.SaveSecret(ctx, "p", "x", app.SecretEdit{Generate: true}); err != nil {
		t.Fatal(err)
	}
	id, err := there.Start(ctx, "p", app.RunRequest{Command: "echo hello", Hosts: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	follow := func(a app.API) (any, error) {
		var all []app.Event
		run, err := a.Follow(ctx, "p", id, 0, func(e app.Event) error { all = append(all, e); return nil }, func(app.Began) error { return nil })
		return map[string]any{"run": run, "events": all}, err
	}
	if _, err := follow(here); err != nil {
		t.Fatal(err)
	}
	open := app.Open{File: "tasks/z.yaml", Text: "- name: z\n  steps:\n    - fil", Line: 3, Column: 9}
	for name, ask := range map[string]func(ctx context.Context, a app.API) (any, error){
		"Me":           func(ctx context.Context, a app.API) (any, error) { return a.Me(ctx) },
		"Status":       func(ctx context.Context, a app.API) (any, error) { return a.Status(ctx) },
		"HomeSettings": func(ctx context.Context, a app.API) (any, error) { return a.HomeSettings(ctx) },
		"Changes": func(ctx context.Context, a app.API) (any, error) {
			return a.Changes(ctx, app.AuditAsk{Since: "2026-01-01"})
		},
		"wrong Changes": func(ctx context.Context, a app.API) (any, error) { return a.Changes(ctx, app.AuditAsk{Since: "soon"}) },
		"Projects":      func(ctx context.Context, a app.API) (any, error) { return a.Projects(ctx) },
		"Settings":      func(ctx context.Context, a app.API) (any, error) { return a.Settings(ctx, "p") },
		"Hosts":         func(ctx context.Context, a app.API) (any, error) { return a.Hosts(ctx, "p") },
		"no project":    func(ctx context.Context, a app.API) (any, error) { return a.Hosts(ctx, "no/pe") },
		"Tasks":         func(ctx context.Context, a app.API) (any, error) { return a.Tasks(ctx, "p") },
		"File":          func(ctx context.Context, a app.API) (any, error) { return a.File(ctx, "p", "tasks/lento.yaml") },
		"no File":       func(ctx context.Context, a app.API) (any, error) { return a.File(ctx, "p", "tasks/nope.yaml") },
		"Lint":          func(ctx context.Context, a app.API) (any, error) { return a.Lint(ctx, "p", nil) },
		"Lint of one": func(ctx context.Context, a app.API) (any, error) {
			return a.Lint(ctx, "p", []string{"tasks/lento.yaml"})
		},
		"Templates":     func(ctx context.Context, a app.API) (any, error) { return a.Templates(ctx, "p") },
		"all Templates": func(ctx context.Context, a app.API) (any, error) { return a.Templates(ctx, "") },
		"Template":      func(ctx context.Context, a app.API) (any, error) { return a.Template(ctx, "p", "nginx", "my web") },
		"Problems":      func(ctx context.Context, a app.API) (any, error) { return a.Problems(ctx, "p", open) },
		"Complete":      func(ctx context.Context, a app.API) (any, error) { return a.Complete(ctx, "p", open) },
		"Help":          func(ctx context.Context, a app.API) (any, error) { return a.Help(ctx, "p", open) },
		"Modules":       func(ctx context.Context, a app.API) (any, error) { return a.Modules(ctx, "p", false) },
		"all Modules":   func(ctx context.Context, a app.API) (any, error) { return a.Modules(ctx, "", false) },
		"Plan": func(ctx context.Context, a app.API) (any, error) {
			return a.Plan(ctx, "p", app.RunRequest{Task: "lento"})
		},
		"wrong Start": func(ctx context.Context, a app.API) (any, error) { return a.Start(ctx, "p", app.RunRequest{}) },
		"Runs": func(ctx context.Context, a app.API) (any, error) {
			return a.Runs(ctx, "p", store.Which{Task: "exec"}, 5)
		},
		"Run":         func(ctx context.Context, a app.API) (any, error) { return a.Run(ctx, "p", id) },
		"no Run":      func(ctx context.Context, a app.API) (any, error) { return a.Run(ctx, "p", 999) },
		"Follow":      func(_ context.Context, a app.API) (any, error) { return follow(a) },
		"Approvals":   func(ctx context.Context, a app.API) (any, error) { return a.Approvals(ctx, "p", "", 0) },
		"Schedules":   func(ctx context.Context, a app.API) (any, error) { return a.Schedules(ctx, "p") },
		"VaultStatus": func(ctx context.Context, a app.API) (any, error) { return a.VaultStatus(ctx) },
		"Secrets":     func(ctx context.Context, a app.API) (any, error) { return a.Secrets(ctx, "p") },
		"Secret":      func(ctx context.Context, a app.API) (any, error) { return a.Secret(ctx, "p", "x") },
		"used Secret": func(ctx context.Context, a app.API) (any, error) { return nil, a.DeleteSecret(ctx, "p", "x", false) },
		"Users":       func(ctx context.Context, a app.API) (any, error) { return a.Users(ctx) },
		"Keys":        func(ctx context.Context, a app.API) (any, error) { return a.Keys(ctx) },
	} {
		said := func(a app.API) string {
			out, err := ask(ctx, a)
			if err != nil {
				out = app.ErrorOf(err)
			}
			b, err := json.Marshal(out)
			if err != nil {
				t.Fatal(name, err)
			}
			return string(b)
		}
		if a, b := said(here), said(there); a != b {
			t.Errorf("%s\nhere:  %.700s\nthere: %.700s", name, a, b)
		}
	}
}

// The parts only meet in app.API: who changes one does not open the others.
func TestWhoKnowsWhom(t *testing.T) {
	const ours = "github.com/capikit/capiops/internal/"
	for name, never := range map[string][]string{
		"app":   {"net/http", ours + "api", ours + "mcp", ours + "cli"},
		"store": {"net/http", ours + "app", ours + "api", ours + "mcp", ours + "cli"},
		"mcp":   {"net/http", ours + "api", ours + "cli"},
		"api":   {ours + "cli"},
	} {
		out, err := exec.Command("go", "list", "-f", `{{join .Imports "\n"}}`, ours+name).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		for _, x := range strings.Fields(string(out)) {
			for _, bad := range never {
				if x == bad {
					t.Errorf("internal/%s imports %s", name, x)
				}
			}
		}
	}
	// The store is of app. The others only know its types.
	out, _ := exec.Command("grep", "-rlE", `\.Store\.|store\.Open`, "--include=*.go", "--exclude=*_test.go", ".", "../mcp", "../cli").CombinedOutput()
	if len(out) > 0 {
		t.Errorf("these go to the store without app.API: %s", out)
	}
}
