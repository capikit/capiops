package cli

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/project"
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
	create := func(name, user string) error {
		c := hostCreateCmd(&options{quiet: true})
		c.SilenceErrors, c.SilenceUsage = true, true
		c.SetArgs([]string{name, "127.0.0.1", "--port", port, "--user", user, "--trust", ssh.FingerprintSHA256(signer.PublicKey())})
		return c.ExecuteContext(t.Context())
	}
	if err := create("good", "root"); err != nil {
		t.Error(err)
	}
	if err := create("bad", "ana"); err == nil || !strings.Contains(err.Error(), "was added, but the test did not work: the host did not accept") {
		t.Error(err)
	}
	b, err := os.ReadFile(project.HostsFile)
	if err != nil || !strings.Contains(string(b), "good:") || !strings.Contains(string(b), "bad:") {
		t.Errorf("%s %v", b, err)
	}
}
