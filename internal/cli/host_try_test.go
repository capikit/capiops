package cli

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"golang.org/x/crypto/ssh"
)

// A new host is tested when it is added, and it stays when the test fails: who
// typed it corrects what is wrong. Run `make helpers` before.
func TestHostCreateTests(t *testing.T) {
	real, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("needs ssh")
	}
	dir := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv(envHome, dir)
	t.Setenv("CAPIOPS_KEEP_HELPER", "false")
	t.Setenv("CAPIOPS_SSH_SECONDS", "0")
	h, err := app.OpenHome(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	h.Close()
	t.Chdir(filepath.Join(dir, "projects", "shop"))

	// This ssh runs the command here, and takes only one user.
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \"$*\" in -G*) exec " + real + " \"$@\";; *'-l root'*) ;; *) echo 'Permission denied (publickey).' >&2; exit 255;; esac\nfor last; do :; done\nexec sh -c \"$last\"\n"
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))

	// The identity is asked without ssh.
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
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_, _, _, _ = ssh.NewServerConn(c, conf)
			_ = c.Close()
		}
	}()
	_, port, _ := net.SplitHostPort(l.Addr().String())
	create := func(name, user string, more ...string) error {
		c := hostCreateCmd(&options{quiet: true})
		c.SilenceErrors, c.SilenceUsage = true, true
		c.SetArgs(append([]string{name, "127.0.0.1", "--port", port, "--user", user}, more...))
		return c.ExecuteContext(t.Context())
	}
	// Without a terminal nobody is asked, and nothing is written.
	if err := create("nobody", "root"); err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Error(err)
	}
	if err := create("both", "root", "--yes", "--trust", "SHA256:x"); err == nil || !strings.Contains(err.Error(), "none of the o") {
		t.Error(err)
	}
	if err := create("good", "root", "--yes"); err != nil {
		t.Error(err)
	}
	if err := create("bad", "ana", "--trust", ssh.FingerprintSHA256(signer.PublicKey())); err == nil || !strings.Contains(err.Error(), "was added, but the test did not work: the host did not accept") {
		t.Error(err)
	}
	// Here it is the key of a person, that ssh-copy-id puts there. In the computer
	// of a server, or in its container, it is the one of the server.
	refused := func(name string) string {
		t.Helper()
		out, err := typed(t, "", "host", "create", name, "127.0.0.1", "--port", port, "--user", "ana", "--yes")
		if err == nil || !strings.Contains(err.Error(), "did not accept") {
			t.Error(name, err)
		}
		return out
	}
	if out := refused("mine"); !strings.Contains(out, "ssh-copy-id -p "+port+" ana@127.0.0.1") || strings.Contains(out, "authorized_keys") {
		t.Error(out)
	}
	if h, err = app.OpenHome(dir, ""); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(remote.MakeKey("capiops@test"), h.Vault.Serve(t.Context()), h.Close()); err != nil {
		t.Fatal(err)
	}
	public := remote.PublicKey()
	if out := refused("theirs"); public == "" || !strings.Contains(out, "Open a terminal on theirs as ana, the way you always do. Paste this there, and press Enter:\n\n  "+letIn(public)) || !strings.Contains(out, "--kind ssh_key --generate") || !strings.Contains(out, "`cops status`") || strings.Contains(out, "ssh-copy-id") {
		t.Error(out)
	}
	// With a credential in the vault, no other is made: the hosts know that one.
	if out, err := typed(t, "", "vault", "set", "production", "--kind", "ssh_key", "--user", "deploy", "--generate", "-o", "json"); err != nil || strings.Contains(out, "Paste this") {
		t.Fatal(out, err)
	}
	if out := refused("fourth"); strings.Contains(out, "--generate") || !strings.Contains(out, "`access: production`") {
		t.Error(out)
	}
	if b, err := os.ReadFile(project.HostsFile); err != nil || os.WriteFile(project.HostsFile, append([]byte("defaults:\n  access: production\n"), b...), 0o600) != nil {
		t.Fatal(err)
	}
	shown, err := typed(t, "", "vault", "show", "production", "-o", "jsonpath=$.fields.public_key")
	if err != nil {
		t.Fatal(err)
	}
	if out := refused("fifth"); strings.Contains(out, "--generate") || strings.Contains(out, "`cops status`") ||
		!strings.Contains(out, "Open a terminal on fifth as ana, the way you always do. Paste this there, and press Enter:\n\n  "+letIn(shown)) {
		t.Error(out)
	}
	for _, line := range []string{"status", "status -o json"} {
		if out, err := typed(t, "", strings.Fields(line)...); err != nil || !strings.Contains(out, public) {
			t.Error(line, out, err)
		}
	}
	b, err := os.ReadFile(project.HostsFile)
	if err != nil || !strings.Contains(string(b), "good:") || !strings.Contains(string(b), "bad:") || strings.Contains(string(b), "nobody:") || strings.Contains(string(b), "both:") {
		t.Errorf("%s %v", b, err)
	}

	// Another identity than the known one is never taken, not even with --yes.
	print := ""
	if err := (&client{}).believe(remote.Identity{Changed: true, Fingerprint: "SHA256:x"}, &print, "good", true); err == nil || print != "" {
		t.Errorf("%q %v", print, err)
	}
}

func TestCopyKey(t *testing.T) {
	for want, h := range map[string]app.NewHost{
		"ssh-copy-id 192.0.2.1":              {Address: "192.0.2.1"},
		"ssh-copy-id -p 2222 root@192.0.2.1": {Address: "192.0.2.1", Port: 2222, User: "root"},
	} {
		if got := copyKey(h); got != want {
			t.Errorf("%q, and not %q", got, want)
		}
	}
}

// The command works in a new home and in an old one, and twice is the same as once.
func TestLetIn(t *testing.T) {
	const key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHj it's mine"
	for name, before := range map[string]string{"new": "", "old": "ssh-rsa BBBB of-before"} { // with no end of line
		home := t.TempDir()
		dir := filepath.Join(home, ".ssh")
		file := filepath.Join(dir, "authorized_keys")
		if before != "" {
			if err := errors.Join(os.Mkdir(dir, 0o777), os.Chmod(dir, 0o777), os.WriteFile(file, []byte(before), 0o666)); err != nil {
				t.Fatal(err)
			}
		}
		for range 2 {
			cmd := exec.Command("sh", "-c", letIn(key))
			cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
			if out, err := cmd.CombinedOutput(); err != nil || len(out) != 0 {
				t.Fatal(name, err, string(out))
			}
		}
		b, err := os.ReadFile(file)
		if err != nil || strings.Count("\n"+string(b), "\n"+key+"\n") != 1 || !strings.HasPrefix(string(b), before) {
			t.Errorf("%s: %q %v", name, b, err)
		}
		for path, want := range map[string]os.FileMode{dir: 0o700, file: 0o600} {
			if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
				t.Errorf("%s: %v %v", name, info, err)
			}
		}
	}
}

func TestTemporary(t *testing.T) {
	for dir, want := range map[string]bool{"/tmp/shop": true, "/tmp": true, "/home/user/shop": false, "/tmpx/shop": false} {
		if temporary(dir) != want {
			t.Errorf("%s: not %v", dir, want)
		}
	}
}
