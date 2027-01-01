package api

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/mcp"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// agent is one that is connected to a project.
func agent(t *testing.T, dir string) (ask func(tool string, in map[string]any) (string, bool), c *Client, s *sdk.ClientSession) {
	t.Helper()
	h := openHome(t, dir, "")
	all := Local(New(h))
	c = all.In("p")
	server := mcp.New("v0", func(ctx context.Context, project string, _ mcp.Need, do func(context.Context, mcp.Desk) error) error {
		return do(ctx, mcp.Desk{Project: cmp.Or(project, "p"), API: all})
	}, false)
	near, far := sdk.NewInMemoryTransports()
	if _, err := server.Connect(t.Context(), far, nil); err != nil {
		t.Fatal(err)
	}
	s, err := sdk.NewClient(&sdk.Implementation{Name: "test"}, nil).Connect(t.Context(), near, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return func(tool string, in map[string]any) (string, bool) {
		t.Helper()
		if in == nil {
			in = map[string]any{}
		}
		res, err := s.CallTool(t.Context(), &sdk.CallToolParams{Name: tool, Arguments: in})
		if err != nil {
			t.Fatalf("%s: %v", tool, err)
		}
		return res.Content[0].(*sdk.TextContent).Text, !res.IsError
	}, c, s
}

func TestAgentWritesTask(t *testing.T) {
	dir := newProject(t)
	ask, _, _ := agent(t, dir)
	const file = "tasks/site.yaml"
	good := "- name: my site\n  hosts: a\n  vars: { port: }\n  steps:\n    - name: say\n      run: echo ${{ port }}\n"

	if out, ok := ask("save_file", map[string]any{"file": file, "text": "- name: x\n  hosts: a\n  steps: [{nope: 1}]\n"}); !ok || !strings.Contains(out, "unknown module") || !strings.Contains(out, `"saved":false`) {
		t.Fatalf("a mistake: %v %s", ok, out)
	}
	if _, err := os.Stat(filepath.Join(dir, file)); err == nil {
		t.Fatal("a file with a mistake was saved")
	}
	out, ok := ask("save_file", map[string]any{"file": file, "text": good})
	if !ok || !strings.Contains(out, `"saved":true`) || !strings.Contains(out, `"name":"my site"`) || !strings.Contains(out, `"needs":["port"]`) {
		t.Fatalf("%v %s", ok, out)
	}
	if out, ok := ask("save_file", map[string]any{"file": file, "text": good}); ok || !strings.Contains(out, "get_file") {
		t.Errorf("it replaced a file that it did not read: %s", out)
	}
	out, _ = ask("get_file", map[string]any{"file": file})
	var f app.File
	if err := json.Unmarshal([]byte(out), &f); err != nil || f.Text != good {
		t.Fatalf("%v: %s", err, out)
	}
	if out, ok := ask("save_file", map[string]any{"file": file, "text": good + "# more\n", "mark": f.Mark}); !ok || !strings.Contains(out, `"saved":true`) {
		t.Errorf("%v %s", ok, out)
	}
}

func TestAgentStaysInTheProject(t *testing.T) {
	dir := newProject(t)
	ask, _, _ := agent(t, dir)
	for _, file := range []string{"tasks/../hosts.yaml", "../p/hosts.yaml", "/etc/passwd", "tasks/../../../x.yaml", "./hosts.yaml", "tasks/x.sh", ".capiops/capiops.db"} {
		for _, name := range []string{"get_file", "save_file", "lint_file"} {
			in := map[string]any{"file": file}
			if name != "get_file" {
				in["text"] = "- name: a\n  hosts: a\n  steps: [{run: id}]\n"
			}
			if out, ok := ask(name, in); ok {
				t.Errorf("%s took %s: %s", name, file, out)
			}
		}
	}
}

// An agent runs what a person can, and the history says that it was one.
func TestAgentRuns(t *testing.T) {
	fakeSSH(t)
	dir := newProject(t)
	ask, c, _ := agent(t, dir)
	mark := filepath.Join(t.TempDir(), "made")
	text := "- name: make\n  hosts: a\n  steps:\n    - name: file\n      file: { path: " + mark + ", state: present, content: x }\n"
	if out, ok := ask("save_file", map[string]any{"file": "tasks/make.yaml", "text": text}); !ok {
		t.Fatal(out)
	}
	if out, ok := ask("preview_task", map[string]any{"task": "make"}); !ok || !strings.Contains(out, `"changed":1`) || !strings.Contains(out, `"check":true`) {
		t.Fatalf("%v %s", ok, out)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Fatal("the preview changed something")
	}
	if out, ok := ask("run_task", map[string]any{"task": "make"}); !ok || !strings.Contains(out, `"state":"ended"`) {
		t.Fatalf("%v %s", ok, out)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Fatal(err)
	}
	if out, ok := ask("run_command", map[string]any{"command": "echo hello; exit 3", "hosts": []string{"a"}}); !ok || !strings.Contains(out, "hello") || !strings.Contains(out, `"failed":true`) {
		t.Fatalf("%v %s", ok, out)
	}
	if out, ok := ask("run_task", map[string]any{"task": "make", "hosts": []string{""}}); ok || !strings.Contains(out, "empty name") {
		t.Errorf("%v %s", ok, out)
	}
	// Where nothing failed, or it is not known, it never goes to all the hosts.
	for want, in := range map[string]map[string]any{
		"Nothing ran. There is nothing to repeat: execution 2,": {"task": "make", "failed": true},
		"no execution of lento":                                 {"task": "lento", "failed": true},
		"but not both":                                          {"task": "make", "failed": true, "hosts": []string{"a"}},
	} {
		if out, ok := ask("run_task", in); ok != strings.HasPrefix(want, "Nothing") || !strings.Contains(out, want) {
			t.Errorf("%v %s", ok, out)
		}
	}
	if err := c.Do(t.Context(), http.MethodPost, "/runs", app.RunRequest{Command: "id", Failed: true}, nil); code(err) != "invalid" {
		t.Error(err)
	}
	if out, ok := ask("list_executions", map[string]any{"failed": true}); !ok || !strings.Contains(out, `"id":3`) || strings.Contains(out, `"id":2`) {
		t.Errorf("%v %s", ok, out)
	}
	if out, ok := ask("list_executions", map[string]any{"failed": true, "task": "make"}); !ok || strings.TrimSpace(out) != "[]" {
		t.Errorf("%v %s", ok, out)
	}
	var runs []store.Run
	if err := c.Do(t.Context(), http.MethodGet, "/runs", nil, &runs); err != nil || len(runs) != 3 || !runs[0].Agent || runs[0].Who() != "an AI agent" {
		t.Errorf("%v %+v", err, runs)
	}

	// A long one gives the word back, and goes on until it is stopped.
	out, ok := ask("run_task", map[string]any{"task": "lento", "wait": 1})
	if !ok || !strings.Contains(out, `"state":"running"`) || !strings.Contains(out, "stop_execution") {
		t.Fatalf("%v %s", ok, out)
	}
	if out, ok := ask("stop_execution", map[string]any{"id": 4}); !ok {
		t.Fatal(out)
	}
	if out, _ := ask("get_execution", map[string]any{"id": 4, "wait": 10}); !strings.Contains(out, `"state":"ended"`) || !strings.Contains(out, `"stopped":true`) || strings.Contains(out, `"failed":true`) {
		t.Error(out)
	}
	// Stopped is not failed, but it is still where the task has to be repeated.
	if out, _ := ask("list_executions", map[string]any{"failed": true, "task": "lento"}); strings.TrimSpace(out) != "[]" {
		t.Error(out)
	}
	if out, ok := ask("run_task", map[string]any{"task": "lento", "failed": true, "wait": 1}); !ok || !strings.Contains(out, `"state":"running"`) {
		t.Errorf("%v %s", ok, out)
	}
	if out, ok := ask("stop_execution", map[string]any{"id": 5}); !ok {
		t.Error(out)
	}
	ask("get_execution", map[string]any{"id": 5, "wait": 10})
}

func TestAgentManages(t *testing.T) {
	dir := newProject(t)
	ask, c, _ := agent(t, dir)
	must := func(tool string, in map[string]any, want string) {
		t.Helper()
		if out, ok := ask(tool, in); !ok || !strings.Contains(out, want) {
			t.Errorf("%s: %v %s", tool, ok, out)
		}
	}
	if out, ok := ask("set_secret", map[string]any{"name": "x"}); ok || !strings.Contains(out, "cops vault init") {
		t.Errorf("without a vault: %s", out)
	}
	if err := home(c).Do(t.Context(), http.MethodPost, "/vault", Password{"a good master one"}, nil); err != nil {
		t.Fatal(err)
	}
	must("set_secret", map[string]any{"name": "x"}, "${{ vault.x }}")
	must("list_secrets", nil, `"name":"x"`)
	if out, ok := ask("delete_secret", map[string]any{"name": "x"}); ok || !strings.Contains(out, "task senha") {
		t.Errorf("a secret that is used: %v %s", ok, out)
	}
	must("delete_secret", map[string]any{"name": "x", "force": true}, "Deleted")
	must("set_secret", map[string]any{"name": "key", "kind": "ssh_key", "generate": true, "user": "deploy"}, "ssh-ed25519 ")
	must("get_secret", map[string]any{"name": "key"}, `"user":"deploy"`)
	if err := os.WriteFile(filepath.Join(dir, "hosts.yaml"), []byte("hosts:\n  a:\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	must("add_host", map[string]any{"name": "b", "address": "192.0.2.7", "access": "key"}, "Added")
	must("get_secret", map[string]any{"name": "key"}, `"as":"access"`)
	if out, ok := ask("set_secret", map[string]any{"name": "key", "generate": true}); ok || !strings.Contains(out, "host b (") || !strings.Contains(out, "a person does it, with `cops vault set key`") {
		t.Errorf("the key of a host was replaced: %v %s", ok, out)
	}
	private, err := secret.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	for name, in := range map[string]map[string]any{
		"as a value": {"name": "k", "value": private}, "as a field": {"name": "k", "kind": "fields", "fields": map[string]string{"a": private}},
		"as a key": {"name": "key", "kind": "ssh_key", "fields": map[string]string{"private_key": "x"}},
	} {
		if out, ok := ask("set_secret", in); ok || !strings.Contains(out, "does not send a private key") || strings.Contains(out, "BEGIN") {
			t.Errorf("a private key %s: %v %s", name, ok, out)
		}
	}
	must("change_setting", map[string]any{"name": "forks", "value": "7"}, "Changed")
	must("change_setting", map[string]any{"name": "log_level", "value": "warn"}, "Changed")
	must("list_settings", nil, `"value":"7"`)
	must("create_project", map[string]any{"name": "other"}, "other")
	must("list_projects", nil, `"name":"other"`)
	must("list_hosts", map[string]any{"project": "other"}, `"project":"other"`)
	for tool, in := range map[string]map[string]any{
		"add_host":     {"name": "b"},                           // without the address
		"run_task":     {"task": "lento", "sudo_password": "x"}, // it takes no password
		"list_hosts":   {"project": "nope"},
		"get_identity": {"address": "-oProxyCommand=id"},
	} {
		if out, ok := ask(tool, in); ok {
			t.Errorf("%s took %v: %s", tool, in, out)
		}
	}
}

// Every tool that reads works, and what each one says of itself is right.
func TestAgentReads(t *testing.T) {
	fakeSSH(t)
	dir := newProject(t)
	ask, c, s := agent(t, dir)
	all, err := s.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	risky := []string{"change_setting", "delete_module", "delete_schedule", "delete_secret", "enable_module", "run_command", "run_task", "save_schedule", "set_secret", "stop_execution", "trust_host"}
	for _, x := range all.Tools {
		looks := x.Name == "guide" || strings.HasPrefix(x.Name, "get_") || strings.HasPrefix(x.Name, "list_") || strings.HasPrefix(x.Name, "lint_")
		if a := x.Annotations; a.ReadOnlyHint != looks || *a.DestructiveHint != slices.Contains(risky, x.Name) {
			t.Errorf("%s says the wrong thing about what it does", x.Name)
		}
	}
	var started Started
	if err := c.Do(t.Context(), http.MethodPost, "/runs", app.RunRequest{Command: "echo hello; exit 3", Hosts: []string{"a"}}, &started); err != nil {
		t.Fatal(err)
	}
	if _, err := c.see(t.Context(), "p", "1", func(app.Event) {}); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		tool, want string
		in         map[string]any
	}{
		{"guide", "# Tasks", map[string]any{"name": "tasks"}},
		{"list_hosts", `"project":"p"`, nil},
		{"list_tasks", "tasks/lento.yaml", nil},
		{"lint_file", "unknown module", map[string]any{"file": "tasks/z.yaml", "text": "- name: z\n  steps: [{zzz: 1}]\n"}},
		{"lint_project", "errado.yaml", nil},
		{"list_modules", `"service"`, nil},
		{"get_module", "at_boot", map[string]any{"name": "service"}},
		{"list_templates", `"nginx"`, nil},
		{"get_template", "- name: web", map[string]any{"name": "nginx", "as": "web"}},
		{"list_secrets", "[]", nil},
		{"list_executions", "echo hello", nil},
		{"get_execution", "hello", map[string]any{"id": 1, "failed": true}},
	} {
		if out, ok := ask(x.tool, x.in); !ok || !strings.Contains(out, x.want) {
			t.Errorf("%s: %v %.300s", x.tool, ok, out)
		}
	}
	for x, want := range map[string]string{"guide": "there is no", "get_module": "unknown module"} {
		if out, ok := ask(x, map[string]any{"name": "../README"}); ok || !strings.Contains(out, want) {
			t.Errorf("%s: %s", x, out)
		}
	}
}
