package remote

import (
	"bytes"
	"context"
	"crypto"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/capikit/capiops/internal/secret"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// keeper gives a secret of the vault to one ssh program, from the memory of this
// one. Nothing secret goes to the disk, to the arguments or to the environment:
// ssh gets only the path of a socket. A key is never given either, only what ssh
// asks to be signed with it.
//
// The sockets are in a new directory that only this user can enter. As others of
// this user could, who comes also has to be that ssh, or a program that it
// started, where the system tells it.
type keeper struct {
	dir     string
	agent   *net.UnixListener // for the key
	asks    *net.UnixListener // for the passwords
	key     *secret.Key
	answer  func(question string, last bool) string
	started sync.Once
	closed  sync.Once
}

const (
	keeperPrefix = "cops-"
	agentName    = "a"
	asksName     = "p"
	publicName   = "key.pub"
	configName   = "config"
	// longest is how long the path of a socket can be, in every system.
	longest = 100
	// maxQuestion is more than what ssh asks.
	maxQuestion = 8 << 10
)

// keep makes the sockets for what is in the options, or nothing when there is
// nothing to give. ssh can be started then, and has to be told to serve.
func keep(o Options, answer func(question string, last bool) string) (_ *keeper, err error) {
	if o.Key == nil && o.Password == "" && o.KeyPassword == "" {
		return nil, nil
	}
	dir, err := privateDir()
	if err != nil {
		return nil, err
	}
	k := &keeper{dir: dir, key: o.Key, answer: answer}
	defer func() {
		if err != nil {
			k.Close()
		}
	}()
	if o.Key != nil {
		// ssh uses a key of an agent, and no other, when it has its public half.
		if err := create(filepath.Join(dir, publicName), ssh.MarshalAuthorizedKey(o.Key.Public), 0o600); err != nil {
			return nil, err
		}
		if k.agent, err = listen(filepath.Join(dir, agentName)); err != nil {
			return nil, err
		}
	}
	if o.Password != "" || o.KeyPassword != "" {
		if k.asks, err = listen(filepath.Join(dir, asksName)); err != nil {
			return nil, err
		}
	}
	return k, nil
}

func listen(path string) (*net.UnixListener, error) {
	return net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
}

var plainPath = regexp.MustCompile(`^/[A-Za-z0-9/._-]*$`) // nothing that ssh would replace

// privateDir makes one that only this user can enter, in the first place that
// takes a socket.
func privateDir() (string, error) {
	var bad error
	for _, base := range []string{os.Getenv("XDG_RUNTIME_DIR"), os.TempDir(), "/tmp"} {
		if !plainPath.MatchString(base) || len(base)+len(keeperPrefix)+20 > longest || !safeBase(base) {
			continue
		}
		sweep(base)
		dir, err := os.MkdirTemp(base, keeperPrefix)
		if err != nil {
			bad = err
			continue
		}
		err = isPrivate(dir)
		if err == nil {
			var l *net.UnixListener
			if l, err = listen(filepath.Join(dir, "try")); err == nil {
				_ = l.Close()
				return dir, nil
			}
		}
		_ = os.RemoveAll(dir)
		bad = err
	}
	return "", fmt.Errorf("there is no private place for the socket that gives a secret to ssh, neither in XDG_RUNTIME_DIR nor in /tmp: %w", bad)
}

// safeBase is a directory where nobody else can put another in the place of ours.
func safeBase(base string) bool {
	info, err := os.Stat(base)
	if err != nil || !info.IsDir() {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(st.Uid) != os.Geteuid() && st.Uid != 0 {
		return false
	}
	return info.Mode().Perm()&0o022 == 0 || info.Mode()&fs.ModeSticky != 0
}

// isPrivate says whether only this user can enter a directory.
func isPrivate(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || info.Mode().Perm()&0o077 != 0 || !ok || int(st.Uid) != os.Geteuid() {
		return fmt.Errorf("%s can be opened by others", dir)
	}
	return nil
}

var swept sync.Map

// sweep takes away what a program that died left there, once for each place. It
// never had a secret: only sockets and a public key.
func sweep(base string) {
	if _, done := swept.LoadOrStore(base, true); done {
		return
	}
	all, _ := filepath.Glob(filepath.Join(base, keeperPrefix+"*"))
	for _, dir := range all {
		info, err := os.Lstat(dir)
		if err != nil || time.Since(info.ModTime()) < time.Minute || isPrivate(dir) != nil || inUse(dir) {
			continue
		}
		for _, name := range []string{agentName, asksName, publicName, configName, "try"} { // and nothing else, if it is not ours
			_ = os.Remove(filepath.Join(dir, name))
		}
		_ = os.Remove(dir)
	}
}

func inUse(dir string) bool {
	for _, name := range []string{agentName, asksName} {
		c, err := net.DialTimeout("unix", filepath.Join(dir, name), time.Second)
		if err == nil {
			_ = c.Close()
			return true
		}
		if !errors.Is(err, syscall.ECONNREFUSED) && !errors.Is(err, fs.ErrNotExist) {
			return true // not sure
		}
	}
	return false
}

// args are the ones of ssh to use only this key.
func (k *keeper) args() []string {
	if k == nil || k.agent == nil {
		return nil
	}
	return []string{"-i", filepath.Join(k.dir, publicName), "-o", "IdentityAgent=" + filepath.Join(k.dir, agentName), "-o", "IdentitiesOnly=yes", "-o", "ForwardAgent=no", "-o", "AddKeysToAgent=no"}
}

// serve begins to answer, only to this process and to what it starts. Who came
// before waits.
func (k *keeper) serve(pid int) {
	if k == nil {
		return
	}
	k.started.Do(func() {
		if k.agent != nil {
			go k.sign(pid)
		}
		if k.asks != nil {
			go k.answers(pid)
		}
	})
}

// sign takes one connection, which is all that ssh makes to get in. One more
// would be of who uses the agent from the other side, if somebody forwards it.
func (k *keeper) sign(pid int) {
	for {
		c, err := k.agent.AcceptUnix()
		if err != nil {
			return
		}
		if ok, _ := from(c, pid, false); !ok {
			_ = c.Close()
			continue
		}
		_ = k.agent.Close()
		ring := agent.NewKeyring()
		if ring.Add(agent.AddedKey{PrivateKey: k.key.Private}) == nil {
			_ = agent.ServeAgent(onlySign{ring.(agent.ExtendedAgent)}, c)
		}
		_ = c.Close()
		return
	}
}

func (k *keeper) answers(pid int) {
	for {
		c, err := k.asks.AcceptUnix()
		if err != nil {
			return
		}
		go func() {
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(10 * time.Second))
			ok, last := from(c, pid, true)
			if !ok {
				return
			}
			question, err := io.ReadAll(io.LimitReader(c, maxQuestion))
			if err == nil {
				_, _ = io.WriteString(c, k.answer(string(question), last))
			}
		}()
	}
}

// ask is the other side: the question of ssh, to the program that has the answer.
func ask(socket, question string) string {
	c, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		return ""
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(time.Minute))
	if _, err := io.WriteString(c, question); err != nil || c.CloseWrite() != nil {
		return ""
	}
	answer, _ := io.ReadAll(io.LimitReader(c, secret.Most))
	return string(answer)
}

// from says whether it is this user that connects and, where the system can
// tell, whether it is this process or, with below, one that it started. direct is
// that no other program is between them: the ssh of a host on the way (ProxyJump)
// is one.
func from(c *net.UnixConn, pid int, below bool) (ok, direct bool) {
	uid, who, err := peer(c)
	if errors.Is(err, errors.ErrUnsupported) {
		return true, true // only the directory protects it, and the address in the question
	}
	if err != nil || uid != os.Geteuid() {
		return false, false
	}
	for steps := range 20 {
		if who == pid {
			return true, steps <= 1
		}
		if !below || who <= 1 {
			return false, false
		}
		if who, err = parent(who); err != nil {
			return false, false
		}
	}
	return false, false
}

// Close ends it, and nothing is left.
func (k *keeper) Close() {
	if k == nil {
		return
	}
	k.closed.Do(func() {
		for _, l := range []*net.UnixListener{k.agent, k.asks} {
			if l != nil {
				_ = l.Close()
			}
		}
		_ = os.RemoveAll(k.dir)
	})
}

// onlySign is an agent that lists its key and signs an entrance with it, and does
// nothing else.
type onlySign struct{ agent.ExtendedAgent }

var errOnlySign = errors.New("this agent only signs an entrance")

func (onlySign) Add(agent.AddedKey) error                 { return errOnlySign }
func (onlySign) Remove(ssh.PublicKey) error               { return errOnlySign }
func (onlySign) RemoveAll() error                         { return errOnlySign }
func (onlySign) Lock([]byte) error                        { return errOnlySign }
func (onlySign) Unlock([]byte) error                      { return errOnlySign }
func (onlySign) Signers() ([]ssh.Signer, error)           { return nil, errOnlySign }
func (onlySign) Extension(string, []byte) ([]byte, error) { return nil, agent.ErrExtensionUnsupported }
func (s onlySign) Sign(k ssh.PublicKey, data []byte) (*ssh.Signature, error) {
	return s.SignWithFlags(k, data, 0)
}

func (s onlySign) SignWithFlags(k ssh.PublicKey, data []byte, flags agent.SignatureFlags) (*ssh.Signature, error) {
	if !isEntrance(data, k) || k.Type() == ssh.KeyAlgoRSA && flags == 0 { // that would be SHA-1
		return nil, errOnlySign
	}
	return s.ExtendedAgent.SignWithFlags(k, data, flags)
}

// isEntrance says whether this is what ssh signs to get in a server, and not
// something else that a signature would be good for.
func isEntrance(data []byte, k ssh.PublicKey) bool {
	var in struct {
		Session               []byte
		Request               byte
		User, Service, Method string
		Signed                bool
		Algorithm             string
		Key                   []byte
		Rest                  []byte `ssh:"rest"`
	}
	return ssh.Unmarshal(data, &in) == nil && len(in.Session) >= crypto.SHA1.Size() && in.Request == 50 && in.Service == "ssh-connection" &&
		slices.Contains([]string{"publickey", "publickey-hostbound-v00@openssh.com"}, in.Method) && in.Signed && bytes.Equal(in.Key, k.Marshal()) // private-check: ignore
}

// alone makes ssh forget the other keys that its settings have for this host. It
// adds them to the ones that it is told to use, so when there is any, ssh gets a
// copy of the settings without them. args are the ones that say how to get in.
func (k *keeper) alone(ctx context.Context, args []string, address, config string) ([]string, error) {
	if k == nil || k.agent == nil {
		return args, nil
	}
	lines, err := settings(ctx, args, address)
	if err != nil {
		return args, nil // ssh says what is wrong when it connects
	}
	others, own := false, ""
	for _, l := range lines {
		name, v, _ := strings.Cut(l, " ")
		switch {
		case name == "certificatefile", name == "identityfile" && v != filepath.Join(k.dir, publicName):
			others = true
		case name == "proxyjump" && v != "none":
			own += "proxycommand " + jump(v, config) + "\n"
		case slices.Contains(kept, name) && v != "" && v != "none":
			own += l + "\n"
		}
	}
	if !others {
		return args, nil
	}
	if config != "" { // access puts it first
		args = args[2:]
	}
	path := filepath.Join(k.dir, configName)
	return append([]string{"-F", path}, args...), create(path, []byte(own), 0o600)
}

// kept are the settings that say how to reach a host, and what a person wants in
// a terminal.
var kept = []string{
	"hostname", "port", "user", "addressfamily", "bindaddress", "bindinterface", "proxycommand", "hostkeyalias", "userknownhostsfile", "globalknownhostsfile",
	"stricthostkeychecking", "checkhostip", "verifyhostkeydns", "updatehostkeys", "hashknownhosts", "ciphers", "macs", "kexalgorithms", "hostkeyalgorithms", "pubkeyacceptedalgorithms",
	"casignaturealgorithms", "requiredrsasize", "connectionattempts", "tcpkeepalive", "ipqos", "rekeylimit", "loglevel", "escapechar", "requesttty", "remotecommand",
	"sendenv", "setenv", "localforward", "remoteforward", "dynamicforward", "exitonforwardfailure", "gatewayports", "controlmaster", "controlpath", "controlpersist", "visualhostkey",
}

// jump is what ProxyJump does, for the hosts on the way to keep their settings.
func jump(way, config string) string {
	way = strings.TrimPrefix(way, "ssh://")
	before, last := "", way
	if i := strings.LastIndex(way, ","); i >= 0 {
		before, last = way[:i], way[i+1:]
	}
	args := []string{"ssh"}
	if config != "" {
		args = append(args, "-F", quote(config))
	}
	if before != "" {
		args = append(args, "-J", quote(before))
	}
	// As an address of its own, that ssh divides by itself.
	return strings.ReplaceAll(strings.Join(args, " "), "%", "%%") + " -W '[%h]:%p' " + strings.ReplaceAll(quote("ssh://"+strings.TrimPrefix(last, "ssh://")), "%", "%%")
}
