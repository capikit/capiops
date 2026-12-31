package remote

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/secret"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
)

// ssh starts this same program to ask for a password.
func TestMain(m *testing.M) {
	if code, asked := Askpass(); asked {
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func newKey(t *testing.T) *secret.Key {
	t.Helper()
	text, err := secret.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	k, err := secret.OpenKey(text, "")
	if err != nil {
		t.Fatal(err)
	}
	return &k
}

// sshd is a server that lets in one key or one password, and tells what it saw.
type sshd struct {
	port    int
	known   string
	mu      sync.Mutex
	offered []string // the keys
	typed   []string // the passwords
	during  func()   // while somebody is inside
}

func newServer(t *testing.T, key ssh.PublicKey, password string) *sshd {
	t.Helper()
	if _, err := exec.LookPath("ssh"); err != nil {
		t.Skip("there is no ssh program")
	}
	s := &sshd{during: func() {}}
	_, private, _ := ed25519.GenerateKey(rand.Reader)
	host, _ := ssh.NewSignerFromKey(private)
	conf := &ssh.ServerConfig{MaxAuthTries: 20, NoClientAuth: key == nil && password == ""}
	conf.AddHostKey(host)
	if key != nil {
		conf.PublicKeyCallback = func(_ ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.offered = append(s.offered, ssh.FingerprintSHA256(k))
			if bytes.Equal(k.Marshal(), key.Marshal()) {
				return nil, nil
			}
			return nil, errors.New("no")
		}
	}
	if password != "" {
		conf.PasswordCallback = func(_ ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.typed = append(s.typed, string(p))
			if string(p) == password {
				return nil, nil
			}
			return nil, errors.New("no")
		}
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	s.port = l.Addr().(*net.TCPAddr).Port
	s.known = filepath.Join(t.TempDir(), "known_hosts")
	line := knownhosts.Line([]string{fmt.Sprintf("[127.0.0.1]:%d", s.port)}, host.PublicKey())
	if err := os.WriteFile(s.known, []byte(line+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go s.serve(c, conf)
		}
	}()
	return s
}

func (s *sshd) serve(c net.Conn, conf *ssh.ServerConfig) {
	defer c.Close()
	conn, channels, requests, err := ssh.NewServerConn(c, conf)
	if err != nil {
		return
	}
	defer conn.Close()
	go ssh.DiscardRequests(requests)
	for n := range channels {
		ch, in, err := n.Accept()
		if err != nil {
			return
		}
		if n.ChannelType() == "direct-tcpip" { // it is on the way to another
			var to struct {
				Host string
				Port uint32
				From string
				By   uint32
			}
			if ssh.Unmarshal(n.ExtraData(), &to) != nil {
				return
			}
			next, err := net.Dial("tcp", net.JoinHostPort(to.Host, fmt.Sprint(to.Port)))
			if err != nil {
				return
			}
			go ssh.DiscardRequests(in)
			go func() { _, _ = io.Copy(next, ch); _ = next.Close() }()
			go func() { _, _ = io.Copy(ch, next); _ = ch.Close() }()
			continue
		}
		for r := range in {
			_ = r.Reply(true, nil)
			if r.Type == "exec" {
				s.during()
				_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Code uint32 }{0}))
				_ = ch.Close()
				break
			}
		}
	}
}

func (s *sshd) host() *project.Host {
	h := &project.Host{Name: "a", Address: "127.0.0.1"}
	h.Port, h.User = s.port, "ana"
	return h
}

// ownPlace makes the sockets of a test be in a directory of it, short enough.
func ownPlace(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "ct")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("HOME", t.TempDir())
	return dir
}

func left(t *testing.T, dir string) []string {
	t.Helper()
	all, err := filepath.Glob(filepath.Join(dir, keeperPrefix+"*"))
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// The key goes in without a file, an argument or a variable of the environment
// having it, and nothing is left at the end. No other key is offered.
func TestKeyFromMemory(t *testing.T) {
	dir, key := ownPlace(t), newKey(t)
	s := newServer(t, key.Public, "")
	// A key that the settings of ssh have for every host.
	other := filepath.Join(t.TempDir(), "other")
	block, _ := pem.Decode([]byte(must(secret.NewKey())))
	config := filepath.Join(t.TempDir(), "config")
	if err := errors.Join(os.WriteFile(other, pem.EncodeToMemory(block), 0o600),
		os.WriteFile(config, []byte("Host *\n  IdentityFile "+other+"\n  ForwardAgent yes\n"), 0o600)); err != nil {
		t.Fatal(err)
	}
	inside := 0
	s.during = func() {
		inside++
		private, _ := ssh.MarshalPrivateKey(key.Private, "")
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, _ error) error {
			info, _ := d.Info()
			if info != nil && info.Mode().Perm()&0o077 != 0 && path != dir && d.IsDir() {
				t.Errorf("others can enter %s", path)
			}
			if text, err := os.ReadFile(path); err == nil && bytes.Contains(text, []byte("PRIVATE KEY")) || bytes.Contains(text, private.Bytes) {
				t.Errorf("the key is in %s", path)
			}
			return nil
		})
	}
	o := Options{Key: key, Only: true, KnownHosts: s.known, SSHConfig: config}
	if err := Try(t.Context(), s.host(), o); err != nil {
		t.Fatal(err)
	}
	if inside != 1 {
		t.Error("nobody got in")
	}
	if len(left(t, dir)) != 0 {
		t.Error("it left", left(t, dir))
	}

	// Refused, it tries nothing else.
	wrong := newServer(t, newKey(t).Public, "")
	o.KnownHosts = wrong.known
	if err := Try(t.Context(), wrong.host(), o); err == nil {
		t.Error("another key got in")
	}
	for _, f := range wrong.offered {
		if f != ssh.FingerprintSHA256(key.Public) {
			t.Error("another key of this computer was offered")
		}
	}
	if len(wrong.offered) == 0 {
		t.Error("the key was not offered")
	}
}

func must(s string, err error) string {
	if err != nil {
		panic(err)
	}
	return s
}

func TestPasswordFromMemory(t *testing.T) {
	dir := ownPlace(t)
	s := newServer(t, newKey(t).Public, "pass word\"1")
	o := Options{Password: "pass word\"1", Only: true, KnownHosts: s.known}
	cmd, way, err := sshCommand(t.Context(), s.host(), "x", o, "")
	if err != nil {
		t.Fatal(err)
	}
	way.Close()
	if strings.Contains(strings.Join(append(cmd.Args, cmd.Env...), "\n"), "pass word") {
		t.Error("the password is in the arguments or in the environment")
	}
	if err := Try(t.Context(), s.host(), o); err != nil {
		t.Fatal(err)
	}
	if len(s.offered) != 0 {
		t.Error("a key was offered, with a login")
	}
	o.Password = "wrong"
	if err := Try(t.Context(), s.host(), o); err == nil {
		t.Error("it got in with the wrong password")
	}
	if len(left(t, dir)) != 0 {
		t.Error("it left", left(t, dir))
	}
}

// Only the last host gets the password, also when the one on the way has the same
// address, with another port, which is all that ssh says when it asks.
func TestPasswordOnTheWay(t *testing.T) {
	ownPlace(t)
	last := newServer(t, nil, "p4ss")
	for _, way := range []*sshd{newServer(t, nil, "another"), newServer(t, nil, "")} {
		known, err := os.ReadFile(way.known)
		config := filepath.Join(t.TempDir(), "config")
		if err := errors.Join(err, os.WriteFile(way.known, append(known, must(read(last.known))...), 0o600),
			os.WriteFile(config, fmt.Appendf(nil, "Host way\n  HostName 127.0.0.1\n  Port %d\n  User ana\nHost 127.0.0.1\n  ProxyJump way\nHost *\n  UserKnownHostsFile %s\n", way.port, way.known), 0o600)); err != nil {
			t.Fatal(err)
		}
		before := len(last.typed)
		err = Try(t.Context(), last.host(), Options{Password: "p4ss", Only: true, SSHConfig: config})
		if len(way.typed) != 0 && slices.Contains(way.typed, "p4ss") {
			t.Error("the one on the way got the password of the last")
		}
		if open := way.port != 0 && len(last.typed) > before; open != (err == nil) {
			t.Errorf("%v, with %v", err, last.typed)
		}
	}
	if len(last.typed) != 1 {
		t.Errorf("the last one got %q", last.typed)
	}
}

func read(path string) (string, error) {
	b, err := os.ReadFile(path)
	return string(b), err
}

// A trial gets in with the credential, and not by a connection that the settings
// of a person left open, and it leaves none.
func TestTryOpensItsOwn(t *testing.T) {
	dir := ownPlace(t)
	s := newServer(t, nil, "p4ss")
	open := filepath.Join(dir, "m")
	config := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(config, []byte("Host *\n  ControlMaster auto\n  ControlPath "+open+"\n  ControlPersist 20\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	o := Options{Password: "p4ss", Only: true, KnownHosts: s.known, SSHConfig: config, Share: Share{Seconds: 20, Dir: filepath.Join(dir, "s")}}
	if err := Try(t.Context(), s.host(), o); err != nil {
		t.Fatal(err)
	}
	if isOpen(open) || len(must2(filepath.Glob(filepath.Join(dir, "s", "*")))) != 0 {
		t.Error("the trial left a connection open")
	}
	// One that the person opened.
	args := append(access(s.host(), o), "-o", "StrictHostKeyChecking=yes", "-o", "NumberOfPasswordPrompts=1", "127.0.0.1", "x")
	k, err := keep(o, func(string, bool) string { return "p4ss" })
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	cmd := exec.Command("ssh", args...)
	cmd.Env = append(os.Environ(), k.env()...)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	k.serve(cmd.Process.Pid)
	if err := cmd.Wait(); err != nil || !isOpen(open) {
		t.Fatal(err, "nothing is open")
	}
	defer leave(context.Background(), open, "exit")
	o.Password = "wrong"
	if err := Try(t.Context(), s.host(), o); err == nil {
		t.Error("the wrong password got in, by the connection of another")
	}
	if o.Share.socket(t.Context(), s.host(), o) == "" {
		t.Error("the settings of a person decide who shares the connection of a credential")
	}
}

func must2(all []string, err error) []string {
	if err != nil {
		panic(err)
	}
	return all
}

// Another program of the same user, that finds the sockets, gets nothing.
func TestOnlyThatSSH(t *testing.T) {
	ownPlace(t)
	k, err := keep(Options{Key: newKey(t), Password: "p"}, func(string, bool) string { return "p" })
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	if err := isPrivate(k.dir); err != nil {
		t.Error(err)
	}
	sleep := exec.Command("sleep", "30")
	if err := sleep.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sleep.Process.Kill(); _ = sleep.Wait() }()
	k.serve(sleep.Process.Pid)
	if got := ask(filepath.Join(k.dir, asksName), "x"); got != "" {
		t.Error("somebody else got the password")
	}
	c, err := net.Dial("unix", filepath.Join(k.dir, agentName))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if keys, err := agent.NewClient(c).List(); err == nil {
		t.Error("somebody else used the key", keys)
	}
}

// The agent answers one connection, lists one key, and signs only an entrance.
func TestOnlySigns(t *testing.T) {
	ownPlace(t)
	key := newKey(t)
	k, err := keep(Options{Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	k.serve(os.Getpid())
	c, err := net.Dial("unix", filepath.Join(k.dir, agentName))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	a := agent.NewClient(c)
	if all, err := a.List(); err != nil || len(all) != 1 {
		t.Fatal(all, err)
	}
	entrance := ssh.Marshal(struct {
		Session               []byte
		Request               byte
		User, Service, Method string
		Signed                bool
		Algorithm             string
		Key                   []byte
	}{make([]byte, 32), 50, "ana", "ssh-connection", "publickey", true, key.Public.Type(), key.Public.Marshal()})
	if _, err := a.Sign(key.Public, entrance); err != nil {
		t.Error("it does not sign an entrance:", err)
	}
	for _, other := range [][]byte{[]byte("SSHSIG a file"), nil, entrance[:len(entrance)-1]} {
		if _, err := a.Sign(key.Public, other); err == nil {
			t.Errorf("it signed %q", other)
		}
	}
	if err := a.Add(agent.AddedKey{PrivateKey: newKey(t).Private}); err == nil {
		t.Error("it took another key")
	}
	if err := a.RemoveAll(); err == nil {
		t.Error("it removed the key")
	}
	if again, err := net.Dial("unix", filepath.Join(k.dir, agentName)); err == nil {
		_ = again.SetDeadline(time.Now().Add(time.Second))
		if _, err := agent.NewClient(again).List(); err == nil {
			t.Error("it answered a second connection, as of who forwards it")
		}
		_ = again.Close()
	}
}

// What a program that died left is taken away, and what is in use is not.
func TestSweep(t *testing.T) {
	base := ownPlace(t)
	old := time.Now().Add(-time.Hour)
	dead := filepath.Join(base, keeperPrefix+"dead")
	if err := os.Mkdir(dead, 0o700); err != nil {
		t.Fatal(err)
	}
	l, err := listen(filepath.Join(dead, agentName))
	if err != nil {
		t.Fatal(err)
	}
	l.SetUnlinkOnClose(false)
	_ = l.Close()
	used, err := keep(Options{Key: newKey(t)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer used.Close()
	if err := errors.Join(os.Chtimes(dead, old, old), os.Chtimes(used.dir, old, old)); err != nil {
		t.Fatal(err)
	}
	swept.Delete(base)
	sweep(base)
	if all := left(t, base); len(all) != 1 || all[0] != used.dir {
		t.Error(all)
	}
}

// A place that is too long, or where somebody could put another directory, is
// not used.
func TestPrivateDir(t *testing.T) {
	long := filepath.Join(t.TempDir(), strings.Repeat("x", 120))
	open := filepath.Join(t.TempDir(), "open")
	if err := errors.Join(os.Mkdir(long, 0o700), os.Mkdir(open, 0o700), os.Chmod(open, 0o777)); err != nil {
		t.Fatal(err)
	}
	for _, base := range []string{long, open, "/nowhere"} {
		t.Setenv("XDG_RUNTIME_DIR", base)
		t.Setenv("TMPDIR", base)
		dir, err := privateDir()
		if err != nil {
			t.Fatal(err)
		}
		_ = os.RemoveAll(dir)
		if strings.HasPrefix(dir, base) || len(dir) > longest {
			t.Error(dir)
		}
	}
}

// Another value of the credential is another connection.
func TestShareFollowsTheCredential(t *testing.T) {
	dir := ownPlace(t)
	h := &project.Host{Name: "a", Address: "192.0.2.1"}
	h.Credential = "production"
	o := Options{Key: newKey(t), Revision: "1", Share: Share{Seconds: 60, Dir: filepath.Join(dir, "s"), Scope: "x"}}
	one := o.Share.socket(context.Background(), h, o)
	if again := o.Share.socket(t.Context(), h, o); one == "" || again != one {
		t.Fatalf("%q %q", one, again)
	}
	o.Revision = "2"
	if o.Share.socket(t.Context(), h, o) == one {
		t.Error("the connection of the credential that was replaced is still used")
	}
	o.Revision, h.Credential = "1", "other"
	if o.Share.socket(t.Context(), h, o) == one {
		t.Error("the connection of another credential is used")
	}

	// The same for a password that the host names by itself.
	h.Credential, h.Access.Password = "", "ssh_a"
	now := "1"
	o = Options{Password: "p4ss", Share: o.Share, Revise: func(ref string) string { return ref + now }}
	one = o.Share.socket(t.Context(), h, o)
	now = "2"
	if two := o.Share.socket(t.Context(), h, o); one == "" || two == "" || two == one {
		t.Error("the connection of the password that was replaced is still used")
	}
}
