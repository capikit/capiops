package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
)

// raw is a request whose answer is read as it came.
func raw(t *testing.T, c *Client, method, path string, in any) (int, string) {
	t.Helper()
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		body = strings.NewReader(string(b))
	}
	res, err := c.send(t.Context(), method, path, body)
	var refused *Error
	if errors.As(err, &refused) {
		return refused.Status, fmt.Sprintf("%s: %s", refused.Code, refused.Message)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(b)
}

func aKey(t *testing.T) string {
	t.Helper()
	key, err := secret.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// Who looks after the vault does all with the secrets, except seeing one, and
// nothing else of an admin. The others get nothing new.
func TestWhoLooksAfterTheVault(t *testing.T) {
	ctx := t.Context()
	h, owner, v := agentServer(t)
	if err := h.Vault.Create(ctx, "a long password"); err != nil && code(err) != "" {
		t.Log(err) // the one of a server is there already
	}
	enter := func(name string, role app.Role, vault *bool, on ...string) *Client {
		t.Helper()
		access := can(role, on...)
		access[0].Vault = vault
		return as(owner.Base, newUser(t, owner, User{Name: name, Access: access})).In("p")
	}
	yes := new(true)
	keepers := map[string]*Client{"rita": enter("rita", app.Viewer, yes), "ines": enter("ines", app.Operator, yes, "a")}
	others := map[string]*Client{"joao": enter("joao", app.Viewer, nil), "maria": enter("maria", app.Operator, nil, "a")}
	put := func(c *Client, name string, e app.SecretEdit) error {
		return c.Do(ctx, http.MethodPut, "/secrets/"+name, e, nil)
	}
	admin := owner.In("p")
	if err := errors.Join(put(admin, "x", app.SecretEdit{Value: new("v4lue-of-x")}), put(admin, "closed", app.SecretEdit{Kind: "ssh_key", Generate: true}),
		put(admin, "site", app.SecretEdit{Kind: "login", Fields: map[string]string{"user": "robot", "password": "p4ss-of-site"}})); err != nil {
		t.Fatal(err)
	}

	for name, c := range others {
		for _, route := range []string{"GET /secrets", "GET /secrets/x", "PUT /secrets/x", "DELETE /secrets/x", "POST /hosts/try"} {
			method, path, _ := strings.Cut(route, " ")
			if status, text := raw(t, c, method, path, app.SecretEdit{Value: new("mine")}); status != http.StatusForbidden {
				t.Errorf("%s: %s: %d %s", name, route, status, text)
			}
		}
	}
	for name, c := range keepers {
		var all []app.SecretView
		if err := c.Do(ctx, http.MethodGet, "/secrets", nil, &all); err != nil || len(all) != 3 {
			t.Errorf("%s: %+v %v", name, all, err)
		}
		mine := "of_" + name
		if err := errors.Join(put(c, mine, app.SecretEdit{Kind: "token", Generate: true}), put(c, mine, app.SecretEdit{Description: new("for the shop")}),
			put(c, "site", app.SecretEdit{Fields: map[string]string{"password": "an0ther"}}),
			c.Do(ctx, http.MethodDelete, "/secrets/"+mine, nil, nil)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		// A key that is already there would be printed by a task: they did not see it,
		// and never do. One that they bring, they know.
		for what, e := range map[string]app.SecretEdit{
			"one that is there": {Tasks: yes}, "a new one": {Kind: "ssh_key", Generate: true, Tasks: yes},
		} {
			if err := put(c, "closed", e); code(err) != "forbidden" || strings.Contains(err.Error(), "already in the vault") {
				t.Errorf("%s opened %s to the tasks: %v", name, what, err)
			}
		}
		if err := errors.Join(put(c, "own", app.SecretEdit{Kind: "ssh_key", Tasks: yes, Fields: map[string]string{"private_key": aKey(t)}}), c.Do(ctx, http.MethodDelete, "/secrets/own", nil, nil)); err != nil {
			t.Error(err)
		}
		// What could take a value out, or belongs to an admin. A login that is tried in a
		// server of theirs would give them its password.
		for route, in := range map[string]any{
			"POST /hosts/try": app.Try{Address: "192.0.2.1", Access: "site"}, "POST /hosts": app.NewHost{Name: "b", Address: "192.0.2.1", Access: "site"},
			"PUT /files/hosts.yaml": File{Text: "hosts: {b: {access: site}}"}, "PUT /settings/forks": Value{"3"},
			"POST /runs": app.RunRequest{Command: "echo ${{ vault.x }}", Hosts: []string{"a"}},
		} {
			method, path, _ := strings.Cut(route, " ")
			if status, text := raw(t, c, method, path, in); status != http.StatusForbidden {
				t.Errorf("%s: %s: %d %s", name, route, status, text)
			}
		}
	}
	// Another key in the place of an open one closes it again.
	if err := errors.Join(put(admin, "closed", app.SecretEdit{Tasks: yes}), put(keepers["rita"], "closed", app.SecretEdit{Generate: true})); err != nil {
		t.Fatal(err)
	}
	var one app.SecretView
	if err := admin.Do(ctx, http.MethodGet, "/secrets/closed", nil, &one); err != nil || one.Tasks {
		t.Errorf("%+v %v", one, err)
	}

	// The projects say who looks after it, and an old program that knows nothing of
	// it does not take it away.
	var projects []Project
	if err := home(keepers["rita"]).Do(ctx, http.MethodGet, "/projects", nil, &projects); err != nil {
		t.Log(err)
	}
	keeps := func(name string) bool {
		t.Helper()
		var users []store.User
		if err := owner.Do(ctx, http.MethodGet, "/users", nil, &users); err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(users, func(u store.User) bool { return u.Name == name })
		return users[i].Access[0].KeepsVault()
	}
	edit := func(a store.Access) error {
		return owner.Do(ctx, http.MethodPut, "/users/rita", User{Access: []store.Access{a}}, nil)
	}
	if err := edit(store.Access{Project: "p", Role: "viewer"}); err != nil || !keeps("rita") || keeps("joao") {
		t.Error("it was taken away by who did not say it", err)
	}
	if err := edit(store.Access{Project: "p", Role: "admin", Vault: yes}); code(err) != "invalid" {
		t.Error(err)
	}
	if err := edit(store.Access{Project: "p", Role: "viewer", Vault: new(false)}); err != nil || keeps("rita") {
		t.Error("it was not taken away", err)
	}
	if status, _ := raw(t, keepers["rita"], "GET", "/secrets", nil); status != http.StatusForbidden {
		t.Error("it is still theirs", status)
	}

	// Their agent does the same, or less.
	most := func(a AgentAnswer) func(tool string, in map[string]any) (string, bool) {
		key, _ := v.enter(as(owner.Base, tokenOf(keepers["ines"])), a)
		s, err := v.use(key)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = s.Close() })
		return func(tool string, in map[string]any) (string, bool) {
			in["project"] = "p"
			return call(t, s, tool, in)
		}
	}
	same := most(AgentAnswer{Approve: true})
	if out, ok := same("set_secret", map[string]any{"name": "robot", "generate": true}); !ok {
		t.Error(out)
	}
	if out, ok := same("set_secret", map[string]any{"name": "robot", "value": aKey(t)}); ok {
		t.Error("an agent sent a private key", out)
	}
	if status, _ := raw(t, keepers["ines"], "PUT", "/secrets/x", app.SecretEdit{Tasks: yes}); status == http.StatusOK {
		t.Error("a text was opened")
	}
}

// No answer has what is secret, for anybody, and what is not said stays as it was.
func TestSecretsByKind(t *testing.T) {
	ctx, dir := t.Context(), newProject(t)
	h := openHome(t, dir, "")
	c := Local(New(h)).In("p")
	if err := h.Vault.Create(ctx, "a long password"); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("p")
	if err != nil {
		t.Fatal(err)
	}
	private := aKey(t)
	line := strings.Split(private, "\n")[2]
	hidden := []string{"v4lue", "n3w-value", "p4ss-one", "p4ss-two", "k1-value", "k2-value", line}
	send := func(want int, method, path string, in any) string {
		t.Helper()
		status, text := raw(t, c, method, path, in)
		if status != want {
			t.Errorf("%s %s: %d %s", method, path, status, text)
		}
		for _, s := range hidden {
			if strings.Contains(text, s) {
				t.Errorf("%s %s gave a value: %s", method, path, text)
			}
		}
		return text
	}
	is := func(ref, want string) {
		t.Helper()
		if v, err := a.Vault.Get(ctx, ref); err != nil || v != want {
			t.Errorf("%s: %q %v", ref, v, err)
		}
	}
	field := func(kv ...string) map[string]string {
		out := map[string]string{}
		for i := 0; i < len(kv); i += 2 {
			out[kv[i]] = kv[i+1]
		}
		return out
	}

	// As programs already do, and what is said of it without its value.
	send(200, "PUT", "/secrets/x", Value{"v4lue"})
	send(200, "PUT", "/secrets/x", app.SecretEdit{Description: new("of the database"), Expires: new("2099-01-31")})
	is("x", "v4lue")
	send(200, "PUT", "/secrets/x", app.SecretEdit{Expires: new("")})
	is("x", "v4lue")
	send(200, "PUT", "/secrets/x", Value{"n3w-value"})
	is("x", "n3w-value")
	if text := send(200, "GET", "/secrets/x", nil); !strings.Contains(text, "of the database") || strings.Contains(text, "2099") {
		t.Error(text)
	}

	send(200, "PUT", "/secrets/site", app.SecretEdit{Kind: "login", Fields: field("user", "robot", "password", "p4ss-one")})
	send(200, "PUT", "/secrets/site", app.SecretEdit{Fields: field("password", "p4ss-two")})
	is("site.user", "robot")
	is("site.password", "p4ss-two")
	send(200, "PUT", "/secrets/store", app.SecretEdit{Kind: "fields", Fields: field("one", "k1-value", "two", "k2-value")})
	send(200, "PUT", "/secrets/store", app.SecretEdit{Fields: field("one", "")})
	if _, err := a.Vault.Get(ctx, "store.one"); err == nil {
		t.Error("a field that was taken out is there")
	}
	is("store.two", "k2-value")

	text := send(200, "PUT", "/secrets/key", app.SecretEdit{Kind: "ssh_key", Fields: field("private_key", private, "user", "deploy")})
	if !strings.Contains(text, "ssh-ed25519 ") || !strings.Contains(text, "SHA256:") {
		t.Error(text)
	}
	send(400, "PUT", "/secrets/key", app.SecretEdit{New: true, Generate: true})
	if text := send(200, "PUT", "/secrets/made", app.SecretEdit{Kind: "ssh_key", Generate: true}); strings.Contains(text, "PRIVATE KEY") || !strings.Contains(text, "ssh-ed25519 ") {
		t.Error(text)
	}
	for name, e := range map[string]app.SecretEdit{
		"an unknown kind": {Kind: "nope", Value: new("v4lue")}, "an empty one": {Value: new("")}, "another field": {Kind: "login", Fields: field("user", "a", "password", "p4ss-one", "value", "v4lue")},
		"what is made": {Kind: "ssh_key", Fields: field("private_key", private, "public_key", "ssh-ed25519 AAAA")}, "a damaged key": {Kind: "ssh_key", Fields: field("private_key", strings.Replace(private, line, line[1:], 1))},
		"no day": {Value: new("v4lue"), Expires: new("tomorrow")}, "two lines": {Value: new("v4lue"), Description: new("a\nb")}, "a key in what is seen": {Value: new("v4lue"), Description: new(private)},
		"twice": {Value: new("v4lue"), Fields: field("value", "v4lue")}, "too big": {Value: new(strings.Repeat("v4lue", secret.Most/5+1))}, "tasks of a text": {Value: new("v4lue"), Tasks: new(true)},
	} {
		if text := send(400, "PUT", "/secrets/bad", e); !strings.HasPrefix(text, "invalid: ") {
			t.Errorf("%s: %s", name, text)
		}
	}
	for _, name := range []string{"A", "a.b", "a%2Fb", "%2e%2e", "a%0Ab", "a-b"} {
		if status, text := raw(t, c, "PUT", "/secrets/"+name, Value{"v4lue"}); status < 400 {
			t.Errorf("%s: %s", name, text)
		}
	}

	// Where each one is used, and only on purpose does it go.
	if err := os.WriteFile(filepath.Join(dir, "hosts.yaml"), []byte("defaults:\n  access: key\nhosts:\n  a:\n  b: {access: site}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var gone *Error
	if err := c.Do(ctx, http.MethodDelete, "/secrets/key", nil, nil); !errors.As(err, &gone) || gone.Code != CodeUsed || len(gone.Uses) != 1 || gone.Uses[0].Kind != "defaults" || gone.Uses[0].Line != 2 {
		t.Errorf("%+v", err)
	}
	send(200, "GET", "/secrets/key", nil)
	if err := c.Do(ctx, http.MethodPut, "/secrets/key", app.SecretEdit{Generate: true}, nil); !errors.As(err, &gone) || gone.Status != http.StatusConflict || gone.Code != CodeUsed || len(gone.Uses) != 1 || gone.Uses[0].As != "access" {
		t.Errorf("%+v", err)
	}
	send(200, "PUT", "/secrets/key", app.SecretEdit{Generate: true, Force: true})
	send(200, "DELETE", "/secrets/key?force=true", nil)
	send(404, "GET", "/secrets/key", nil)
	send(404, "DELETE", "/secrets/key", nil)
	send(200, "GET", "/secrets", nil)
	if text := send(200, "GET", "/files/hosts.yaml", nil); !strings.Contains(text, "access: site") {
		t.Error(text)
	}
	var problems []struct{ Message string }
	if err := c.Do(ctx, http.MethodGet, "/lint", nil, &problems); err != nil || !strings.Contains(fmt.Sprint(problems), "cops vault set key --kind ssh_key --generate") {
		t.Errorf("%+v %v", problems, err)
	}

	var kinds []secret.Info
	if err := home(c).Do(ctx, http.MethodGet, "/vault/kinds", nil, &kinds); err != nil || len(kinds) != len(secret.Kinds) {
		t.Errorf("%+v %v", kinds, err)
	}
}

// A task never prints the key that opens the hosts. When an admin lets it, no
// line of it is seen, and the history says which secrets the run used.
func TestTaskAndTheKey(t *testing.T) {
	fakeSSH(t)
	ctx, dir := t.Context(), newProject(t)
	c := client(t, dir, "")
	if err := home(c).Do(ctx, http.MethodPost, "/vault", Password{"a long password"}, nil); err != nil {
		t.Fatal(err)
	}
	private := aKey(t)
	for name, e := range map[string]app.SecretEdit{
		"key":  {Kind: "ssh_key", Fields: map[string]string{"private_key": private, "user": "deploy"}},
		"site": {Kind: "login", Fields: map[string]string{"user": "robot", "password": "p4ss-one"}},
		"open": {Kind: "login", Fields: map[string]string{"user": "ana", "password": "p4ss-two"}},
	} {
		if err := c.Do(ctx, http.MethodPut, "/secrets/"+name, e, nil); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range map[string]string{
		"hosts.yaml":      "hosts: {a: {access: open}}",
		"tasks/show.yaml": "- name: show\n  hosts: a\n  steps:\n    - run: |\n        printf '%s\\n' \"${{ vault.key.private_key }}\"\n        echo \"${{ vault.site.user }} ${{ vault.site.password }} p4ss-two\"\n",
		"tasks/none.yaml": "- name: none\n  hosts: a\n  steps:\n    - run: echo ${{ vault.site }}\n",
		"tasks/bad.yaml":  "- name: bad\n  hosts: a\n  steps:\n    - run: echo ${{ vault.site.token }}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for task, want := range map[string]string{"show": "not for tasks", "none": "${{ vault.site.password }}", "bad": "${{ vault.site.user }}"} {
		if err := c.Do(ctx, http.MethodPost, "/runs", app.RunRequest{Task: task}, nil); code(err) != "invalid" || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", task, err)
		}
	}
	if err := c.Do(ctx, http.MethodPut, "/secrets/key", app.SecretEdit{Tasks: new(true)}, nil); err != nil {
		t.Fatal(err)
	}
	var run Started
	if err := c.Do(ctx, http.MethodPost, "/runs", app.RunRequest{Task: "show"}, &run); err != nil {
		t.Fatal(err)
	}
	done, events := watch(t, c, fmt.Sprint(run.ID))
	if len(events) != 1 || !strings.Contains(events[0].Result.Output, "robot *** ***") {
		t.Fatalf("%+v", events)
	}
	for l := range strings.SplitSeq(private, "\n") {
		if l != "" && strings.Contains(events[0].Result.Output, l) {
			t.Errorf("a line of the key was shown: %s", events[0].Result.Output)
		}
	}
	if done, _ = watch(t, c, fmt.Sprint(run.ID)); !slices.Equal(done.Secrets, []string{"key", "open", "site"}) {
		t.Errorf("%+v", done.Secrets)
	}
}
