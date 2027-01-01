package api

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/remote"
	"golang.org/x/crypto/ssh"
)

// A host of the form goes to hosts.yaml, and its password only to the vault.
func TestAddHost(t *testing.T) {
	ctx, dir := t.Context(), newProject(t)
	c := client(t, dir, "")
	add := func(h app.NewHost) string {
		t.Helper()
		return code(c.Do(ctx, http.MethodPost, "/hosts", h, nil))
	}
	text := func() string {
		t.Helper()
		var f app.File
		if err := c.Do(ctx, http.MethodGet, "/files/hosts.yaml", nil, &f); err != nil {
			t.Fatal(err)
		}
		return f.Text
	}
	if err := c.Do(ctx, http.MethodPut, "/files/hosts.yaml", app.File{Text: "hosts:\n  a: # mine\n", Mark: mark(t, c)}, nil); err != nil {
		t.Fatal(err)
	}
	web := app.NewHost{Name: "Web-1", Address: "192.0.2.10", User: "deploy", Password: "the ssh one", SudoPassword: "the sudo one"}
	if got := add(web); got != app.CodeNoVault {
		t.Errorf("a password, without a vault: %s", got)
	}
	if err := home(c).Do(ctx, http.MethodPost, "/vault", Password{"a long password"}, nil); err != nil {
		t.Fatal(err)
	}
	for name, h := range map[string]app.NewHost{
		"an option of ssh": {Name: "x", Address: "-oProxyCommand=id"},
		"a user like one":  {Name: "x", Address: "x", User: "-l"},
		"a taken name":     {Name: "a", Address: "x"},
		"a bad name":       {Name: "x: y", Address: "x", Password: "p"},
	} {
		if got := add(h); got != "invalid" {
			t.Errorf("%s: %q", name, got)
		}
	}
	if got := add(web); got != "" {
		t.Fatal(got)
	}
	want := "hosts:\n  a: # mine\n  Web-1:\n    address: 192.0.2.10\n    user: deploy\n    password: ${{ vault.ssh_web_1 }}\n    sudo_password: ${{ vault.sudo_web_1 }}\n"
	if got := text(); got != want {
		t.Errorf("%s", got)
	}
	a, err := openHome(t, dir, "a long password").Project("p")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"ssh_web_1": web.Password, "sudo_web_1": web.SudoPassword} {
		if got, err := a.Vault.Get(ctx, name); err != nil || got != want {
			t.Errorf("%s: %q %v", name, got, err)
		}
	}
	// The password of another host is never written over.
	if got := add(app.NewHost{Name: "web_1", Address: "x", Password: "other"}); got != "invalid" || text() != want {
		t.Errorf("%q\n%s", got, text())
	}
}

func mark(t *testing.T, c *Client) string {
	t.Helper()
	var f app.File
	if err := c.Do(t.Context(), http.MethodGet, "/files/hosts.yaml", nil, &f); err != nil {
		t.Fatal(err)
	}
	return f.Mark
}

// sshServer only says who it is.
func sshServer(t *testing.T) (port int, fingerprint string) {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	conf := &ssh.ServerConfig{NoClientAuth: true}
	conf.AddHostKey(signer)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			_, _, _, _ = ssh.NewServerConn(conn, conf)
			_ = conn.Close()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port, ssh.FingerprintSHA256(signer.PublicKey())
}

// A host that somebody wrote by hand is trusted only with the fingerprint that a
// person saw, and only once.
func TestTrustHost(t *testing.T) {
	ctx, c := t.Context(), client(t, newProject(t), "")
	port, fingerprint := sshServer(t)
	text := fmt.Sprintf("hosts:\n  web:\n    address: 127.0.0.1\n    port: %d\n", port)
	if err := c.Do(ctx, http.MethodPut, "/files/hosts.yaml", app.File{Text: text, Mark: mark(t, c)}, nil); err != nil {
		t.Fatal(err)
	}
	const path = "/hosts/web/identity"
	look := func() (id remote.Identity) {
		t.Helper()
		if err := c.Do(ctx, http.MethodGet, path, nil, &id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	id := look()
	if id.Known || id.Fingerprint != fingerprint {
		t.Errorf("%+v", id)
	}
	if got := code(c.Do(ctx, http.MethodPut, path, Trust{"SHA256:other"}, nil)); got != "invalid" || look().Known {
		t.Error("another one was trusted", got)
	}
	if err := c.Do(ctx, http.MethodPut, path, Trust{id.Fingerprint}, nil); err != nil || !look().Known {
		t.Error(err)
	}
	if got := code(c.Do(ctx, http.MethodGet, "/hosts/nope/identity", nil, nil)); got != "not_found" {
		t.Error(got)
	}
}
