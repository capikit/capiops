package api

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/backup"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/store"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
)

// guarded is a server with two protected hosts, and a third that is not.
type guarded struct {
	t     *testing.T
	h     *app.Home
	a     *app.App
	v     visitor
	dir   string // where the tasks leave what they did
	owner *Client
	maria *Client // both are admins of the project
	joao  *Client
	ana   *Client // an operator
	vera  *Client // a viewer
}

const guardedHosts = `groups:
  production: {vars: {color: green}}
hosts:
  web1: {address: 192.0.2.1, groups: [production]}
  web2: {address: 192.0.2.2, groups: [production]}
  test1: {address: 192.0.2.3}
`

func newGuarded(t *testing.T) *guarded {
	t.Helper()
	fakeSSH(t)
	h, owner, v := agentServer(t)
	if err := h.Vault.Serve(t.Context()); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("p")
	if err != nil {
		t.Fatal(err)
	}
	g := &guarded{t: t, h: h, a: a, v: v, dir: t.TempDir(), owner: owner}
	g.maria, g.joao, g.ana, g.vera = person(t, owner, "maria", app.Admin), person(t, owner, "joao", app.Admin), person(t, owner, "ana", app.Viewer), person(t, owner, "vera", app.Viewer)
	g.write("hosts.yaml", guardedHosts)
	g.write("files/page.html", "one")
	g.write("tasks/site.yaml", "- name: site\n  hosts: production\n  steps:\n    - {name: do, run: 'echo x >> "+g.dir+"/site'}\n"+
		"    - {name: page, copy: {from: files/page.html, to: "+g.dir+"/page}}\n"+
		"- {name: all, hosts: all, steps: [{task: site}]}\n"+
		"- {name: say, hosts: web1, vars: {word: }, steps: [{run: 'echo ${{ word }} >> "+g.dir+"/say'}]}\n")
	if err := owner.Do(t.Context(), http.MethodPut, "/users/ana", User{Access: []store.Access{{Project: "p", Role: "operator", On: []string{"all"}, Tasks: []string{"site", "say"}}}}, nil); err != nil {
		t.Fatal(err)
	}
	g.set("production")
	return g
}

func (g *guarded) write(name, text string) {
	g.t.Helper()
	at := filepath.Join(g.a.Dir, name)
	if err := errors.Join(os.MkdirAll(filepath.Dir(at), 0o755), os.WriteFile(at, []byte(text), 0o600)); err != nil {
		g.t.Fatal(err)
	}
}

func (g *guarded) set(value string) {
	g.t.Helper()
	if err := g.do(g.owner, http.MethodPut, "/settings/approval", Value{value}, nil); err != nil {
		g.t.Fatal(err)
	}
}

func (g *guarded) do(who *Client, method, path string, in, out any) error {
	return who.In("p").Do(g.t.Context(), method, path, in, out)
}

// times is how often a file got a line, that is how often something ran.
func (g *guarded) times(name string) int {
	b, _ := os.ReadFile(filepath.Join(g.dir, name))
	return strings.Count(string(b), "\n")
}

// ask runs something that has to wait, and gives the number of the request.
func (g *guarded) ask(who *Client, r app.RunRequest) int64 {
	g.t.Helper()
	err := g.do(who, http.MethodPost, "/runs", r, nil)
	var e *app.Error
	if !errors.As(err, &e) || e.Code != app.CodeWaits || statusOf(e.Code) != http.StatusConflict || e.Approval == 0 {
		g.t.Fatalf("it did not wait: %v", err)
	}
	return e.Approval
}

func (g *guarded) approve(who *Client, id int64) (int64, error) {
	var out Started
	err := g.do(who, http.MethodPost, "/approvals/"+itoa(id)+"/approve", nil, &out)
	return out.ID, err
}

func (g *guarded) approval(id int64) (x store.Approval) {
	g.t.Helper()
	if err := g.do(g.vera, http.MethodGet, "/approvals/"+itoa(id), nil, &x); err != nil {
		g.t.Fatal(err)
	}
	return x
}

func (g *guarded) end(id int64) *store.Run {
	g.t.Helper()
	run, _ := watch(g.t, g.owner.In("p"), itoa(id))
	return run
}

// refused says that an approval ended a request, and that nothing ran.
func (g *guarded) refused(id int64, want string) {
	g.t.Helper()
	before := g.times("site") + g.times("say")
	if _, err := g.approve(g.maria, id); code(err) != "outdated" || !strings.Contains(err.Error(), want) {
		g.t.Errorf("%q was not there: %v", want, err)
	}
	if x := g.approval(id); x.State != store.Outdated || !strings.Contains(x.Note, want) {
		g.t.Errorf("%+v", x)
	}
	if _, err := g.approve(g.maria, id); code(err) != "decided" {
		g.t.Errorf("a second time: %v", err)
	}
	if g.times("site")+g.times("say") != before {
		g.t.Error("it ran")
	}
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }

func TestApproval(t *testing.T) {
	g := newGuarded(t)
	id := g.ask(g.joao, app.RunRequest{Task: "site", Reason: "a new\npage"})
	x := g.approval(id)
	if x.By != "joao" || x.Agent || x.Reason != "a new page" || x.State != store.Waiting || !slices.Equal(x.Hosts, []string{"web1", "web2"}) || !slices.Equal(x.Protected, x.Hosts) || x.Until.Sub(x.Asked) != 24*time.Hour {
		t.Errorf("%+v", x)
	}
	if g.times("site") != 0 {
		t.Fatal("it ran before anybody approved it")
	}
	// One that insists gets the same number, and another person another one.
	if again := g.ask(g.joao, app.RunRequest{Task: "site", Reason: "please"}); again != id {
		t.Errorf("%d, and not %d", again, id)
	}
	if other := g.ask(g.maria, app.RunRequest{Task: "site"}); other == id {
		t.Error("two people with one request")
	}
	var all []app.Project
	if err := g.vera.Do(t.Context(), http.MethodGet, "/projects", nil, &all); err != nil || all[0].Waiting != 2 {
		t.Errorf("%+v %v", all, err)
	}

	// Who asked does not approve it, nor who is not an admin.
	for name, who := range map[string]*Client{"who asked": g.joao, "an operator": g.ana, "a viewer": g.vera} {
		if _, err := g.approve(who, id); code(err) != "forbidden" {
			t.Errorf("%s: %v", name, err)
		}
	}
	// What it would change is there to see, and it still waits.
	var check Started
	if err := g.do(g.maria, http.MethodPost, "/approvals/"+itoa(id)+"/check", nil, &check); err != nil {
		t.Fatal(err)
	}
	if run := g.end(check.ID); !run.Check || run.By != "maria" || run.Approval != 0 || g.times("site") != 0 {
		t.Errorf("%+v", run)
	}

	run, err := g.approve(g.maria, id)
	if err != nil {
		t.Fatal(err)
	}
	if r := g.end(run); r.By != "joao" || r.Approval != id || r.ApprovedBy != "maria" || r.Approver() != "maria" || r.Summary.Failed() != 0 {
		t.Errorf("%+v %+v", r, r.Summary)
	}
	if n := g.times("site"); n != 2 { // one of each host
		t.Errorf("ran %d times", n)
	}
	if x = g.approval(id); x.State != store.Approved || x.DecidedBy != "maria" || x.Run != run {
		t.Errorf("%+v", x)
	}
	if _, err := g.approve(g.owner, id); code(err) != "decided" || !strings.Contains(err.Error(), "approved by maria") {
		t.Error(err)
	}
	if n := g.times("site"); n != 2 {
		t.Errorf("it ran again: %d", n)
	}

	// The owner has the server, and approves their own.
	id = g.ask(g.owner, app.RunRequest{Command: "echo x >> " + g.dir + "/exec", Hosts: []string{"web1"}})
	if run, err = g.approve(g.owner, id); err != nil {
		t.Fatal(err)
	}
	if r := g.end(run); r.Approver() != "the owner" || g.times("exec") != 1 {
		t.Errorf("%+v", r)
	}
}

// What does not reach a protected host, or only looks, does not wait.
func TestApprovalNotNeeded(t *testing.T) {
	g := newGuarded(t)
	for name, r := range map[string]app.RunRequest{
		"another host": {Task: "say", Hosts: []string{"test1"}, Vars: map[string]string{"word": "a"}},
		"check":        {Task: "site", Check: true},
	} {
		var out Started
		if err := g.do(g.ana, http.MethodPost, "/runs", r, &out); err != nil {
			t.Fatal(name, err)
		}
		g.end(out.ID)
	}
	if g.times("say") != 1 || g.times("site") != 0 {
		t.Error("say", g.times("say"), "site", g.times("site"))
	}
	// A viewer runs nothing, and does not ask for it either.
	if err := g.do(g.vera, http.MethodPost, "/runs", app.RunRequest{Task: "site"}, nil); code(err) != "forbidden" {
		t.Error(err)
	}
	// Nor an operator what they cannot run.
	if err := g.do(g.ana, http.MethodPost, "/runs", app.RunRequest{Command: "id", Hosts: []string{"web1"}}, nil); code(err) != "forbidden" {
		t.Error(err)
	}
	// Without the setting, all is as before.
	g.set("")
	var out Started
	if err := g.do(g.joao, http.MethodPost, "/runs", app.RunRequest{Task: "site"}, &out); err != nil {
		t.Fatal(err)
	}
	if r := g.end(out.ID); r.Approval != 0 || r.Approver() != "" {
		t.Errorf("%+v", r)
	}
}

// Every way to reach a protected host waits, whoever asks.
func TestApprovalEveryWay(t *testing.T) {
	g := newGuarded(t)
	for name, x := range map[string]struct {
		who *Client
		r   app.RunRequest
	}{
		"an operator":         {g.ana, app.RunRequest{Task: "site"}},
		"the owner":           {g.owner, app.RunRequest{Task: "site"}},
		"a command":           {g.maria, app.RunRequest{Command: "id", Hosts: []string{"web2"}}},
		"with other hosts":    {g.maria, app.RunRequest{Command: "id", Hosts: []string{"test1", "web1"}}},
		"all":                 {g.maria, app.RunRequest{Command: "id", Hosts: []string{"all"}}},
		"a task that calls":   {g.maria, app.RunRequest{Task: "all"}},
		"what the task says":  {g.maria, app.RunRequest{Task: "say", Vars: map[string]string{"word": "a"}}},
		"another combination": {g.maria, app.RunRequest{Command: "id", Hosts: []string{"production+all"}}},
	} {
		if len(g.approval(g.ask(x.who, x.r)).Protected) == 0 {
			t.Error(name)
		}
	}
	// --failed: the last time, it failed there.
	run, err := g.a.Store.StartRun(t.Context(), store.Run{Task: "site", Hosts: []string{"web2"}}, 100)
	if err := errors.Join(err, g.a.Store.EndRun(t.Context(), run, &core.Summary{Hosts: []core.HostSummary{{Host: "web2", Failed: true}}})); err != nil {
		t.Fatal(err)
	}
	if x := g.approval(g.ask(g.maria, app.RunRequest{Task: "site", Failed: true})); !slices.Equal(x.Hosts, []string{"web2"}) {
		t.Errorf("%+v", x)
	}
	// The same machine with another name.
	g.write("hosts.yaml", guardedHosts+"  alias: {address: 192.0.2.1, port: 22}\n")
	g.ask(g.maria, app.RunRequest{Command: "id", Hosts: []string{"alias"}})
	var hosts []app.Host
	if err := g.do(g.vera, http.MethodGet, "/hosts", nil, &hosts); err != nil {
		t.Fatal(err)
	}
	for _, h := range hosts {
		if h.Protected != (h.Name != "test1") {
			t.Errorf("%s: %v", h.Name, h.Protected)
		}
	}
	// The group is gone from hosts.yaml, so nobody knows which ones they are.
	g.write("hosts.yaml", "hosts: {web1: {address: 192.0.2.1}, test1: {address: 192.0.2.3}}")
	g.ask(g.maria, app.RunRequest{Command: "id", Hosts: []string{"test1"}})
	if g.times("site")+g.times("say") != 0 {
		t.Error("something ran")
	}
}

// What was approved is what runs: with any change, it is asked again.
func TestApprovalOfWhatWasAsked(t *testing.T) {
	g := newGuarded(t)
	at := filepath.Join(g.a.Dir, "tasks/site.yaml")
	b, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	site := app.RunRequest{Task: "site"}

	id := g.ask(g.joao, site)
	g.write("tasks/site.yaml", string(b)+"# changed\n")
	g.refused(id, "tasks/site.yaml")

	id = g.ask(g.joao, site)
	g.write("files/page.html", "two")
	g.refused(id, "files/page.html")

	id = g.ask(g.joao, site)
	g.write("hosts.yaml", strings.Replace(guardedHosts, "192.0.2.1", "192.0.2.9", 1))
	g.refused(id, "hosts.yaml (web1)")

	id = g.ask(g.joao, site)
	g.write("hosts.yaml", strings.Replace(guardedHosts, "green", "blue", 1))
	g.refused(id, "hosts.yaml")

	// The host is not protected anymore: the request is still the same one.
	g.write("hosts.yaml", guardedHosts)
	id = g.ask(g.joao, site)
	g.set("")
	if run, err := g.approve(g.maria, id); err != nil {
		t.Error(err)
	} else {
		g.end(run)
	}
	g.set("production")

	// A mistake in a file is not the end of the request: it can be put right.
	id = g.ask(g.joao, site)
	g.write("tasks/other.yaml", "- {name: other, steps: [{nope: x}]}\n- [")
	if _, err := g.approve(g.maria, id); err == nil {
		t.Log("a mistake in another file does not matter")
	} else if g.approval(id).State != store.Waiting {
		t.Error(err)
	}
}

// Who asked is looked at again when somebody approves.
func TestApprovalOfWhoAsked(t *testing.T) {
	g := newGuarded(t)
	ctx := t.Context()
	say := func(word string) app.RunRequest {
		return app.RunRequest{Task: "say", Vars: map[string]string{"word": word}}
	}
	a, b := g.ask(g.ana, say("one")), g.ask(g.ana, app.RunRequest{Task: "site"})
	some := []store.Access{{Project: "p", Role: "operator", On: []string{"all"}, Tasks: []string{"say"}}}
	if err := g.owner.Do(ctx, http.MethodPut, "/users/ana", User{Access: some}, nil); err != nil {
		t.Fatal(err)
	}
	g.refused(b, "cannot run it anymore")
	// Another person with the name of one that left.
	if err := g.owner.Do(ctx, http.MethodDelete, "/users/ana", nil, nil); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	person(t, g.owner, "ana", app.Admin)
	g.refused(a, "not a user anymore")

	id := g.ask(g.joao, say("two"))
	if err := g.owner.Do(ctx, http.MethodDelete, "/users/joao", nil, nil); err != nil {
		t.Fatal(err)
	}
	g.refused(id, "not a user anymore")
	// Who approves needs the role at that moment too.
	id = g.ask(g.owner, say("three"))
	if err := g.owner.Do(ctx, http.MethodPut, "/users/maria", User{Access: can(app.Viewer)}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := g.approve(g.maria, id); code(err) != "forbidden" {
		t.Error(err)
	}
	// A key that only reads does not approve or refuse.
	var key Token
	if err := g.owner.Do(ctx, http.MethodPost, "/api-keys", NewKey{Name: "looks", ReadOnly: true}, &key); err != nil {
		t.Fatal(err)
	}
	for _, what := range []string{"approve", "refuse", "check"} {
		if err := g.do(as(g.v.base, key.Token), http.MethodPost, "/approvals/"+itoa(id)+"/"+what, Reason{}, nil); code(err) != "read_only" {
			t.Error(what, err)
		}
	}
	if g.times("say") != 0 {
		t.Error("it ran")
	}
}

func TestRefuseApproval(t *testing.T) {
	g := newGuarded(t)
	refuse := func(who *Client, id int64, why string) error {
		return g.do(who, http.MethodPost, "/approvals/"+itoa(id)+"/refuse", Reason{why}, nil)
	}
	id := g.ask(g.joao, app.RunRequest{Task: "site"})
	if err := refuse(g.ana, id, ""); code(err) != "forbidden" {
		t.Error("an operator refused what is not theirs:", err)
	}
	if err := refuse(g.maria, id, "not on a\nFriday"); err != nil {
		t.Fatal(err)
	}
	if x := g.approval(id); x.State != store.Refused || x.Note != "not on a Friday" || x.DecidedBy != "maria" {
		t.Errorf("%+v", x)
	}
	if _, err := g.approve(g.owner, id); code(err) != "decided" {
		t.Error(err)
	}
	if again := g.ask(g.joao, app.RunRequest{Task: "site"}); again == id {
		t.Error("the one that was refused came back")
	}
	id = g.ask(g.ana, app.RunRequest{Task: "site"})
	if err := refuse(g.ana, id, ""); err != nil {
		t.Fatal(err)
	}
	if x := g.approval(id); x.State != store.Withdrawn {
		t.Errorf("%+v", x)
	}
	if _, err := g.approve(g.maria, id); code(err) != "decided" || !strings.Contains(err.Error(), "withdrawn") {
		t.Error(err)
	}
	if err := g.do(g.vera, http.MethodGet, "/approvals?state=nope", nil, nil); code(err) != "invalid" {
		t.Error(err)
	}
	var all []store.Approval
	if err := g.do(g.vera, http.MethodGet, "/approvals?state=refused", nil, &all); err != nil || len(all) != 1 || all[0].State != store.Refused {
		t.Errorf("%+v %v", all, err)
	}
}

// Nobody finds in the database, in the log or in an answer what was given.
func TestSecretsOfApproval(t *testing.T) {
	g := newGuarded(t)
	const hidden = "word-that-nobody-sees"
	id := g.ask(g.joao, app.RunRequest{Task: "say", Vars: map[string]string{"word": hidden}})
	if x := g.approval(id); !slices.Equal(x.Vars, []string{"word"}) {
		t.Errorf("%+v", x)
	}
	inside := func() bool {
		found := false
		for _, end := range []string{"", "-wal"} {
			b, _ := os.ReadFile(filepath.Join(g.a.Dir, files.Private, files.Database) + end)
			found = found || bytes.Contains(b, []byte(hidden))
		}
		return found
	}
	if inside() {
		t.Error("the value is in the database")
	}
	var changes []store.Change
	if err := g.owner.Do(t.Context(), http.MethodGet, "/audit", nil, &changes); err != nil || strings.Contains(changes[0].Detail, hidden) || !strings.Contains(changes[0].Detail, "word") {
		t.Errorf("%+v %v", changes, err)
	}
	// A password is not kept, not even closed.
	err := g.do(g.joao, http.MethodPost, "/runs", app.RunRequest{Task: "site", Sudo: true, SudoPassword: hidden}, nil)
	if code(err) != "invalid" || !strings.Contains(err.Error(), "sudo_password: ${{ vault.NAME }}") {
		t.Error(err)
	}
	run, err := g.approve(g.maria, id)
	if err != nil {
		t.Fatal(err)
	}
	if g.end(run); g.times("say") != 1 {
		t.Error("it did not run with its variable")
	}
	if x, err := g.a.Store.Approval(t.Context(), id); err != nil || x.Box != nil {
		t.Error("the values stayed", err)
	}
}

// Two people at once, and it runs once.
func TestApproveTogether(t *testing.T) {
	g := newGuarded(t)
	id := g.ask(g.joao, app.RunRequest{Command: "echo x >> " + g.dir + "/once", Hosts: []string{"web1"}})
	var wg sync.WaitGroup
	var mu sync.Mutex
	var ran []int64
	for i := range 6 {
		wg.Go(func() {
			run, err := g.approve([]*Client{g.maria, g.owner}[i%2], id)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				ran = append(ran, run)
			} else if code(err) != "decided" {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if len(ran) != 1 {
		t.Fatalf("it was approved %d times", len(ran))
	}
	if g.end(ran[0]); g.times("once") != 1 {
		t.Errorf("it ran %d times", g.times("once"))
	}
}

// change writes in the database what only time does.
func (g *guarded) change(query string, args ...any) {
	g.t.Helper()
	db, err := sql.Open(sqliteshim.ShimName, "file:"+filepath.Join(g.a.Dir, files.Private, files.Database)+"?_pragma=busy_timeout(5000)")
	if err != nil {
		g.t.Fatal(err)
	}
	defer db.Close()
	if _, err := bun.NewDB(db, sqlitedialect.New()).ExecContext(g.t.Context(), query, args...); err != nil {
		g.t.Fatal(err)
	}
}

func TestApprovalExpires(t *testing.T) {
	g := newGuarded(t)
	id := g.ask(g.joao, app.RunRequest{Task: "say", Vars: map[string]string{"word": "a"}})
	g.change("UPDATE approvals SET asked = asked - ? WHERE id = ?", (24 * time.Hour).Milliseconds(), id)
	if _, err := g.approve(g.maria, id); code(err) != "decided" || !strings.Contains(err.Error(), "asked again") {
		t.Error(err)
	}
	if x, err := g.a.Store.Approval(t.Context(), id); err != nil || x.State != store.Expired || x.Box != nil {
		t.Errorf("%+v %v", x, err)
	}
	if g.times("say") != 0 {
		t.Error("it ran")
	}
}

// An agent asks and never answers, whoever it works for. The person that it
// works for can, because a person looked.
func TestAgentNeverApproves(t *testing.T) {
	g := newGuarded(t)
	key, _ := g.v.enter(g.joao, AgentAnswer{Approve: true})
	s, err := g.v.use(key)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, tool := range names(t, s) {
		if strings.Contains(tool, "approve") || strings.Contains(tool, "refuse") {
			t.Errorf("there is a tool %s", tool)
		}
	}
	out, ok := call(t, s, "run_task", map[string]any{"task": "site", "reason": "asked by joao"})
	if !ok || !strings.Contains(out, "Do not ask again") || !strings.Contains(out, "cops approval show 1") {
		t.Errorf("%v %s", ok, out)
	}
	if out, ok := call(t, s, "run_command", map[string]any{"command": "id", "hosts": []string{"web1"}}); !ok || !strings.Contains(out, "Nothing ran yet") {
		t.Errorf("%v %s", ok, out)
	}
	if out, ok := call(t, s, "save_schedule", map[string]any{"name": "x", "task": "site", "when": "every 1 minutes"}); !ok || !strings.Contains(out, "does not run before") {
		t.Errorf("%v %s", ok, out)
	}
	if out, ok := call(t, s, "get_approval", map[string]any{"id": 1}); !ok || !strings.Contains(out, `"state":"waiting"`) || !strings.Contains(out, `"agent":true`) {
		t.Errorf("%v %s", ok, out)
	}
	// Not with the key of the person either, when it says that it is an agent.
	for _, who := range []*Client{g.joao, g.maria, g.owner} {
		if _, err := g.approve(who.byAgent(), 1); code(err) != "forbidden" {
			t.Error(err)
		}
		if err := g.do(who.byAgent(), http.MethodPost, "/approvals/1/refuse", Reason{}, nil); code(err) != "forbidden" {
			t.Error(err)
		}
	}
	// And it does not change what makes it wait.
	hosts, config := map[string]any{"name": "approval", "value": ""}, "approval: []\n"
	if out, ok := call(t, s, "change_setting", hosts); ok || !strings.Contains(out, "does not change which hosts are protected") {
		t.Errorf("%v %s", ok, out)
	}
	for name, text := range map[string]string{
		"config.yaml": config,
		"hosts.yaml":  strings.Replace(guardedHosts, "{address: 192.0.2.2, groups: [production]}", "{address: 192.0.2.2}", 1),
	} {
		var f app.File
		if err := g.do(g.joao, http.MethodGet, "/files/"+name, nil, &f); err != nil {
			t.Fatal(err)
		}
		if out, ok := call(t, s, "save_file", map[string]any{"file": name, "text": text, "mark": f.Mark}); ok || !strings.Contains(out, "does not change which hosts are protected") {
			t.Errorf("%s: %v %s", name, ok, out)
		}
	}
	run, err := g.approve(g.joao, 1)
	if err != nil {
		t.Fatal("the person that it works for:", err)
	}
	if r := g.end(run); !r.Agent || r.By != "joao" || r.ApprovedBy != "joao" {
		t.Errorf("%+v", r)
	}
}

// In a --check, some things really run. On a protected host, not what an agent
// could have written.
func TestAgentCheckRunsNothing(t *testing.T) {
	g := newGuarded(t)
	g.write("tasks/look.yaml", "- name: look\n  hosts: web1\n  steps:\n    - {name: a, run: {script: 'echo x >> "+g.dir+"/look', read_only: true}}\n    - {name: b, run: id, if: 'echo x >> "+g.dir+"/look'}\n")
	check := func(who *Client) {
		t.Helper()
		var out Started
		if err := g.do(who, http.MethodPost, "/runs", app.RunRequest{Task: "look", Check: true}, &out); err != nil {
			t.Fatal(err)
		}
		g.end(out.ID)
	}
	if check(g.joao.byAgent()); g.times("look") != 0 {
		t.Error("an agent ran something with a --check")
	}
	// Nor when a person looks at what it asked for.
	id := g.ask(g.joao.byAgent(), app.RunRequest{Task: "look"})
	var out Started
	if err := g.do(g.maria, http.MethodPost, "/approvals/"+itoa(id)+"/check", nil, &out); err != nil {
		t.Fatal(err)
	}
	if g.end(out.ID); g.times("look") != 0 {
		t.Error("the --check of its request ran something")
	}
	if check(g.joao); g.times("look") != 2 {
		t.Error("a person sees less than before:", g.times("look"))
	}
}

// What an admin does to let themselves through is in the audit.
func TestAuditOfApproval(t *testing.T) {
	g := newGuarded(t)
	last := func() (out []string) {
		t.Helper()
		var all []store.Change
		if err := g.owner.Do(t.Context(), http.MethodGet, "/audit?limit=100", nil, &all); err != nil {
			t.Fatal(err)
		}
		for _, c := range all {
			out = append(out, c.Action+" | "+c.Before+" | "+c.After)
		}
		return out
	}
	has := func(want string) {
		t.Helper()
		if all := last(); !slices.Contains(all[:2], want) {
			t.Errorf("%q is not in %q", want, all[:2])
		}
	}
	has("approval hosts |  | web1, web2")
	var f app.File
	if err := g.do(g.joao, http.MethodGet, "/files/hosts.yaml", nil, &f); err != nil {
		t.Fatal(err)
	}
	f.Text = strings.Replace(guardedHosts, "{address: 192.0.2.2, groups: [production]}", "{address: 192.0.2.2}", 1)
	if err := g.do(g.joao, http.MethodPut, "/files/hosts.yaml", f, nil); err != nil {
		t.Fatal(err)
	}
	has("approval hosts | web1, web2 | web1")
	if err := g.do(g.joao, http.MethodPut, "/settings/approval", Value{""}, nil); err != nil {
		t.Fatal(err)
	}
	has("approval hosts | web1 | ")
	if err := g.do(g.joao, http.MethodPut, "/settings/approval", Value{"nothing-like-this"}, nil); code(err) != "invalid" {
		t.Error(err)
	}
}

// On the computer of one person there is nobody to ask, and nothing waits.
func TestApprovalOnlyInServer(t *testing.T) {
	fakeSSH(t)
	dir := newProject(t)
	c := client(t, dir, "")
	if err := c.Do(t.Context(), http.MethodPut, "/settings/approval", Value{"a"}, nil); code(err) != "invalid" || !strings.Contains(err.Error(), "On your computer there is only you") {
		t.Error(err)
	}
	if err := c.Do(t.Context(), http.MethodGet, "/approvals", nil, nil); code(err) != "not_central" {
		t.Error(err)
	}
	if err := os.WriteFile(filepath.Join(dir, config.File), []byte("approval: [a]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out Started
	if err := c.Do(t.Context(), http.MethodPost, "/runs", app.RunRequest{Command: "true", Hosts: []string{"a"}}, &out); err != nil {
		t.Error(err)
	}
	watch(t, c, itoa(out.ID))
}

// The files of a server are not a way around it.
func TestApprovalBesideServer(t *testing.T) {
	g := newGuarded(t)
	h, err := app.OpenHome(g.h.Dir, "")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	c := Local(New(h)).In("p")
	if err := c.Do(t.Context(), http.MethodPost, "/runs", app.RunRequest{Task: "site"}, nil); code(err) != "forbidden" || !strings.Contains(err.Error(), "cops login") {
		t.Error(err)
	}
}

// What waited when a backup was made does not wait where it is restored.
func TestApprovalInBackup(t *testing.T) {
	const password = "a long password"
	backup.Cost = 10
	g := newGuarded(t)
	id := g.ask(g.joao, app.RunRequest{Task: "say", Vars: map[string]string{"word": "a"}})
	done := g.ask(g.joao, app.RunRequest{Command: "true", Hosts: []string{"web1"}})
	run, err := g.approve(g.maria, done)
	if err != nil {
		t.Fatal(err)
	}
	g.end(run)
	var b bytes.Buffer
	if err := g.owner.save(t.Context(), NewBackup{Password: password}, &b); err != nil {
		t.Fatal(err)
	}
	h, err := app.OpenHome(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if _, err := bring(t, h, b.Bytes(), password, ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("p")
	if err != nil {
		t.Fatal(err)
	}
	x, err := a.Store.Approval(t.Context(), id)
	if err != nil || x.State != store.Outdated || x.Box != nil || !strings.Contains(x.Note, "backup") {
		t.Errorf("%+v %v", x, err)
	}
	if x, err := a.Store.Approval(t.Context(), done); err != nil || x.State != store.Approved {
		t.Errorf("%+v %v", x, err)
	}
	if g.approval(id).State != store.Waiting {
		t.Error("the backup ended it where it was made")
	}
}

// A schedule is a way to run something without anybody there, so it waits too.
func TestApprovalOfSchedule(t *testing.T) {
	g := newGuarded(t)
	in := Schedule{Name: "x", Task: "site", When: "every day at 03:00", Reason: "each night"}
	save := func(who *Client, in Schedule) int64 {
		t.Helper()
		var out Asked
		if err := g.do(who, http.MethodPut, "/schedules/x", in, &out); err != nil {
			t.Fatal(err)
		}
		return out.Approval
	}
	var out Asked
	if err := g.do(g.joao, http.MethodPost, "/schedules", in, &out); err != nil || out.Approval == 0 {
		t.Fatal(out, err)
	}
	if x := g.approval(out.Approval); x.Schedule != "x" || x.By != "joao" || x.Reason != "each night" {
		t.Errorf("%+v", x)
	}
	if again := save(g.joao, in); again != out.Approval {
		t.Error("the same one was asked twice")
	}
	if _, err := g.approve(g.joao, out.Approval); code(err) != "forbidden" {
		t.Error(err)
	}
	// Another time is another request, and the one before ends.
	in.When = "every day at 04:00"
	next := save(g.joao, in)
	if next == 0 || next == out.Approval || g.approval(out.Approval).State != store.Outdated {
		t.Error(next, g.approval(out.Approval))
	}
	if run, err := g.approve(g.maria, next); err != nil || run != 0 {
		t.Error(run, err)
	}
	// It stays approved when it is paused and runs again, and not when it changes.
	in.Paused = true
	if id := save(g.joao, in); id != 0 {
		t.Error("to pause it waits:", id)
	}
	in.Paused = false
	if id := save(g.joao, in); id != 0 {
		t.Error("it was approved already:", id)
	}
	in.Hosts = []string{"web1"}
	last := save(g.joao, in)
	if last == 0 {
		t.Error("it changed, and does not wait")
	}
	if err := g.do(g.joao, http.MethodDelete, "/schedules/x", nil, nil); err != nil {
		t.Fatal(err)
	}
	if x := g.approval(last); x.State != store.Outdated {
		t.Errorf("%+v", x)
	}
}
