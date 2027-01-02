package app

import (
	"bytes"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/store"
)

func TestReadSetup(t *testing.T) {
	good := `domain: my-ops.duckdns.org
projects:
  - {name: shop, from: https://git.example.com/shop.git}
  - name: site
users:
  - {name: maria, role: operator, projects: [shop], hosts: [web]}
  - {name: ana, role: admin}
`
	s, err := ReadSetup([]byte(good))
	if err != nil || len(s.Projects) != 2 || s.Users[ownerAt(s.Users)].Name != "ana" || s.Users[0].Line != 6 || s.GitHosts()[0] != "git.example.com" {
		t.Fatalf("%+v %v", s, err)
	}
	if s, err := ReadSetup([]byte("restore: x.age\ndomain: a")); err != nil || s.Restore != "x.age" || s.Domain != "a.duckdns.org" {
		t.Error(s, err)
	}
	const ana = "users:\n  - {name: ana, role: admin}\n"
	for text, want := range map[string]string{
		"":                     "empty",
		"a: [":                 "line 1",
		"- a":                  "line 1: the file has fields",
		"projects: []":         "line 1: somebody has to be the administrator",
		ana + "hosts: []":      `line 3: unknown field "hosts"`,
		ana + "users: []":      "line 3: users appears twice",
		ana + "restore: x":     "line 2: a backup brings its own users",
		"restore: [x]":         "line 1: restore is the path",
		ana + "projects: shop": "line 3: projects is a list",
		ana + "sign_in: {}":    "line 3: say where",
		ana + "sign_in:\n  oidc: {issuer: a, client: b}": "line 4: issuer is the address",
		ana + "sign_in:\n  ldap: {address: 'ldaps://x', account: a, base: b}\n  groups: [{group: g, role: viewer, projects: [none]}]": `the project "none" of the group g`,
		ana + "domain: a b":                                                                               "line 3: the name has only",
		ana + "domain: {name: a, token: x}":                                                               "line 3: domain is only a name",
		ana + "projects:\n  - {name: Shop}":                                                               `line 4: "Shop" cannot be`,
		ana + "projects:\n  - {name: a}\n  - {name: a}":                                                   "line 5: the project \"a\" appears twice",
		ana + "projects:\n  - {name: a, from: git@example.com:a}":                                         "line 4: from is the address",
		ana + "projects:\n  - {name: a, from: 'https://u:p@example.com/a'}":                               "line 4: a password or a token does not go",
		ana + "  - {name: ana, role: viewer}":                                                             "line 3: the user \"ana\" appears twice",
		ana + "  - {name: rui}":                                                                           "line 3: say what rui can do",
		ana + "  - {name: rui, role: viewer, password: x}":                                                `line 3: unknown field "password"`,
		ana + "  - {name: rui, role: viewer, projects: shop}":                                             "line 3: name, full_name, email and role are texts",
		ana + "  - {name: rui, role: viewer, email: rui}":                                                 "line 3: this is not an e-mail",
		"users:\n  - {name: ana, role: admin, email: a@b.c}\n  - {name: rui, role: viewer, email: A@b.c}": "line 3: the e-mail a@b.c appears twice",
		ana + "  - {name: rui, role: viewer, projects: [shop]}":                                           `line 3: the project "shop" is not in this file`,
		"projects: [{name: a}]\nusers: [{name: a, role: admin, projects: [a]}]":                           "line 1: somebody",
	} {
		if _, err := ReadSetup([]byte(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, and not %q", text, err, want)
		}
	}
}

// repository serves what put writes, as any place with Git does, to who has the token.
func repository(t *testing.T, token string, put map[string]string) (url string) {
	t.Helper()
	dir, bare := t.TempDir(), filepath.Join(t.TempDir(), "shop.git")
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatal(string(out), err)
		}
	}
	for name, text := range put {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		var err error
		if to, ok := strings.CutPrefix(text, "-> "); ok {
			err = os.Symlink(to, path)
		} else {
			err = os.WriteFile(path, []byte(text), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main", dir)
	git("-C", dir, "add", "-A", "-f")
	git("-C", dir, "-c", "user.name=a", "-c", "user.email=a@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "one")
	git("clone", "-q", "--bare", dir, bare)
	git("-C", bare, "update-server-info")
	files := http.FileServer(http.Dir(filepath.Dir(bare)))
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, got, _ := r.BasicAuth(); got != token {
			w.Header().Set("WWW-Authenticate", "Basic")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		files.ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_SSL_CAINFO", ca)
	return s.URL + "/shop.git"
}

func TestBegin(t *testing.T) {
	ctx := t.Context()
	h, d := namedServer(t)
	from := repository(t, "of git", map[string]string{"hosts.yaml": "hosts:\n  a:\n    groups: [web]\n", "tasks/up.yaml": "- name: up\n  hosts: web\n  steps:\n    - run: uptime\n", "files/key": "-> ../../../.capiops/server.key"})
	text := `domain: home
projects:
  - {name: site}
  - {name: shop, from: ` + from + `}
users:
  - {name: maria, role: operator, projects: [shop], hosts: [web], tasks: [up], vault: true}
  - {name: ana, role: admin}
  - {name: rui, role: viewer}
sign_in:
  oidc: {issuer: "https://127.0.0.1:1", client: capiops}
  groups:
    - {group: support, role: viewer, projects: [shop]}
`
	begin := func(text string, with SetupSecrets) (Begun, error) {
		t.Helper()
		s, err := ReadSetup([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		return h.Begin(ctx, s, with, nil)
	}
	empty := func(why string) {
		t.Helper()
		if is, err := h.IsNew(ctx); err != nil || !is {
			t.Fatalf("%s: something stayed there: %v", why, err)
		}
		if left, _ := filepath.Glob(filepath.Join(h.Dir, files.Private, "setup-*")); len(left) > 0 {
			t.Error(why, left)
		}
	}
	good := SetupSecrets{DNSToken: "good", GitToken: "of git"}
	if _, err := begin(text, SetupSecrets{DNSToken: "good"}); err == nil || !strings.Contains(err.Error(), "line 4") || !strings.Contains(err.Error(), "CAPIOPS_GIT_TOKEN") {
		t.Error(err)
	}
	empty("without the token")
	if _, err := begin(strings.Replace(text, "[web]", "[db]", 1), good); err == nil || !strings.Contains(err.Error(), "line 6: maria: ") {
		t.Error(err)
	}
	empty("a host that is not there")

	// A wrong token of the DNS service does not stop the server.
	good.DNSToken = "bad"
	got, err := begin(text, good)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Problems) != 2 || !strings.Contains(got.Problems[1], "cops config edit sign_in") || !strings.Contains(got.Problems[0], "cops config edit domain home.duckdns.org") || d.pointed != 0 {
		t.Error(got.Problems)
	}
	if strings.Join(got.Projects, " ") != "site shop" || len(got.Invitations) != 3 || got.Invitations[0].Name != "ana" {
		t.Errorf("%+v", got)
	}
	if owner, err := h.Store.Owner(ctx); err != nil || owner != "ana" {
		t.Error(owner, err)
	}
	for _, i := range got.Invitations {
		if err := h.Accept(ctx, i.Name, i.Code, "a good password of "+i.Name+"!!"); err != nil {
			t.Error(i.Name, err)
		}
		if _, _, _, err := h.SignIn(ctx, i.Name, "a good password of "+i.Name+"!!", ""); err != nil {
			t.Error(i.Name, err)
		}
	}
	maria, err := h.Store.User(ctx, "maria")
	if err != nil || len(maria.Access) != 1 || maria.Access[0].Project != "shop" || maria.Access[0].Tasks[0] != "up" || !maria.Access[0].KeepsVault() {
		t.Errorf("%+v %v", maria, err)
	}
	if info, err := os.Lstat(filepath.Join(h.at("shop"), "files/key")); err != nil || !info.Mode().IsRegular() {
		t.Error("a link of a repository leads to what it wants", info, err)
	}
	if _, err := begin(text, good); !errors.Is(err, ErrBegan) {
		t.Error(err)
	}
	all, err := h.Store.Changes(ctx, store.WhichChanges{}, 50)
	if err != nil {
		t.Fatal(err)
	}
	by := 0
	for _, c := range all {
		if c.By == "setup.yaml" {
			by++
		}
	}
	if by != 5 {
		t.Errorf("%d changes in the audit, and not 2 projects and 3 users", by)
	}
}

func TestBeginRefusesARepository(t *testing.T) {
	h, _ := namedServer(t)
	for want, put := range map[string]map[string]string{
		"no hosts.yaml":      {"README.md": "x"},
		"directory .capiops": {"hosts.yaml": "hosts:\n", ".capiops/project.db": "x"},
	} {
		s, err := ReadSetup([]byte("users: [{name: ana, role: admin}]\nprojects: [{name: shop, from: " + repository(t, "", put) + "}]"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.Begin(t.Context(), s, SetupSecrets{}, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v, and not %q", err, want)
		}
	}
	if is, err := h.IsNew(t.Context()); err != nil || !is {
		t.Error("something stayed there", err)
	}
}

func TestBeginFromABackup(t *testing.T) {
	ctx, old := t.Context(), (*Home)(nil)
	old, _ = namedServer(t)
	s, err := ReadSetup([]byte("users: [{name: ana, role: admin}, {name: rui, role: viewer}]\nprojects: [{name: shop}]"))
	if err != nil {
		t.Fatal(err)
	}
	did, err := old.Begin(ctx, s, SetupSecrets{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := old.Accept(ctx, "ana", did.Invitations[0].Code, "a password that stays"); err != nil {
		t.Fatal(err)
	}
	b, err := old.Backup(ctx, "password of the file", "")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	text, err := io.ReadAll(b)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := namedServer(t)
	if s, err = ReadSetup([]byte("restore: x\ndomain: home")); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Begin(ctx, s, SetupSecrets{Password: "another password"}, bytes.NewReader(text)); err == nil {
		t.Error("any password opens it")
	}
	got, err := h.Begin(ctx, s, SetupSecrets{Password: "password of the file", DNSToken: "good"}, bytes.NewReader(text))
	if err != nil || !got.Restored || len(got.Projects) != 1 || len(got.Invitations) != 0 || len(got.Problems) != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	if _, _, _, err := h.SignIn(ctx, "ana", "a password that stays", ""); err != nil {
		t.Error(err)
	}
}
