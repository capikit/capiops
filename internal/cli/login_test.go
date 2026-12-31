package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/lan"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

const ownerToken = "a-token-only-for-this-test"

// far is the capiops of another computer, with its own certificate, as `serve`
// opens it on a network.
func far(t *testing.T) (h *app.Home, server, print string) {
	t.Helper()
	dir := t.TempDir()
	h, err := app.OpenHome(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Store.AddKey(t.Context(), store.Key{Name: "test"}, app.Hash(ownerToken)); err != nil {
		t.Fatal(err)
	}
	ca, err := lan.OpenCA(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := lan.Serve("127.0.0.1:0", ca, api.Serve(h, api.Network{Version: "v9", Log: slog.New(slog.DiscardHandler)}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close(); _ = h.Close() })
	if print, err = ca.Fingerprint(net.ParseIP("127.0.0.1")); err != nil {
		t.Fatal(err)
	}
	return h, "https://" + s.Addr.String(), print
}

// typed runs a command as a person would, and gives everything that it said.
func typed(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	return typedTo(t, true, stdin, args...)
}

// typedApart gives only the answer, without what goes to stderr.
func typedApart(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	return typedTo(t, false, stdin, args...)
}

func typedTo(t *testing.T, both bool, stdin string, args ...string) (string, error) {
	t.Helper()
	in, err := os.CreateTemp(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	if _, err := io.WriteString(in, stdin); err != nil {
		t.Fatal(err)
	}
	_, _ = in.Seek(0, io.SeekStart)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldIn, oldOut, oldErr := os.Stdin, os.Stdout, os.Stderr
	os.Stdin, os.Stdout = in, w
	if both {
		os.Stderr = w
	}
	said := make(chan string)
	go func() { b, _ := io.ReadAll(r); said <- string(b) }()
	c := root()
	c.SetArgs(args)
	c.SetOut(w)
	err = c.ExecuteContext(t.Context())
	os.Stdin, os.Stdout, os.Stderr = oldIn, oldOut, oldErr
	_ = w.Close()
	return <-said, err
}

func onlyHome(t *testing.T) (user string) {
	t.Helper()
	user = t.TempDir()
	for _, name := range []string{envHome, envServer, envToken, "XDG_DATA_HOME", "XDG_CONFIG_HOME", vault.EnvPassword, "DISPLAY", "WAYLAND_DISPLAY"} {
		t.Setenv(name, "")
	}
	t.Setenv("HOME", user)
	t.Chdir(user)
	return user
}

func TestLogin(t *testing.T) {
	user := onlyHome(t)
	h, server, print := far(t)
	for _, name := range []string{"shop", "clinic"} {
		if err := h.Create(name, ""); err != nil {
			t.Fatal(err)
		}
	}
	good := func(want string, args ...string) string {
		t.Helper()
		out, err := typed(t, "", args...)
		if err != nil || !strings.Contains(out, want) {
			t.Errorf("%v: %q %v", args, out, err)
		}
		return out
	}
	bad := func(want string, args ...string) {
		t.Helper()
		out, err := typed(t, "", args...)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
	file := filepath.Join(user, ".config/capiops", ctlFile)
	// Nothing is sent to a server that nobody confirmed.
	if _, err := typed(t, ownerToken, "login", server, "--name", "office"); err == nil || !strings.Contains(err.Error(), print) {
		t.Error(err)
	}
	bad("is another one", "login", server, "--trust", strings.Repeat("00", 32))
	bad("no key was given", "login", server, "--trust", print)
	if _, err := typed(t, "cops_WRONG", "login", server, "--trust", print); !isCode(err, "unauthorized") {
		t.Error(err)
	}
	if _, err := os.Stat(file); err == nil {
		t.Error("a login that did not work was kept")
	}
	bad("is this computer", "login", server, "--name", "local", "--trust", print)
	if out, err := typed(t, ownerToken+"\n", "login", server, "--name", "office", "--trust", strings.ToUpper(print)); err != nil || !strings.Contains(out, "Signed in to office as the owner") || strings.Contains(out, ownerToken) {
		t.Fatal(out, err)
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Error(info, err)
	}
	// There is no directory there, so it asks which project, and never guesses.
	bad("clinic, shop", "host", "list")
	bad(`no project "x" in office`, "use", "office/x")
	good("about office, project shop", "use", "office/shop")
	good("about office, project clinic", "use", "clinic")
	bad("clinic, shop", "use", "nope")
	bad("did not sign in to a server called", "use", "other/shop")
	good("about office, project shop", "use", "shop")
	// To sign in again does not forget it.
	if _, err := typed(t, ownerToken, "login", server, "--name", "office", "--trust", print); err != nil {
		t.Error(err)
	}
	bad("the project has none yet", "run", "x")
	out := good("→ office, project shop", "host", "create", "web1", "192.0.2.10", "--no-check")
	if strings.Count(out, "→") != 1 {
		t.Error(out)
	}
	if out := good("web1", "host", "list"); strings.Contains(out, "→") {
		t.Errorf("only looking does not need to say where: %q", out)
	}
	if out := good("HOST", "host", "list", "--project", "clinic"); strings.Contains(out, "web1") {
		t.Error(out)
	}
	good("shop *", "status")
	good("v9", "use")
	good("office\t"+server, "__complete", "use", "")
	good("clinic\t", "__complete", "use", "")
	good("web1\t", "__complete", "host", "show", "")
	good("Project new ready", "init", "new")
	if _, err := os.Stat(filepath.Join(h.Dir, "projects", "new", project.HostsFile)); err != nil {
		t.Error(err)
	}
	for _, name := range []string{".", "a/b", "/srv/x"} {
		bad("say only its name", "init", name)
	}
	bad("only with the projects of this computer", "ssh", "web1")
	bad("only with the projects of this computer", "vault", "close")
	bad("is a file of this computer", "exec", "all", "--ssh-config", "x", "--", "true")
	good("The code, good only once", "user", "create", "maria", "--role", "viewer")

	// The directory decides: in the one of a project, it is about that project.
	good("Project mine ready (", "init", "mine", "--context", "local")
	t.Chdir(filepath.Join(user, "mine", "tasks"))
	for _, args := range [][]string{{"host", "list"}, {"host", "list", "--context", "local"}} {
		if out := good("HOST", args...); strings.Contains(out, "web1") {
			t.Error(out)
		}
	}
	if out := good("mine2 added", "host", "create", "mine2", "192.0.2.11", "--no-check"); strings.Contains(out, "→") {
		t.Error(out)
	}
	good("office (for the commands outside", "status")
	good("so here the commands are about it", "use")
	good("not in this directory: it is", "use", "shop")
	bad("leave it, or add --context office", "user", "list")
	good("web1", "host", "list", "--context", "office")
	bad(`no project "shop"`, "host", "list", "--project", "shop")
	t.Chdir(user)
	good("web1", "host", "list")
	bad("go into its directory", "use", "local")
	good("mine2", "host", "list", "--context", "local", "--project", "mine")
	// One that came from Git is of this computer, whatever server is in use.
	if err := errors.Join(os.Mkdir("cloned", 0o755), os.WriteFile("cloned/hosts.yaml", nil, 0o600)); err != nil {
		t.Fatal(err)
	}
	good("with the files that were there", "init", "cloned")

	// For scripts.
	t.Setenv(envServer, server)
	good("web1", "host", "list", "--project", "shop")
	t.Setenv(envServer, "https://192.0.2.1")
	bad("there is no login for https://192.0.2.1", "host", "list", "--project", "shop")
	t.Setenv(envServer, "")

	// A key that was taken back, and a login that goes away.
	if out, err := typed(t, "", "logout", "office"); err != nil || !strings.Contains(out, "Forgot office") {
		t.Error(out, err)
	}
	if b, err := os.ReadFile(file); err != nil || strings.Contains(string(b), ownerToken) {
		t.Error("the key stayed in the file")
	}
	bad(`no login called "office"`, "host", "list", "--context", "office")
	bad("in your computer there is only you", "user", "list")
	bad("did not sign in to any server", "use", "shop")
}

// The backup goes to this computer, and one of this computer goes there.
func TestBackupFar(t *testing.T) {
	onlyHome(t)
	h, server, print := far(t)
	const master = "six plain words for a test here"
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	if err := h.Vault.Create(t.Context(), master); err != nil {
		t.Fatal(err)
	}
	if _, err := typed(t, ownerToken, "login", server, "--name", "office", "--trust", print); err != nil {
		t.Fatal(err)
	}
	// Nobody can answer, and nothing is left behind.
	if _, err := typed(t, "", "backup", "b.age"); err == nil || !strings.Contains(err.Error(), "set "+vault.EnvPassword) {
		t.Error(err)
	}
	if _, err := os.Stat("b.age"); !errors.Is(err, os.ErrNotExist) {
		t.Error("a file without a backup stayed:", err)
	}
	// The password of the environment of here goes with the request.
	t.Setenv(vault.EnvPassword, master)
	if out, err := typed(t, "", "backup", "env.age"); err != nil {
		t.Error(out, err)
	}
	t.Setenv(vault.EnvPassword, "")
	f, err := os.OpenFile("b.age", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	x, err := (&options{}).login()
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(x.dial().Save(t.Context(), "/backup", api.NewBackup{Password: master}, f), f.Close()); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(h.Dir, "projects", "shop")); err != nil {
		t.Fatal(err)
	}
	t.Setenv(vault.EnvPassword, master)
	if out, err := typed(t, "", "restore", "b.age"); err != nil || !strings.Contains(out, "Restored: shop") || !strings.Contains(out, "See if office") || !strings.Contains(out, "The credentials of the vault come in a backup") {
		t.Fatal(out, err)
	}
	if _, err := os.Stat(filepath.Join(h.Dir, "projects", "shop", project.HostsFile)); err != nil {
		t.Error(err)
	}
}

func TestLoginByBrowser(t *testing.T) {
	onlyHome(t)
	_, server, print := far(t)
	pin, err := trust(t.Context(), server, print)
	if err != nil {
		t.Fatal(err)
	}
	old := openBrowser
	defer func() { openBrowser = old }()
	for _, yes := range []bool{true, false} {
		openBrowser = func(link string) bool {
			at, code, _ := strings.Cut(link, "/cli-login?code=")
			owner := login{Server: at, Token: ownerToken, Certificate: pin}.dial()
			if err := owner.Do(t.Context(), http.MethodPost, "/cli-auth/"+code, api.TerminalAnswer{Approve: yes}, nil); err != nil {
				t.Error(err)
			}
			return true
		}
		x := login{Server: server, Certificate: pin}
		token, err := x.browser(t.Context())
		if !yes {
			if err == nil || !strings.Contains(err.Error(), "refused") {
				t.Error(err)
			}
			continue
		}
		var keys []store.Key
		x.Token = token
		if err := x.dial().Do(t.Context(), http.MethodGet, "/api-keys", nil, &keys); err != nil || len(keys) != 2 || !strings.HasPrefix(keys[1].Name, "terminal_") {
			t.Error(keys, err)
		}
	}
}

// What the server answers goes to the screen, so it cannot play with it.
func TestStrangeCode(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(api.TerminalStart{Code: "AB\x1b[2J", Secret: "x", Expires: 1, Interval: 1})
	}))
	defer s.Close()
	if _, err := (login{Server: s.URL}).browser(t.Context()); err == nil || !strings.Contains(err.Error(), "did not answer as capiops") {
		t.Error(err)
	}
}

// Another server in the same address, as somebody in the middle, gets nothing.
func TestCertificate(t *testing.T) {
	onlyHome(t)
	_, one, print := far(t)
	_, two, _ := far(t)
	pin, err := trust(t.Context(), one, print)
	if err != nil {
		t.Fatal(err)
	}
	if err := (login{Server: one, Token: ownerToken, Certificate: pin}).dial().Do(t.Context(), http.MethodGet, "/auth/me", nil, nil); err != nil {
		t.Error(err)
	}
	for _, x := range []login{{Server: two, Certificate: pin}, {Server: two}, {Server: one}} {
		if err := x.dial().Do(t.Context(), http.MethodGet, "/health", nil, nil); err == nil {
			t.Errorf("%+v was trusted", x)
		}
	}
	var away bytes.Buffer
	elsewhere, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	thief := &http.Server{Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { away.WriteString(r.Header.Get("Authorization")) })} //nolint:gosec
	go func() { _ = thief.Serve(elsewhere) }()
	defer thief.Close()
	sends, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	moved := &http.Server{Handler: http.RedirectHandler("http://"+elsewhere.Addr().String(), http.StatusTemporaryRedirect)} //nolint:gosec
	go func() { _ = moved.Serve(sends) }()
	defer moved.Close()
	if err := (login{Server: "http://" + sends.Addr().String(), Token: "secret"}).dial().Do(t.Context(), http.MethodGet, "/auth/me", nil, nil); err == nil || away.Len() > 0 {
		t.Error("the key went to another address", err)
	}
}

// A server that sends to https the ones that come without it is found by the same
// address, and by no other.
func TestLoginGoesToHTTPS(t *testing.T) {
	to := ""
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("a key went without encryption")
		}
		if to != "" {
			http.Redirect(w, r, strings.ReplaceAll(to, "HOST", r.Host), http.StatusTemporaryRedirect)
		}
	}))
	defer s.Close()
	safe := strings.Replace(s.URL, "http://", "https://", 1)
	for _, x := range []struct{ to, want, said string }{
		{"", s.URL, ""}, {"/cops/", s.URL, ""}, {"https://HOST/", safe, ""},
		{"https://other.example.com/x", "", `cops login "https://other.example.com"`}, {"http://other.example.com", "", "another address"},
	} {
		to = x.to
		got, err := encrypted(t.Context(), s.URL)
		if got != x.want || (err == nil) != (x.said == "") || err != nil && !strings.Contains(err.Error(), x.said) {
			t.Errorf("%q: %q %v", x.to, got, err)
		}
	}
	to = "https://other.example.com"
	onlyHome(t)
	if _, err := typed(t, "secret", "login", s.URL, "--with-token"); err == nil || !strings.Contains(err.Error(), "write it: `cops login") {
		t.Error(err)
	}
}

func TestServerAddress(t *testing.T) {
	for in, want := range map[string]string{
		"infra.example.com": "https://infra.example.com:7070", "srv": "https://srv:7070", "https://Infra.example.com/": "https://infra.example.com", "192.0.2.10:7070": "https://192.0.2.10:7070",
		"localhost:7070": "http://localhost:7070", "http://127.0.0.1:7070": "http://127.0.0.1:7070", "[::1]:7070": "http://[::1]:7070",
		"http://infra.example.com": "", "ftp://x": "", "": "", "https://a:b@x": "", "https://x/y": "", "https://x?y": "", "https://x/#token=y": "",
	} {
		if got, err := serverAddress(in); got != want || (err == nil) != (want != "") {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
}
