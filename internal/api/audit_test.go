package api

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/company"
	"github.com/capikit/capiops/internal/companytest"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/official/officialtest"
	"github.com/capikit/capiops/internal/passkeytest"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/pquerna/otp/totp"
	"github.com/uptrace/bun/driver/sqliteshim"
)

// unaudited are the routes that are not only to read and write nothing in the
// audit, and why. A new route that changes something is not one of them: it goes
// in TestEveryChangeIsAudited.
var unaudited = map[string]string{
	"POST " + inProject + "/runs":                 "the history has it, with who ran it",
	"POST " + inProject + "/plan":                 "only looks",
	"POST " + inProject + "/approvals/{id}/check": "the history has it, with who ran it",
	"POST " + inProject + "/editor/problems":      "only looks",
	"POST " + inProject + "/editor/complete":      "only looks",
	"POST " + inProject + "/editor/help":          "only looks",
	"POST " + inProject + "/hosts/identity":       "only looks",
	"POST /vault/open":                            "only who has the password does it, and nothing else changes",
	"POST /vault/close":                           "nothing is lost: who has the password opens it again",
	"POST /auth/second-step/begin":                "nothing changes until a code comes back",
	"POST /auth/company/begin":                    "only asks: what counts is the answer of the company",
	"POST /auth/company/connect":                  "only asks: what counts is the answer of the company",
	"POST /auth/passkey/begin":                    "only asks: what counts is the answer of the device",
	"POST /auth/passkeys/begin":                   "only asks: what counts is the answer of the device",
	"POST /auth/logout":                           "only ends what was opened",
	"POST /cli-auth":                              "only asks: what counts is the answer of a person",
	"POST /cli-auth/poll":                         "takes what a person already allowed",
	"POST /oauth/register":                        "only asks: what counts is the answer of a person",
	"POST /oauth/token":                           "takes what a person already allowed",
	"POST /mcp":                                   "it calls the other routes",
}

// auditCase is a server whose audit is read after each request.
type auditCase struct {
	t     *testing.T
	h     *app.Home
	owner *Client
	v     visitor
	log   *bytes.Buffer
	known int64
	done  map[string]bool
}

func newAuditCase(t *testing.T) *auditCase {
	t.Helper()
	a := &auditCase{t: t, h: openHome(t, newProject(t), ""), log: &bytes.Buffer{}, done: map[string]bool{}}
	srv := httptest.NewServer(Serve(withOwner(t, a.h), Network{Log: slog.New(slog.NewTextHandler(a.log, &slog.HandlerOptions{Level: slog.LevelError}))}))
	t.Cleanup(srv.Close)
	a.owner, a.v = as(srv.URL, "the-owner"), visitor{t: t, base: srv.URL}
	return a
}

func (a *auditCase) lines() (all []store.Change) {
	a.t.Helper()
	if err := a.owner.Do(a.t.Context(), http.MethodGet, "/audit?limit=500", nil, &all); err != nil {
		a.t.Fatal(err)
	}
	return all
}

// news are the lines since the last time, the oldest first.
func (a *auditCase) news() (out []store.Change) {
	a.t.Helper()
	all := a.lines()
	slices.Reverse(all)
	for _, c := range all {
		if c.ID > a.known {
			out = append(out, c)
			a.known = c.ID
		}
	}
	return out
}

// do calls a route, that has to write exactly these lines.
func (a *auditCase) do(who *Client, route, path string, in, out any, want ...string) []store.Change {
	a.t.Helper()
	method, _, _ := strings.Cut(route, " ")
	if err := who.Do(a.t.Context(), method, path, in, out); err != nil {
		a.t.Fatalf("%s: %v", route, err)
	}
	return a.wrote(route, want...)
}

func (a *auditCase) wrote(route string, want ...string) []store.Change {
	a.t.Helper()
	news := a.news()
	var got []string
	for _, c := range news {
		got = append(got, strings.TrimSpace(c.Action+" "+c.Target))
	}
	if !slices.Equal(got, want) {
		a.t.Fatalf("%s wrote %q, and not %q", route, got, want)
	}
	a.done[route] = a.done[route] || len(want) > 0
	return news
}

// Every route that changes something is here, or says why it is not. And
// nothing that is secret is written anywhere.
func TestEveryChangeIsAudited(t *testing.T) {
	a, ctx := newAuditCase(t), t.Context()
	p := a.owner.In("p")
	const (
		master, second = "correct horse battery one", "correct horse battery two"
		value, ssh     = "value-of-the-secret", "password-of-the-host"
		sudo, text     = "password-of-sudo", "a comment inside of the file"
		inVar          = "written-in-a-variable"
		inCommand      = "written-in-a-command"
	)
	secret := []string{master, second, value, ssh, sudo, text, inVar, inCommand, "the-owner"}

	a.do(a.owner, "POST /vault", "/vault", Password{master}, nil, "vault init")
	a.do(a.owner, "PUT /vault/password", "/vault/password", Password{second}, nil, "vault password")
	a.do(a.owner, "POST /projects", "/projects", NewProject{Name: "other"}, nil, "project create other")
	a.do(a.owner, "POST /projects", "/projects", NewProject{Name: "away", Dir: filepath.Join(t.TempDir(), "away")}, nil, "project create away")
	a.do(a.owner, "DELETE "+inProject, "/projects/away", nil, nil, "project delete away")

	var token app.Invitation
	got := a.do(a.owner, "POST /users", "/users", User{Name: "ana", Access: can(app.Operator, "a")}, &token, "user create ana")
	// The request did not say the tasks, and what was kept is what is written.
	if c := got[0]; c.By != "" || c.Agent || c.Address != "127.0.0.1" || c.After != "p: operator on a, tasks: all" || c.Project != "" || time.Since(c.At) > time.Minute {
		t.Errorf("%+v", c)
	}
	secret = append(secret, token.Code, strings.ReplaceAll(token.Code, "-", ""))
	some := []store.Access{{Project: "p", Role: "operator", On: []string{"a"}, Tasks: []string{"lento", "senha"}}}
	got = a.do(a.owner, "PUT /users/{name}", "/users/ana", UserAccess{Access: some}, nil, "user edit ana")
	if c := got[0]; c.Before != "p: operator on a, tasks: all" || c.After != "p: operator on a, tasks: lento, senha" {
		t.Errorf("%+v", c)
	}
	got = a.do(a.owner, "PUT /users/{name}", "/users/ana", UserAccess{Access: can(app.Operator, "all")}, nil, "user edit ana")
	if c := got[0]; c.After != "p: operator on all, tasks: lento, senha" {
		t.Errorf("%+v", c)
	}
	got = a.do(a.owner, "PUT /users/{name}/profile", "/users/ana/profile", store.Profile{FullName: new("Ana Souza"), Email: new("ana@example.com")}, nil, "user edit ana")
	if c := got[0]; c.After != "Ana Souza <ana@example.com>" {
		t.Errorf("%+v", c)
	}
	a.do(a.owner, "PUT /users/{name}", "/users/ana", UserAccess{Access: can(app.Admin)}, nil, "user edit ana")
	a.do(a.owner, "POST /users/{name}/invitation", "/users/ana/invitation", nil, &token, "user invite ana")
	secret = append(secret, token.Code, strings.ReplaceAll(token.Code, "-", ""))

	owner, setup, err := a.h.OwnerCode(ctx)
	if err != nil || owner != "" {
		t.Fatal(owner, err)
	}
	if c := a.wrote("cops server setup", "server setup")[0]; c.By != "" || c.Detail != "a code to register the administrator" {
		t.Errorf("%+v", c)
	}
	const first, another, wrong = "the first password", "the other password", "not the password"
	secret = append(secret, setup, strings.ReplaceAll(setup, "-", ""), first, another, wrong)
	root, _ := browser(t, a.owner.Base)
	a.do(root, "POST /setup", "/setup", Setup{Code: setup, Name: "root", Password: first}, nil, "owner register root", "sign in")
	a.do(root, "PUT /auth/password", "/auth/password", NewPassword{Current: first, Password: another}, nil, "password change root")
	got = a.do(root, "POST /auth/login", "/auth/login", SignIn{Name: "root", Password: another}, nil, "sign in")
	if c := got[0]; c.By != "root" || c.Address != "127.0.0.1" {
		t.Errorf("%+v", c)
	}
	// Who types the password in the place of the name does not leave it here.
	for name, by := range map[string]string{"root": "root", another: "unknown user"} {
		if err := root.Do(ctx, http.MethodPost, "/auth/login", SignIn{Name: name, Password: wrong}, nil); code(err) != "wrong_sign_in" {
			t.Fatal(err)
		}
		if c := a.wrote("a wrong password", "sign in failed")[0]; c.By != by {
			t.Errorf("%+v", c)
		}
	}
	inName(root)
	device := passkeytest.New(t, namedOrigin, "ops.example.com")
	var options map[string]any
	a.do(root, "POST /auth/passkeys/begin", "/auth/passkeys/begin", Password{another}, &options)
	got = a.do(root, "POST /auth/passkeys", "/auth/passkeys", NewPasskey{Name: "phone", Answer: device.Make(options)}, nil, "passkey add phone")
	if c := got[0]; c.By != "root" || c.Detail != "for ops.example.com" {
		t.Errorf("%+v", c)
	}
	a.do(root, "POST /auth/passkey/begin", "/auth/passkey/begin", nil, &options)
	got = a.do(root, "POST /auth/passkey", "/auth/passkey", PasskeyAnswer{device.Sign(options)}, nil, "sign in")
	if c := got[0]; c.By != "root" || c.Detail != "with the passkey phone" {
		t.Errorf("%+v", c)
	}
	var passkeys []app.Passkey
	if err := root.Do(ctx, http.MethodGet, "/auth/passkeys", nil, &passkeys); err != nil || len(passkeys) != 1 {
		t.Fatal(passkeys, err)
	}
	a.do(root, "DELETE /auth/passkeys/{id}", "/auth/passkeys/"+passkeys[0].ID, nil, nil, "passkey delete phone")
	var step app.NewSecond
	a.do(root, "POST /auth/second-step/begin", "/auth/second-step/begin", Password{another}, &step)
	sixDigits, err := totp.GenerateCode(step.Secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var reserve ReserveCodes
	a.do(root, "POST /auth/second-step", "/auth/second-step", SecondCode{sixDigits}, &reserve, "second step on root")
	secret = append(append(secret, step.Secret), reserve.Codes...)
	got = a.do(root, "POST /auth/login", "/auth/login", SignIn{Name: "root", Password: another, Code: reserve.Codes[0]}, nil, "sign in")
	if c := got[0]; c.Detail != "with a reserve code, 9 left" {
		t.Errorf("%+v", c)
	}
	a.do(root, "POST /auth/second-step/codes", "/auth/second-step/codes", Password{another}, &reserve, "second step codes root")
	secret = append(secret, reserve.Codes...)
	a.do(root, "POST /auth/second-step/off", "/auth/second-step/off", Password{another}, nil, "second step off root")
	provider := companytest.NewProvider(t)
	provider.Who = map[string]any{"sub": "1", "preferred_username": "boss"}
	firm := app.NewCompany{Company: app.Company{OIDC: &company.OIDC{Title: "Acme", Issuer: provider.URL, Client: companytest.Client, CA: provider.CA()}, Groups: []app.CompanyGroup{{Group: "infra", Role: "admin"}}}, OIDCSecret: companytest.Secret}
	secret = append(secret, companytest.Secret)
	got = a.do(a.owner, "PUT /sign-in", "/sign-in", firm, nil, "sign in login set")
	if c := got[0]; c.After != "OpenID Connect, "+provider.URL || !strings.HasPrefix(c.Detail, "infra (all: admin") {
		t.Errorf("%+v", c)
	}
	var away Away
	a.do(root, "POST /auth/company/connect", "/auth/company/connect", Password{another}, &away)
	state, brought, _ := provider.Visit(t, away.URL)
	got = a.do(root, "POST /auth/company", "/auth/company", Back{state, brought}, nil, "company connect root")
	if c := got[0]; c.By != "root" || c.Detail != "boss, with OpenID Connect" {
		t.Errorf("%+v", c)
	}
	a.do(root, "POST /auth/company/begin", "/auth/company/begin", nil, &away)
	state, brought, _ = provider.Visit(t, away.URL)
	got = a.do(root, "POST /auth/company", "/auth/company", Back{state, brought}, nil, "sign in")
	if c := got[0]; c.By != "root" || c.Detail != "with OpenID Connect" {
		t.Errorf("%+v", c)
	}
	a.do(root, "DELETE /auth/company", "/auth/company", nil, nil, "company disconnect root")
	page, _ := browser(t, a.owner.Base)
	a.do(page, "POST /auth/invitation", "/auth/invitation", Accept{Name: "ana", Code: token.Code, Password: first}, nil, "invitation accept ana", "sign in")
	a.do(page, "POST /auth/logout", "/auth/logout", nil, nil)
	laptop, err := a.h.AddKey(ctx, app.Who{Name: "ana"}, "laptop", false)
	if err != nil {
		t.Fatal(err)
	}
	a.wrote("a key", "key create laptop")
	secret = append(secret, laptop)
	ana := as(a.owner.Base, laptop)

	var key Token
	got = a.do(ana, "POST /api-keys", "/api-keys", NewKey{Name: "robot", ReadOnly: true}, &key, "key create robot")
	if c := got[0]; c.By != "ana" || c.Detail != "starts with "+key.Token[:9]+", read-only" {
		t.Errorf("%+v", c)
	}
	secret = append(secret, key.Token)
	var keys []store.Key
	if err := ana.Do(ctx, http.MethodGet, "/api-keys", nil, &keys); err != nil {
		t.Fatal(err)
	}
	robot := keys[slices.IndexFunc(keys, func(k store.Key) bool { return k.Name == "robot" })]
	a.do(ana, "DELETE /api-keys/{id}", fmt.Sprintf("/api-keys/%d", robot.ID), nil, nil, "key delete robot")

	var start TerminalStart
	nobody := &Client{Base: a.owner.Base, HTTP: http.DefaultClient}
	a.do(nobody, "POST /cli-auth", "/cli-auth", TerminalName{Name: "Laptop"}, &start)
	got = a.do(ana, "POST /cli-auth/{code}", "/cli-auth/"+start.Code, TerminalAnswer{Approve: true}, nil, "terminal allow terminal_laptop")
	if c := got[0]; c.By != "ana" || !strings.HasPrefix(c.Detail, `it says that it is "Laptop", at 127.0.0.1, starts with cops_`) {
		t.Errorf("%+v", c)
	}
	var in TerminalState
	a.do(nobody, "POST /cli-auth/poll", "/cli-auth/poll", TerminalPoll{Code: start.Code, Secret: start.Secret}, &in)
	secret = append(secret, in.Token, start.Secret)

	_, _, out := a.v.send(http.MethodPost, "/oauth/register", "application/json", `{"client_name":"Robot","redirect_uris":["http://127.0.0.1/callback"]}`)
	a.v.client = out["client_id"].(string)
	agentKey, renew := a.v.enter(ana, AgentAnswer{Approve: true})
	secret = append(secret, agentKey, renew)
	if c := a.wrote("POST /oauth/requests/{id}", "agent allow Robot")[0]; c.By != "ana" || c.Detail != "the answer went to 127.0.0.1:4321" {
		t.Errorf("%+v", c)
	}

	got = a.do(a.owner, "PUT /settings/{name}", "/settings/log_level", Value{"warn"}, nil, "config edit log_level")
	if c := got[0]; c.Before != "info" || c.After != "warn" || c.Project != "" {
		t.Errorf("%+v", c)
	}
	got = a.do(ana.In("p"), "PUT "+inProject+"/settings/{name}", "/settings/forks", Value{"7"}, nil, "config edit forks")
	if c := got[0]; c.By != "ana" || c.After != "7" || c.Project != "p" {
		t.Errorf("%+v", c)
	}
	a.do(p, "PUT "+inProject+"/settings/{name}", "/settings/forks", Value{"7"}, nil) // the same

	a.do(p, "PUT "+inProject+"/secrets/{name}", "/secrets/x", Value{value}, nil, "vault set x")
	a.do(p, "PUT "+inProject+"/files/*", "/files/hosts.yaml", app.File{Text: "hosts:\n  a:\n", Mark: mark(t, p)}, nil, "file edit hosts.yaml")
	port, fingerprint := sshServer(t)
	a.do(p, "PUT "+inProject+"/secrets/{name}", "/secrets/key", app.SecretEdit{Kind: "ssh_key", Generate: true}, nil, "vault set key")
	got = a.do(p, "PUT "+inProject+"/secrets/{name}", "/secrets/key", app.SecretEdit{Tasks: new(true), Fields: map[string]string{"user": "deploy"}}, nil, "vault set key", "vault allow key")
	if got[0].Detail != "changed: user" || got[1].Before != "the tasks cannot use the private key" || got[1].After != "the tasks can use the private key" {
		t.Errorf("%+v", got)
	}
	got = a.do(p, "POST "+inProject+"/hosts/try", "/hosts/try", app.Try{Address: "127.0.0.1", Port: port, Access: "key", Trust: fingerprint}, nil, "vault try key")
	if want := fmt.Sprintf("on 127.0.0.1:%d", port); got[0].Detail != want && got[0].Detail != fmt.Sprintf("on [127.0.0.1]:%d", port) {
		t.Errorf("%+v", got)
	}
	host := app.NewHost{Name: "web", Address: "127.0.0.1", Port: port, Password: ssh, SudoPassword: sudo, Trust: fingerprint}
	got = a.do(p, "POST "+inProject+"/hosts", "/hosts", app.NewHost{Name: "db", Address: "192.0.2.1"}, nil, "host create db")
	if c := got[0]; c.After != mark(t, p) || c.Before == "" || c.Detail != "192.0.2.1, in hosts.yaml" {
		t.Errorf("%+v", c)
	}
	if err := p.Do(ctx, http.MethodPost, "/hosts", host, nil); err != nil {
		t.Fatal(err)
	}
	got = a.news()
	slices.SortFunc(got, func(x, y store.Change) int { return strings.Compare(x.Action+x.Target, y.Action+y.Target) })
	if len(got) != 4 || got[0].Action != "host create" || got[1].Action != "host trust" || got[1].After != fingerprint || got[2].Target != "ssh_web" || got[3].Target != "sudo_web" {
		t.Errorf("%+v", got)
	}
	var f app.File
	hosts := fmt.Sprintf("# %s\nhosts:\n  a:\n  web: {address: 127.0.0.1, port: %d}\n", text, port)
	now := mark(t, p)
	got = a.do(p, "PUT "+inProject+"/files/*", "/files/hosts.yaml", app.File{Text: hosts, Mark: now}, &f, "file edit hosts.yaml")
	if c := got[0]; c.Before != now || c.After != f.Mark {
		t.Errorf("%+v", c)
	}
	a.do(p, "PUT "+inProject+"/files/*", "/files/hosts.yaml", app.File{Text: hosts, Mark: f.Mark}, &f) // the same
	// It is known already, so nothing changes. Then as if it was not.
	const identity = "/hosts/web/identity"
	a.do(p, "PUT "+inProject+"/hosts/{host}/identity", identity, Trust{fingerprint}, nil)
	if err := os.Rename(filepath.Join(a.h.Dir, files.Private, "known_hosts"), filepath.Join(t.TempDir(), "x")); err != nil {
		t.Fatal(err)
	}
	a.do(p, "PUT "+inProject+"/hosts/{host}/identity", identity, Trust{fingerprint}, nil, "host trust web")

	x := Schedule{Name: "nightly", Task: "lento", When: "every day at 03:00", Vars: map[string]string{"pw": inVar}, Paused: true}
	got = a.do(p, "POST "+inProject+"/schedules", "/schedules", x, nil, "schedule create nightly")
	if !strings.HasPrefix(got[0].After, "lento, ") || !strings.HasSuffix(got[0].After, ", with the variables pw, paused") {
		t.Errorf("%+v", got[0])
	}
	x.Name, x.Vars, x.Hosts, x.Paused = "", nil, []string{"a"}, false
	got = a.do(p, "PUT "+inProject+"/schedules/{name}", "/schedules/nightly", x, nil, "schedule edit nightly")
	if c := got[0]; !strings.HasSuffix(c.Before, "paused") || !strings.HasSuffix(c.After, ", on a") {
		t.Errorf("%+v", c)
	}
	a.do(p, "DELETE "+inProject+"/schedules/{name}", "/schedules/nightly", nil, nil, "schedule delete nightly")

	fakeSSH(t)
	var run Started
	a.do(p, "POST "+inProject+"/runs", "/runs", app.RunRequest{Task: "lento"}, &run)
	at := fmt.Sprintf("/runs/%d", run.ID)
	got = a.do(ana.In("p"), "POST "+inProject+"/runs/{id}/cancel", at+"/cancel", nil, nil, "execution stop "+fmt.Sprint(run.ID))
	if c := got[0]; c.By != "ana" || c.Project != "p" || c.Detail != "lento" {
		t.Errorf("%+v", c)
	}
	if _, err := p.see(ctx, "p", fmt.Sprint(run.ID), func(app.Event) {}); err != nil {
		t.Fatal(err)
	}
	a.do(p, "POST "+inProject+"/runs/{id}/cancel", at+"/cancel", nil, nil) // it had ended

	a.do(p, "PUT "+inProject+"/settings/{name}", "/settings/approval", Value{"a"}, nil, "config edit approval", "approval hosts")
	for i, what := range []string{"approve", "refuse", "withdraw"} {
		err := p.Do(ctx, http.MethodPost, "/runs", app.RunRequest{Command: "echo " + inCommand, Hosts: []string{"a"}, Reason: "because"}, nil)
		if code(err) != app.CodeWaits {
			t.Fatal(err)
		}
		number := fmt.Sprint(i + 1)
		got = a.wrote("what waits", "approval ask "+number)
		if c := got[0]; c.Detail != "exec on a" || c.Project != "p" {
			t.Errorf("%+v", c)
		}
		who, route := p, "refuse"
		if what == "refuse" {
			who = a.owner.byAgent().In("p") // an agent does not
			if err := who.Do(ctx, http.MethodPost, "/approvals/"+number+"/refuse", Reason{}, nil); code(err) != "forbidden" {
				t.Error(err)
			}
			who = ana.In("p")
		}
		if what == "approve" {
			route = "approve"
		}
		a.do(who, "POST "+inProject+"/approvals/{id}/"+route, "/approvals/"+number+"/"+route, Reason{Reason: "why"}, nil, "approval "+what+" "+number)
	}
	a.do(p, "PUT "+inProject+"/settings/{name}", "/settings/approval", Value{}, nil, "config edit approval", "approval hosts")

	got = a.do(p, "DELETE "+inProject+"/secrets/{name}", "/secrets/x?force=true", nil, nil, "vault delete x")
	if !strings.Contains(got[0].Detail, "task senha") { // what stopped working
		t.Errorf("%+v", got)
	}

	g := officialtest.New(t)
	g.Add("wall", "1.0.0", "", "one")
	g.Publish(1)
	got = a.do(p, "POST "+inProject+"/modules", "/modules", ModuleNames{[]string{"wall"}}, nil, "module install wall")
	if c := got[0]; c.Project != "p" || c.After != "1.0.0" || !strings.HasPrefix(c.Detail, "official, sha256 ") {
		t.Errorf("%+v", c)
	}
	a.do(p, "POST "+inProject+"/modules/update", "/modules/update", ModuleNames{}, nil) // the same
	g.Add("wall", "1.1.0", "", "two")
	g.Publish(2)
	got = a.do(p, "POST "+inProject+"/modules/update", "/modules/update", ModuleNames{}, nil, "module update wall")
	if c := got[0]; c.Before != "1.0.0" || c.After != "1.1.0" {
		t.Errorf("%+v", c)
	}
	const byName = inProject + "/modules/{name}"
	a.do(p, "PUT "+byName, "/modules/wall", ModuleUse{Disabled: true}, nil, "module disable wall")
	a.do(p, "PUT "+byName, "/modules/module.wall", ModuleUse{}, nil, "module enable wall")
	a.do(p, "DELETE "+byName, "/modules/wall", nil, nil, "module delete wall")
	mine, shown := g.Module("mine", "0.1.0", "x"), app.ModuleFile{}
	for _, trust := range []string{"", "yes"} { // to look, and then to install
		if trust != "" {
			trust = shown.SHA256
		}
		if err := p.upload(ctx, "/modules/file", map[string]string{"trust": trust}, bytes.NewReader(mine), &shown); err != nil {
			t.Fatal(err)
		}
		if trust == "" {
			a.wrote("POST " + inProject + "/modules/file")
		}
	}
	if c := a.wrote("POST "+inProject+"/modules/file", "module install mine")[0]; c.Detail != "not official, sha256 "+shown.SHA256 {
		t.Errorf("%+v", c)
	}

	var saved bytes.Buffer
	if err := a.owner.save(ctx, NewBackup{Password: second, Project: "other"}, &saved); err != nil {
		t.Fatal(err)
	}
	if c := a.wrote("POST /backup", "backup other")[0]; c.Project != "other" {
		t.Errorf("%+v", c)
	}
	if err := os.Rename(filepath.Join(a.h.Dir, "projects", "other"), filepath.Join(t.TempDir(), "x")); err != nil {
		t.Fatal(err)
	}
	if err := a.owner.upload(ctx, "/restore", map[string]string{"password": second}, &saved, new(app.Restored)); err != nil {
		t.Fatal(err)
	}
	a.wrote("POST /restore", "restore other")
	// The DNS service answers here, and nothing goes to the internet.
	before := http.DefaultTransport
	http.DefaultTransport = duckDNS{before}
	defer func() { http.DefaultTransport = before }()
	got = a.do(a.owner, "PUT /domain", "/domain", app.NewHTTPS{Domain: "home", Token: value, IP: "192.0.2.1"}, nil, "domain set home.duckdns.org")
	if got[0].Detail != "by duckdns, to 192.0.2.1" {
		t.Errorf("%+v", got[0])
	}
	a.do(a.owner, "DELETE /domain", "/domain", nil, nil, "domain delete home.duckdns.org")

	a.do(a.owner, "DELETE /users/{name}", "/users/ana", nil, nil, "user delete ana")

	all := changing(t, a.h)
	for _, route := range all {
		if a.done[route] == (unaudited[route] != "") {
			t.Errorf("%s: a route that changes something is tried here, and one that writes nothing in the audit says why in unaudited", route)
		}
	}
	for route := range unaudited {
		if !slices.Contains(all, route) {
			t.Errorf("there is no %s", route)
		}
	}

	// The log has the same lines.
	for _, want := range []string{
		`msg=change by="the owner" action="user edit" target=ana before="p: operator on a, tasks: all" after="p: operator on a, tasks: lento, senha" address=127.0.0.1`,
		`msg=change by=ana action="config edit" project=p target=forks`,
	} {
		if !strings.Contains(a.log.String(), want) {
			t.Errorf("the log has no %s", want)
		}
	}
	if err := a.h.Close(); err != nil {
		t.Fatal(err)
	}
	places := map[string][]byte{"the log": a.log.Bytes()}
	for _, dir := range []string{"", "projects/p"} {
		found, err := filepath.Glob(filepath.Join(a.h.Dir, dir, files.Private, "*.db*"))
		if err != nil || len(found) == 0 {
			t.Fatal(found, err)
		}
		for _, path := range found {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			places[path] = b
		}
	}
	for where, b := range places {
		home := !strings.Contains(where, "projects")
		for _, s := range secret {
			// The schedule itself has its variables, and the history the commands, as
			// the guides say.
			if (s == inVar || s == inCommand) && !home {
				continue
			}
			forms := []string{s, hex.EncodeToString(app.Hash(s)), base64.StdEncoding.EncodeToString(app.Hash(s))}
			if where == "the log" {
				forms = append(forms, string(app.Hash(s)))
			}
			for _, form := range forms {
				if bytes.Contains(b, []byte(form)) {
					t.Errorf("%s has %q", where, form)
				}
			}
		}
	}
}

// changing are all routes that are not only to read: the ones of the reference,
// and the few that are not in it.
func changing(t *testing.T, h *app.Home) (out []string) {
	t.Helper()
	add := func(method, path string) {
		route := method + " " + strings.TrimPrefix(path, root)
		if method != http.MethodGet && !slices.Contains(out, route) {
			out = append(out, route)
		}
	}
	for _, e := range endpoints {
		add(e.Method, e.Path)
	}
	err := chi.Walk(Serve(h, Network{Log: h.Log}).(chi.Router), func(method, path string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if path != mcpPath || method == http.MethodPost { // the only one that it takes
			add(method, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Who looks after all sees all. An admin of a project sees only what is of it,
// and the others nothing.
func TestWhoSeesTheAudit(t *testing.T) {
	a, ctx := newAuditCase(t), t.Context()
	if err := a.h.Create("other", ""); err != nil {
		t.Fatal(err)
	}
	enter := func(name string, access ...store.Access) *Client {
		t.Helper()
		return as(a.owner.Base, newUser(t, a.owner, User{Name: name, Access: access}))
	}
	in := func(project string, role app.Role, on ...string) store.Access {
		return store.Access{Project: project, Role: string(role), On: on}
	}
	boss := enter("boss", in("all", app.Admin))
	looker := enter("looker", in("all", app.Viewer))
	ofP := enter("of_p", in("p", app.Admin), in("other", app.Viewer))
	runner := enter("runner", in("p", app.Operator, "a"))
	stranger := enter("stranger", in("other", app.Admin))
	both := enter("both", in("p", app.Admin), in("other", app.Admin))
	for _, name := range []string{"p", "other"} {
		if err := a.owner.In(name).Do(ctx, http.MethodPut, "/settings/forks", Value{"9"}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := ofP.In("p").Do(ctx, http.MethodPut, "/settings/forks", Value{"8"}, nil); err != nil {
		t.Fatal(err)
	}
	get := func(c *Client, query string) (string, []store.Change) {
		var all []store.Change
		err := c.Do(ctx, http.MethodGet, "/audit?"+query, nil, &all)
		return code(err), all
	}
	for _, x := range []struct {
		name  string
		who   *Client
		query string
		code  string
		many  int
	}{
		{"owner", a.owner, "", "", 9},
		{"boss", boss, "", "", 9},
		{"boss", boss, "limit=4", "", 4},
		{"boss", boss, "user=of_p", "", 1},
		{"boss", boss, "user=owner&project=p", "", 1},
		{"boss", boss, "project=p", "", 2},
		{"boss", boss, "project=gone", "", 0},
		{"boss", boss, "since=2020-01-01", "", 9},
		{"boss", boss, "since=2100-01-01", "", 0},
		{"boss", boss, "until=2020-01-01", "", 0},
		{"boss", boss, "until=" + time.Now().Format(time.DateOnly), "", 9}, // the whole day
		{"boss", boss, "until=x", "invalid", 0},
		{"boss", boss, "since=yesterday", "invalid", 0},
		{"of_p", ofP, "", "", 2},
		{"of_p", ofP, "project=p&limit=1", "", 1},
		{"of_p", ofP, "project=other", "forbidden", 0},
		{"of_p", ofP, "project=gone", "not_found", 0},
		{"both", both, "", "", 3},
		{"stranger", stranger, "", "", 1},
		{"stranger", stranger, "project=p", "not_found", 0},
		{"looker", looker, "", "forbidden", 0},
		{"looker", looker, "project=p", "forbidden", 0},
		{"runner", runner, "", "forbidden", 0},
		{"runner", runner, "project=p", "forbidden", 0},
	} {
		got, all := get(x.who, x.query)
		if got != x.code || len(all) != x.many {
			t.Errorf("%s %q: %q, %d", x.name, x.query, got, len(all))
		}
	}
	// Nothing takes a line out, or changes it.
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if err := a.owner.Do(ctx, method, "/audit", nil, nil); err == nil {
			t.Error(method, "is taken")
		}
	}
	if all := a.lines(); len(all) != 9 {
		t.Errorf("%+v", all)
	}
}

// An address that comes in a header is only what somebody says.
func TestAddressOfTheAudit(t *testing.T) {
	a := newAuditCase(t)
	code, _, _ := a.v.send(http.MethodPut, root+"/settings/log_level", "application/json", `{"value":"warn"}`,
		"Authorization", "Bearer the-owner", "X-Forwarded-For", "203.0.113.9", "X-Real-IP", "203.0.113.9", "Forwarded", "for=203.0.113.9")
	if all := a.lines(); code != http.StatusOK || len(all) != 1 || all[0].Address != "127.0.0.1" {
		t.Errorf("%d %+v", code, all)
	}
	// In the terminal, without a network, there is none.
	if err := Local(New(a.h)).Do(t.Context(), http.MethodPut, "/settings/log_level", Value{"info"}, nil); err != nil {
		t.Fatal(err)
	}
	if all := a.lines(); len(all) != 2 || all[0].Address != "" || all[0].By != "" {
		t.Errorf("%+v", all)
	}
}

// What an agent does is of the person, with a mark and from the same address,
// also with an ordinary key.
func TestAgentInTheAudit(t *testing.T) {
	a := newAuditCase(t)
	maria := person(t, a.owner, "maria", app.Admin)
	a.news()
	s, err := a.v.use(tokenOf(maria))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if text, ok := call(t, s, "change_setting", map[string]any{"name": "forks", "value": "3"}); !ok {
		t.Fatal(text)
	}
	if c := a.wrote("PUT", "config edit forks")[0]; c.By != "maria" || !c.Agent || c.Address != "127.0.0.1" || c.Who() != "maria, with an AI agent" {
		t.Errorf("%+v", c)
	}
	if text, ok := call(t, s, "list_audit", map[string]any{"user": "maria"}); !ok || !strings.Contains(text, `"action":"config edit"`) {
		t.Error(text)
	}
	if text, ok := call(t, s, "list_audit", map[string]any{"project": "nope"}); ok {
		t.Error(text)
	}
	viewer, err := a.v.use(tokenOf(person(t, a.owner, "joao", app.Viewer)))
	if err != nil {
		t.Fatal(err)
	}
	defer viewer.Close()
	if text, ok := call(t, viewer, "list_audit", nil); ok {
		t.Error(text)
	}
}

// In the same database, nothing changes without its line. In a file, the change
// stays, and who asked knows it, also who is not told of other errors.
func TestAuditThatFails(t *testing.T) {
	a, ctx := newAuditCase(t), t.Context()
	maria := person(t, a.owner, "maria", app.Admin)
	db, err := sql.Open(sqliteshim.ShimName, filepath.Join(a.h.Dir, files.Private, files.HomeDatabase))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("ALTER TABLE audit RENAME TO lost"); err != nil {
		t.Fatal(err)
	}
	if err := a.owner.Do(ctx, http.MethodPost, "/users", User{Name: "joao", Access: can(app.Viewer)}, nil); code(err) != "internal" || !strings.Contains(err.Error(), "nothing was changed") {
		t.Error(err)
	}
	if err := maria.Do(ctx, http.MethodPost, "/api-keys", NewKey{Name: "x"}, nil); code(err) != "internal" {
		t.Error(err)
	}
	if u, err := a.h.Store.Users(ctx); err != nil || len(u) != 1 {
		t.Errorf("%+v %v", u, err)
	}
	if k, err := a.h.Store.Keys(ctx, "maria"); err != nil || len(k) != 1 {
		t.Errorf("%+v %v", k, err)
	}
	err = maria.In("p").Do(ctx, http.MethodPut, "/settings/forks", Value{"3"}, nil)
	if code(err) != app.CodeUnrecorded || !strings.Contains(err.Error(), "the change was made") {
		t.Error(err)
	}
	if !strings.Contains(a.log.String(), `msg="a change is not in the audit" by=maria action="config edit" project=p target=forks`) {
		t.Error(a.log.String())
	}
	if err := a.owner.save(ctx, NewBackup{Password: "a long password"}, io.Discard); err == nil {
		t.Error("a backup without its line was given")
	}
	_, _, out := a.v.send(http.MethodPost, "/oauth/register", "application/json", `{"client_name":"Robot","redirect_uris":["http://127.0.0.1/callback"]}`)
	a.v.client = out["client_id"].(string)
	id := a.v.authorize().Query().Get("request")
	if err := maria.Do(ctx, http.MethodPost, "/oauth/requests/"+url.PathEscape(id), AgentAnswer{Approve: true}, nil); err == nil {
		t.Error("an agent came in without a line")
	}
}

// What a user can do is written whole. A new field of it has to be in the text.
func TestAccessInTheAudit(t *testing.T) {
	if n := reflect.TypeFor[store.Access]().NumField(); n != 5 {
		t.Errorf("store.Access has %d fields: write the new one in accessText, of app/audit.go, and here", n)
	}
}

// A run keeps the version of what it was made of, which is the one of the audit.
func TestVersionOfARun(t *testing.T) {
	fakeSSH(t)
	c := client(t, newProject(t), "")
	ran := func(r app.RunRequest) *store.Run {
		t.Helper()
		var s Started
		if err := c.Do(t.Context(), http.MethodPost, "/runs", r, &s); err != nil {
			t.Fatal(err)
		}
		run, _ := watch(t, c, fmt.Sprint(s.ID))
		return run
	}
	var f app.File
	if err := c.Do(t.Context(), http.MethodPut, "/files/tasks/one.yaml", app.File{Text: "- name: one\n  hosts: a\n  steps:\n    - run: echo oi\n"}, &f); err != nil {
		t.Fatal(err)
	}
	if run := ran(app.RunRequest{Task: "one"}); !slices.Equal(run.Files, []project.Used{{File: "tasks/one.yaml", Mark: f.Mark}}) {
		t.Errorf("%+v", run.Files)
	}
	if run := ran(app.RunRequest{Command: "echo oi", Hosts: []string{"a"}}); len(run.Files) != 0 {
		t.Errorf("%+v", run.Files)
	}
	var all []store.Change
	if err := home(c).Do(t.Context(), http.MethodGet, "/audit", nil, &all); err != nil || len(all) != 1 || all[0].After != f.Mark || all[0].Before != "" {
		t.Errorf("%+v %v", all, err)
	}
}

// duckDNS says yes to everything that is for DuckDNS.
type duckDNS struct{ http.RoundTripper }

func (d duckDNS) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host != "www.duckdns.org" {
		return d.RoundTripper.RoundTrip(r)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("OK")), Header: http.Header{}, Request: r}, nil
}
