package api

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// can is an access to the project of the tests.
func can(role app.Role, on ...string) []store.Access {
	return []store.Access{{Project: "p", Role: string(role), On: on}}
}

// as is a client with a token, like one that comes from the network.
func as(url, token string) *Client {
	return &Client{Base: url, HTTP: &http.Client{Transport: bearer(token)}}
}

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

func TestRoles(t *testing.T) {
	fakeSSH(t)
	t.Setenv(vault.EnvPassword, "")
	mostWrong = 1000 // it tries one in each route
	t.Cleanup(func() { mostWrong = 60 })
	ctx, dir := t.Context(), filepath.Join(t.TempDir(), "projects", "p")
	mark := filepath.Join(t.TempDir(), "broken")
	if err := os.MkdirAll(filepath.Join(dir, "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		project.HostsFile: "hosts: {web1: {groups: [web]}, web2: {groups: [web]}, db: }",
		"tasks/all.yaml": `
- {name: hello, hosts: web, vars: {who: , greeting: hi}, steps: [{run: "echo ${{ greeting }} ${{ who }}"}]}
- {name: everywhere, hosts: all, steps: [{run: echo oi}]}
- {name: nowhere, steps: [{run: echo oi}]}
- {name: slow, hosts: web1, steps: [{run: sleep 20}]}
- {name: send, hosts: web1, vars: {file: , key: }, steps: [{copy: {from: "${{ file }}", to: /tmp/x}}, {user: {name: ana, state: present, ssh_keys: "${{ key }}"}}]}
- {name: root, hosts: web1, sudo: true, steps: [{run: echo oi}]}
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := openHome(t, dir, "")
	if err := h.Create("other", ""); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(Serve(h, Network{Token: "the-owner", Central: true, Log: slog.New(slog.DiscardHandler)}))
	defer srv.Close()
	owner := as(srv.URL, "the-owner")
	create := func(u User) *Client {
		t.Helper()
		return as(srv.URL, newUser(t, owner, u))
	}
	maria := create(User{Name: "maria", Access: can(app.Operator, []string{"web"}...)})
	joao := create(User{Name: "joao", Access: can(app.Viewer)})
	phone := create(User{Name: "phone", Access: []store.Access{{Project: app.All, Role: "admin"}}})

	for name, u := range map[string]User{
		"no place": {Name: "x", Access: can(app.Operator)}, "unknown host": {Name: "x", Access: can(app.Operator, []string{"nope"}...)},
		"unknown role": {Name: "x", Access: []store.Access{{Project: "p", Role: "root"}}}, "no access": {Name: "x"}, "unknown project": {Name: "x", Access: []store.Access{{Project: "nope", Role: "viewer"}}},
		"twice": {Name: "x", Access: append(can(app.Viewer), can(app.Admin)...)}, "hosts of all projects": {Name: "x", Access: []store.Access{{Project: "all", Role: "operator", On: []string{"web"}}}}, "bad name": {Name: "A b", Access: can(app.Viewer)},
		"place of a viewer": {Name: "x", Access: can(app.Viewer, []string{"web"}...)},
	} {
		if err := owner.Do(ctx, http.MethodPost, "/users", u, nil); code(err) != "invalid" {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := owner.Do(ctx, http.MethodPost, "/users", User{Name: "maria", Access: can(app.Admin)}, nil); err == nil {
		t.Error("the same name twice")
	}

	// Where things are in this computer is only told to who looks after all of it.
	for c, told := range map[*Client]bool{owner: true, phone: true, maria: false, joao: false} {
		var all []Project
		if err := c.Do(ctx, http.MethodGet, "/projects", nil, &all); err != nil || (all[len(all)-1].Dir != "") != told {
			t.Errorf("%+v %v", all, err)
		}
	}
	ana := create(User{Name: "ana", Access: []store.Access{{Project: "other", Role: "admin"}}})
	if err := errors.Join(os.Rename(h.Dir+"/projects/other", h.Dir+"/away"), os.Symlink("/nowhere/x", h.Dir+"/projects/other")); err != nil {
		t.Fatal(err)
	}
	var gone []Project
	if err := ana.Do(ctx, http.MethodGet, "/projects", nil, &gone); err != nil || len(gone) != 1 || gone[0].Error == "" || strings.Contains(gone[0].Error, "nowhere") {
		t.Errorf("%+v %v", gone, err)
	}
	if err := ana.Do(ctx, http.MethodGet, "/projects/other/hosts", nil, nil); err == nil || strings.Contains(err.Error(), "nowhere") {
		t.Error(err)
	}
	if err := errors.Join(owner.Do(ctx, http.MethodDelete, "/users/ana", nil, nil), os.Remove(h.Dir+"/projects/other"), os.Rename(h.Dir+"/away", h.Dir+"/projects/other")); err != nil {
		t.Fatal(err)
	}

	// Every route, with each role: the list is what is applied.
	for _, r := range endpoints {
		if r.Access == public || r.Access == anyone {
			continue // TestServe has it
		}
		least := r.Access
		if least == "" {
			least = app.Admin
		}
		path := strings.NewReplacer("{project}", "p", "{id}", "999", "{name}", "none", "*", "none").Replace(r.Path)
		for _, who := range []struct {
			c    *Client
			role app.Role
		}{{joao, app.Viewer}, {maria, app.Operator}} {
			if one := strings.HasPrefix(r.Path, inProject); one && who.role.Includes(least) {
				// The same in another project is as if there was none.
				if err := who.c.Do(ctx, r.Method, strings.Replace(path, "/p/", "/other/", 1), struct{}{}, nil); code(err) != "not_found" {
					t.Errorf("%s in another project as %s: %v", r.route(), who.role, err)
				}
				continue
			}
			if err := who.c.Do(ctx, r.Method, path, struct{}{}, nil); code(err) != "forbidden" {
				t.Errorf("%s as %s: %v", r.route(), who.role, err)
			}
		}
		for _, token := range []string{"", "wrong"} {
			if err := as(srv.URL, token).Do(ctx, r.Method, path, struct{}{}, nil); code(err) != "unauthorized" {
				t.Errorf("%s with the token %q: %v", r.route(), token, err)
			}
		}
	}

	// Each one sees their projects, and no more than that.
	for c, want := range map[*Client]string{maria: "p operator", joao: "p viewer", phone: "other admin, p admin", owner: "other admin, p admin"} {
		var all []Project
		if err := c.Do(ctx, http.MethodGet, "/projects", nil, &all); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, p := range all {
			got = append(got, p.Name+" "+string(p.Role))
		}
		if strings.Join(got, ", ") != want {
			t.Errorf("%v, not %s", got, want)
		}
	}

	// What an operator tries.
	for name, r := range map[string]app.RunRequest{
		"a command":           {Command: "id", Hosts: []string{"web1"}},
		"another host":        {Task: "hello", Hosts: []string{"db"}, Vars: map[string]string{"who": "x"}},
		"one of the two":      {Task: "hello", Hosts: []string{"web1", "db"}, Vars: map[string]string{"who": "x"}},
		"all":                 {Task: "hello", Hosts: []string{"all"}, Vars: map[string]string{"who": "x"}},
		"the hosts of a task": {Task: "everywhere"},
		"a fixed variable":    {Task: "hello", Vars: map[string]string{"who": "x", "greeting": "y"}},
		"an unknown variable": {Task: "hello", Vars: map[string]string{"who": "x", "other": "y"}},
		"a reference":         {Task: "hello", Vars: map[string]string{"who": "${{ vault.x }}"}},
		"root":                {Task: "hello", Vars: map[string]string{"who": "x"}, Sudo: true},
		"root by password":    {Task: "hello", Vars: map[string]string{"who": "x"}, SudoPassword: "x"},
		"another ssh_config":  {Task: "hello", Vars: map[string]string{"who": "x"}, SSHConfig: "/tmp/x"},
	} {
		for _, path := range []string{"/projects/p/runs", "/projects/p/plan"} {
			if err := maria.Do(ctx, http.MethodPost, path, r, nil); code(err) != "forbidden" {
				t.Errorf("%s in %s: %v", name, path, err)
			}
		}
	}
	if err := maria.Do(ctx, http.MethodPost, "/projects/p/plan", app.RunRequest{Task: "root"}, nil); err != nil {
		t.Errorf("a task that is of root: %v", err)
	}

	// A file of this computer, like a private key, does not go out by a value.
	if err := os.WriteFile(filepath.Join(dir, "ok"), []byte("ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA x"), 0o644); err != nil {
		t.Fatal(err)
	}
	private := filepath.Join(filepath.Dir(mark), "id")
	if err := os.WriteFile(private, []byte("ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, v := range []map[string]string{{"file": private, "key": "ok"}, {"file": "ok", "key": private}, {"file": ".capiops/project.db", "key": "ok"}} {
		r := app.RunRequest{Task: "send", Vars: v}
		if err := maria.Do(ctx, http.MethodPost, "/projects/p/plan", r, nil); err == nil || !strings.Contains(err.Error(), "only an admin takes a file") {
			t.Errorf("%v: %v", v, err)
		}
		if err := owner.Do(ctx, http.MethodPost, "/projects/p/plan", r, nil); err != nil {
			t.Errorf("%v, by the owner: %v", v, err)
		}
	}
	if err := maria.Do(ctx, http.MethodPost, "/projects/p/plan", app.RunRequest{Task: "send", Vars: map[string]string{"file": "ok", "key": "ok"}}, nil); err != nil {
		t.Error(err)
	}

	// What they can, with a value that tries to be a command, and a name that
	// tries to be of somebody else.
	res, err := (&http.Client{Transport: bearer(tokenOf(maria))}).Post(srv.URL+"/api/v1/projects/p/runs", "application/json",
		strings.NewReader(`{"task":"hello","hosts":["web1"],"vars":{"who":"$(touch `+mark+`); touch `+mark+`"}}`))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("%s", body)
	}
	run, events := watch(t, maria.In("p"), "1")
	if run.By != "maria" || run.Summary.Failed() != 0 || !strings.Contains(events[0].Result.Output, "$(touch") {
		t.Errorf("%+v %+v", run, events)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("a variable became a command")
	}
	if err := maria.Do(ctx, http.MethodPost, "/projects/p/runs", map[string]any{"task": "nowhere", "hosts": []string{"web1"}, "By": map[string]string{"role": "admin"}}, nil); err == nil {
		t.Error("the request says who asks")
	}

	// Repeating where it failed does not go around their hosts.
	p, err := h.Project("p")
	if err != nil {
		t.Fatal(err)
	}
	id, err := p.Store.StartRun(ctx, store.Run{Task: "everywhere", Hosts: []string{"web1", "db"}}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Store.EndRun(ctx, id, &core.Summary{Hosts: []core.HostSummary{{Host: "web1"}, {Host: "db", Failed: true}}}); err != nil {
		t.Fatal(err)
	}
	for c, want := range map[*Client]string{maria: "forbidden", joao: "forbidden", phone: ""} {
		var out Planned
		if err := c.Do(ctx, http.MethodPost, "/projects/p/plan", app.RunRequest{Task: "everywhere", Failed: true}, &out); code(err) != want || want == "" && !slices.Equal(out.Hosts, []string{"db"}) {
			t.Errorf("%v %v", out, err)
		}
	}

	// Stopping: theirs, and not the ones of others.
	var one, other Started
	if err := phone.Do(ctx, http.MethodPost, "/projects/p/runs", app.RunRequest{Task: "slow"}, &one); err != nil {
		t.Fatal(err)
	}
	if err := maria.Do(ctx, http.MethodPost, "/projects/p/runs", app.RunRequest{Task: "slow"}, &other); err != nil {
		t.Fatal(err)
	}
	stop := func(c *Client, id int64) error {
		return c.Do(ctx, http.MethodPost, "/projects/p/runs/"+strconv.FormatInt(id, 10)+"/cancel", nil, nil)
	}
	if err := stop(maria, one.ID); code(err) != "forbidden" {
		t.Errorf("stops what is of another: %v", err)
	}
	if err := stop(maria, other.ID); err != nil {
		t.Error(err)
	}
	if err := stop(phone, one.ID); err != nil {
		t.Error(err)
	}

	// A change is worth at once.
	if err := owner.Do(ctx, http.MethodPut, "/users/maria", User{Access: can(app.Operator, []string{"db"}...)}, nil); err != nil {
		t.Fatal(err)
	}
	if err := maria.Do(ctx, http.MethodPost, "/projects/p/plan", app.RunRequest{Task: "slow"}, nil); code(err) != "forbidden" {
		t.Errorf("after losing the host: %v", err)
	}
	var me app.Who
	if err := maria.Do(ctx, http.MethodGet, "/auth/me", nil, &me); err != nil || me.Name != "maria" || me.In("p").On[0] != "db" || me.In("other").Role != "" {
		t.Errorf("%+v %v", me, err)
	}
	var again Code
	if err := owner.Do(ctx, http.MethodPost, "/users/maria/invitation", nil, &again); err != nil {
		t.Fatal(err)
	}
	if err := maria.Do(ctx, http.MethodGet, "/auth/me", nil, nil); code(err) != "unauthorized" {
		t.Errorf("the key before: %v", err)
	}
	if token, err := h.AddKey(ctx, app.Who{Name: "maria"}, "again", false); err != nil {
		t.Fatal(err)
	} else if maria = as(srv.URL, token); maria.Do(ctx, http.MethodGet, "/auth/me", nil, nil) != nil {
		t.Error("another key of maria is not good")
	}
	if err := owner.Do(ctx, http.MethodDelete, "/users/maria", nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := maria.Do(ctx, http.MethodGet, "/auth/me", nil, nil); code(err) != "unauthorized" {
		t.Errorf("after deleted: %v", err)
	}
	var left []store.User
	if err := owner.Do(ctx, http.MethodGet, "/users", nil, &left); err != nil || len(left) != 2 || left[0].Used == nil {
		t.Errorf("%+v %v", left, err)
	}

	// No key or code is in the database.
	for _, f := range []string{"home.db", "home.db-wal"} {
		b, _ := os.ReadFile(filepath.Join(h.Dir, ".capiops", f))
		if strings.Contains(string(b), again.Code) || strings.Contains(string(b), tokenOf(phone)) {
			t.Errorf("%s has a key or a code", f)
		}
	}
}

func tokenOf(c *Client) string { return string(c.HTTP.Transport.(bearer)) }
