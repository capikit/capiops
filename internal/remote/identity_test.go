package remote

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/capikit/capiops/internal/project"
)

// server is an SSH server that only says who it is.
func server(t *testing.T, at string) (addr string, stop func()) {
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
	l, err := net.Listen("tcp", at)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() { _, _, _, _ = ssh.NewServerConn(c, conf); _ = c.Close() }()
		}
	}()
	return l.Addr().String(), func() { _ = l.Close() }
}

// A server is trusted only by the fingerprint that a person saw, and one that
// changed is never trusted.
func TestIdentity(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	// Only our file counts: nothing of who runs the test.
	conf := filepath.Join(dir, "conf")
	if err := os.WriteFile(conf, []byte("UserKnownHostsFile "+dir+"/none\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".capiops"), 0o700); err != nil {
		t.Fatal(err)
	}
	o := Options{SSHConfig: conf, KnownHosts: filepath.Join(dir, ".capiops", "known_hosts")}
	addr, stop := server(t, "127.0.0.1:0")
	ip, port, _ := net.SplitHostPort(addr)
	n, _ := strconv.Atoi(port)
	h := &project.Host{Name: "a", Address: ip, Access: project.Access{Port: n}}

	id, err := Identify(ctx, h, o)
	if err != nil || id.Known || id.Changed || id.Type != "ed25519" || !strings.HasPrefix(id.Fingerprint, "SHA256:") {
		t.Fatalf("%+v %v", id, err)
	}
	if err := Trust(id, o, "SHA256:other"); err == nil {
		t.Error("trusted without the right fingerprint")
	}
	if _, err := os.Stat(o.KnownHosts); err == nil {
		t.Error("something was written")
	}
	if err := Trust(id, o, id.Fingerprint); err != nil {
		t.Fatal(err)
	}
	if again, err := Identify(ctx, h, o); err != nil || !again.Known || again.Changed {
		t.Errorf("%+v %v", again, err)
	}
	// ssh itself reads the file.
	if out, err := exec.CommandContext(ctx, "ssh", append(append([]string{"-G"}, access(h, o)...), ip)...).Output(); err != nil || !strings.Contains(string(out), o.KnownHosts) {
		t.Errorf("%v\n%s", err, out)
	}

	stop()
	if _, err := Identify(ctx, h, o); err == nil || !strings.Contains(err.Error(), "did not answer") {
		t.Error(err)
	}
	_, stop = server(t, addr)
	defer stop()
	other, err := Identify(ctx, h, o)
	if err != nil || other.Known || !other.Changed {
		t.Fatalf("another server in the same place: %+v %v", other, err)
	}
	if err := Trust(other, o, other.Fingerprint); err == nil || !strings.Contains(err.Error(), "another identity") {
		t.Error(err)
	}
	// What it says to do is what makes it a new server again.
	if len(other.Forget) != 1 {
		t.Fatal(other.Forget)
	}
	if out, err := exec.CommandContext(ctx, "sh", "-c", other.Forget[0]).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if again, err := Identify(ctx, h, o); err != nil || again.Known || again.Changed {
		t.Errorf("after forgetting it: %+v %v", again, err)
	}

	if err := os.WriteFile(conf, []byte("ProxyJump x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Identify(ctx, h, o); err != errByHand {
		t.Error(err)
	}
}
