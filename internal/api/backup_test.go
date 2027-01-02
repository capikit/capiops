package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/backup"
	"github.com/capikit/capiops/internal/company"
	"github.com/capikit/capiops/internal/companytest"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/passkeytest"
	"github.com/capikit/capiops/internal/store"
	"github.com/pquerna/otp/totp"
)

// bring sends a backup as the form of the web interface does.
func bring(t *testing.T, h *app.Home, b []byte, password, only string) (out app.Restored, err error) {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	file := func() io.Writer {
		if err := errors.Join(form.WriteField("password", password), form.WriteField("project", only)); err != nil {
			t.Fatal(err)
		}
		w, err := form.CreateFormFile("file", "x")
		if err != nil {
			t.Fatal(err)
		}
		return w
	}()
	if _, err := file.Write(b); err != nil {
		t.Fatal(err)
	}
	_ = form.Close()
	r, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://x/api/v1/restore", &body)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Content-Type", form.FormDataContentType())
	res, err := Local(New(h)).HTTP.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		e := &app.Error{}
		_ = json.NewDecoder(res.Body).Decode(e)
		return out, e
	}
	return out, json.NewDecoder(res.Body).Decode(&out)
}

// All projects come back in another place, with the vault, users and files; or
// one of them, in a home that has its own.
func TestBackup(t *testing.T) {
	const password = "a long password"
	backup.Cost = 10
	ctx, dir := t.Context(), newProject(t)
	h := openHome(t, dir, "")
	c := Local(New(h))
	save := func(password, only string) ([]byte, error) {
		var b bytes.Buffer
		err := c.save(ctx, NewBackup{Password: password, Project: only}, &b)
		return b.Bytes(), err
	}
	do := func(method, path string, in any) {
		t.Helper()
		if err := c.Do(ctx, method, path, in, nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := save("", ""); code(err) != app.CodeLocked {
		t.Errorf("no password: %v", err)
	}
	if _, err := save("short", ""); err == nil {
		t.Error("a short password, without a vault")
	}
	if _, err := save(password, ""); err != nil {
		t.Errorf("without a vault: %v", err)
	}
	if _, err := save(password, "nope"); code(err) != "not_found" {
		t.Errorf("a project that is not there: %v", err)
	}
	do(http.MethodPost, "/projects", NewProject{Name: "second"})
	do(http.MethodPost, "/vault", Password{Password: password})
	do(http.MethodPut, "/projects/p/secrets/x", Value{Value: "the secret value"})
	do(http.MethodPut, "/projects/p/secrets/site", app.SecretEdit{Kind: "login", Fields: map[string]string{"user": "robot", "password": "of the login"}, Description: new("the shop"), Expires: new("2099-01-31")})
	do(http.MethodPut, "/projects/second/secrets/y", Value{Value: "of the second"})
	do(http.MethodPost, "/users", User{Name: "maria", Access: []store.Access{{Project: "p", Role: "operator", On: []string{"a"}, Tasks: []string{"lento"}, Vault: new(true)}}})
	do(http.MethodPut, "/settings/log_level", Value{Value: "warn"})
	if _, err := save("another password", ""); code(err) != app.CodePassword {
		t.Errorf("the wrong password: %v", err)
	}

	script := filepath.Join(dir, "modules", "hi")
	if err := errors.Join(os.Mkdir(filepath.Dir(script), 0o755), os.WriteFile(script, []byte("#!/bin/sh\n"), 0o755),
		os.Symlink("hosts.yaml", filepath.Join(dir, "link")),
		os.WriteFile(filepath.Join(h.Dir, "old"+backup.Ext), nil, 0o600),
		os.Mkdir(filepath.Join(dir, files.Private, files.EditPrefix+"1"), 0o700)); err != nil {
		t.Fatal(err)
	}
	b, err := save(password, "")
	if err != nil {
		t.Fatal(err)
	}
	alone, err := save(password, "p")
	if err != nil {
		t.Fatal(err)
	}
	if left, _ := filepath.Glob(filepath.Join(h.Dir, files.Private, backup.Prefix+"*")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
	for _, clear := range []string{"the secret value", "hosts.yaml", "maria"} {
		if bytes.Contains(b, []byte(clear)) {
			t.Errorf("%q can be read in the backup", clear)
		}
	}
	fresh := func() *app.Home { return openHome(t, filepath.Join(t.TempDir(), "projects", "x"), "") }
	secret := func(h *app.Home, project, name, want string) {
		t.Helper()
		a, err := h.Project(project)
		if err != nil {
			t.Fatal(err)
		}
		if v, err := a.Vault.Get(ctx, name); err != nil || v != want {
			t.Errorf("%s of %s: %q %v", name, project, v, err)
		}
	}
	names := func(h *app.Home) string {
		all, err := h.Projects()
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(all, " ")
	}

	// Cut, changed or with another password, nothing is left behind.
	to := fresh()
	bad := map[string][]byte{"cut": b[:len(b)-40], "changed": bytes.Replace(b, b[len(b)-20:], make([]byte, 20), 1), "other": []byte("hello"), "password": b}
	for name, bad := range bad {
		pass := password
		if name == "password" {
			pass = "another password"
		}
		if _, err := bring(t, to, bad, pass, ""); code(err) != "invalid" {
			t.Errorf("%s: %v", name, err)
		}
		left, _ := filepath.Glob(filepath.Join(to.Dir, files.Private, backup.Prefix+"*"))
		if names(to) != "" || len(left) > 0 {
			t.Errorf("%s: something stayed: %v %v", name, names(to), left)
		}
	}
	// In a new home, all of it.
	out, err := bring(t, to, b, password, "")
	if err != nil || !out.Whole || names(to) != "p second" {
		t.Fatal(out, err, names(to))
	}
	described := func(h *app.Home) {
		t.Helper()
		secret(h, "p", "x", "the secret value")
		secret(h, "p", "site.password", "of the login")
		a, err := h.Project("p")
		if err != nil {
			t.Fatal(err)
		}
		if s, err := a.Secret(ctx, "site"); err != nil || s.Fields["user"] != "robot" || s.Description != "the shop" || s.Expires == nil || s.Created == nil {
			t.Errorf("%+v %v", s, err)
		}
	}
	described(to)
	secret(to, "second", "y", "of the second")
	if u, err := to.Store.Users(ctx); err != nil || len(u) != 1 || u[0].Access[0].Project != "p" || !slices.Equal(u[0].Access[0].Tasks, []string{"lento"}) || !u[0].Access[0].KeepsVault() {
		t.Errorf("the users: %+v %v", u, err)
	}
	if s, err := to.Settings(); err != nil || !slices.ContainsFunc(s, func(x config.Setting) bool { return x.Name == config.LogLevel && x.Value == "warn" }) {
		t.Errorf("the settings: %+v %v", s, err)
	}
	// The audit comes with the users that it is about, and goes on.
	history := func(h *app.Home) (out []string) {
		all, err := h.Store.Changes(ctx, store.WhichChanges{}, 100)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range all {
			out = append(out, c.Action+" "+c.Target)
		}
		return out
	}
	if got := history(to); !slices.Contains(got, "user create maria") || got[0] != "restore users, keys, settings and vault" {
		t.Errorf("the audit: %q", got)
	}
	at := filepath.Join(to.Dir, "projects", "p")
	if info, err := os.Stat(filepath.Join(at, "modules", "hi")); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("the module: %v %v", info, err)
	}
	if info, err := os.Stat(filepath.Join(at, files.Private, files.Database)); err != nil || info.Mode().Perm()&0o077 != 0 {
		t.Errorf("others can read the database: %v %v", info, err)
	}
	if l, err := os.Readlink(filepath.Join(at, "link")); err != nil || l != "hosts.yaml" {
		t.Errorf("the link: %q %v", l, err)
	}
	for _, no := range []string{"old" + backup.Ext, "projects/p/" + files.Private + "/" + files.EditPrefix + "1"} {
		if _, err := os.Lstat(filepath.Join(to.Dir, no)); err == nil {
			t.Errorf("%s came too", no)
		}
	}
	// Never over what is there, not even in part.
	if err := os.WriteFile(filepath.Join(at, "mine"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(to.Dir, "projects", "second"), filepath.Join(to.Dir, "projects", "kept")); err != nil {
		t.Fatal(err)
	}
	if _, err := bring(t, to, b, password, ""); code(err) != "exists" || names(to) != "kept p" {
		t.Errorf("over a project: %v %s", err, names(to))
	}
	if _, err := os.Stat(filepath.Join(at, "mine")); err != nil {
		t.Error(err)
	}
	secret(to, "kept", "y", "of the second")

	// One project goes to a home with another master password, and works there.
	other := fresh()
	if err := errors.Join(other.Create("theirs", ""), other.Vault.Create(ctx, "the other password")); err != nil {
		t.Fatal(err)
	}
	if _, err := bring(t, other, b, password, "nope"); code(err) != "invalid" {
		t.Errorf("a project that is not in the backup: %v", err)
	}
	if out, err := bring(t, other, b, password, "second"); err != nil || out.Whole {
		t.Fatal(out, err)
	}
	if out, err := bring(t, other, alone, password, ""); err != nil || out.Whole || names(other) != "p second theirs" {
		t.Fatal(out, err, names(other))
	}
	described(other)
	secret(other, "second", "y", "of the second")
	if u, err := other.Store.Users(ctx); err != nil || len(u) != 0 {
		t.Errorf("the users of the other home came: %+v %v", u, err)
	}
	if got := history(other); !slices.Equal(got, []string{"restore p", "restore second"}) {
		t.Errorf("the audit of the other home came: %q", got)
	}
	// The one that is alone tells nothing about the rest.
	where := t.TempDir()
	if err := backup.Extract(bytes.NewReader(alone), password, where); err != nil {
		t.Fatal(err)
	}
	s, err := store.OpenHome(filepath.Join(where, files.Private, files.HomeDatabase))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if u, err := s.Users(ctx); err != nil || len(u) != 0 {
		t.Errorf("%+v %v", u, err)
	}
	if c, err := s.Changes(ctx, store.WhichChanges{}, 9); err != nil || len(c) != 0 {
		t.Errorf("%+v %v", c, err)
	}
	if _, err := os.Stat(filepath.Join(where, "projects", "second")); err == nil {
		t.Error("the other project went too")
	}
}

// A new server already has its owner, who has to come in to restore.
// It goes on working, and a backup without a vault is as good as any.
func TestRestoreOnNewServer(t *testing.T) {
	const password = "a long password"
	backup.Cost = 10
	ctx := t.Context()
	old := openHome(t, newProject(t), "")
	theirs, err := old.AddKey(ctx, app.Owner, "script", false)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := Local(New(old)).save(ctx, NewBackup{Password: password}, &b); err != nil {
		t.Fatal(err)
	}
	h, err := app.OpenHome(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	registered(t, h)
	if out, err := bring(t, h, b.Bytes(), password, ""); err != nil || !out.Whole {
		t.Fatal(out, err)
	}
	if who, err := h.WhoHas(ctx, app.Hash(theirs)); err != nil || !who.Owner || who.Name != "ana" {
		t.Error(who, err)
	}
	if _, _, _, err := h.SignIn(ctx, "ana", goodPassword, ""); err != nil {
		t.Error(err)
	}
}

// How each one comes in goes in a backup, and stays as safe as it was.
func TestRestoreWaysIn(t *testing.T) {
	const password = "a long password"
	backup.Cost = 10
	ctx := t.Context()
	old := openHome(t, newProject(t), "")
	if err := old.Vault.Create(ctx, password); err != nil {
		t.Fatal(err)
	}
	registered(t, old)
	browser := []byte("her browser")
	x, err := old.BeginSecondStep(ctx, "ana", browser, goodPassword, "ops.example.com")
	if err != nil {
		t.Fatal(err)
	}
	now, err := totp.GenerateCode(x.Secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	codes, err := old.StartSecondStep(ctx, "ana", browser, now)
	if err != nil {
		t.Fatal(err)
	}
	d := passkeytest.New(t, namedOrigin, "ops.example.com")
	made, err := old.BeginPasskey(ctx, "ana", browser, goodPassword, namedOrigin)
	if err != nil {
		t.Fatal(err)
	}
	if err := old.AddPasskey(ctx, "ana", browser, "phone", namedOrigin, d.Make(made)); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := Local(New(old)).save(ctx, NewBackup{Password: password}, &b); err != nil {
		t.Fatal(err)
	}
	h, err := app.OpenHome(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if out, err := bring(t, h, b.Bytes(), password, ""); err != nil || !out.Whole {
		t.Fatal(out, err)
	}
	if err := h.Vault.Open(ctx, password); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := h.SignIn(ctx, "ana", goodPassword, ""); !errors.Is(err, app.ErrSecond) {
		t.Error("the second step was lost", err)
	}
	if _, _, _, err := h.SignIn(ctx, "ana", goodPassword, codes[1]); err != nil {
		t.Error(err)
	}
	ask, err := h.AskPasskey(namedOrigin)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := h.SignInPasskey(ctx, namedOrigin, d.Sign(ask)); err != nil {
		t.Error(err)
	}
}

// A backup brings another vault, and what the new server had closed still opens.
func TestRestoreKeepsWhatIsHere(t *testing.T) {
	const password = "a long password"
	backup.Cost = 10
	ctx := t.Context()
	old := openHome(t, newProject(t), "")
	if err := old.Vault.Create(ctx, password); err != nil {
		t.Fatal(err)
	}
	registered(t, old)
	var b bytes.Buffer
	if err := Local(New(old)).save(ctx, NewBackup{Password: password}, &b); err != nil {
		t.Fatal(err)
	}
	h, err := app.OpenHome(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if err := h.Vault.Serve(ctx); err != nil {
		t.Fatal(err)
	}
	registered(t, h)
	d := companytest.NewDirectory(t, companytest.Entry{DN: "uid=jo,dc=example,dc=com", Password: "password of jo", Has: map[string][]string{"uid": {"jo"}, "entryUUID": {"u-1"}}})
	if err := h.SetCompany(ctx, app.NewCompany{Company: app.Company{LDAP: &company.LDAP{Address: d.Address, Account: companytest.Reader, Base: "dc=example,dc=com", CA: d.CA}}, LDAPPassword: companytest.Secret}); err != nil {
		t.Fatal(err)
	}
	browser := []byte("her browser")
	x, err := h.BeginSecondStep(ctx, "ana", browser, goodPassword, "ops.example.com")
	if err != nil {
		t.Fatal(err)
	}
	code := func(at time.Time) string {
		c, err := totp.GenerateCode(x.Secret, at)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	if _, err := h.StartSecondStep(ctx, "ana", browser, code(time.Now().Add(-30*time.Second))); err != nil {
		t.Fatal(err)
	}
	if out, err := bring(t, h, b.Bytes(), password, ""); err != nil || !out.Whole {
		t.Fatal(out, err)
	}
	if _, _, _, err := h.SignIn(ctx, "ana", goodPassword, code(time.Now())); err != nil {
		t.Error("the owner stayed outside:", err)
	}
	if _, _, _, err := h.SignIn(ctx, "jo", "password of jo", ""); err != nil {
		t.Error("the company stayed outside:", err)
	}
}
