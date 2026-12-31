// Package remote opens a server and leaves the helper running at the other end.
package remote

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/capikit/capiops/internal/bundle"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/proto"
)

// places are the directories where the helper can be, in order.
var places = `/tmp /var/tmp "$home"`

// bootstrap says what the server is and starts the helper. It is kept there, for
// the next execution: only the first one sends it, and a new version. It has to
// be the one that this computer says, by its SHA-256, in a directory that nobody
// else can change: of who runs it, closed, and in a place where another user
// cannot put a different one with the same name. When any of this fails, the
// helper comes, is used and is deleted. A directory where programs cannot run
// (noexec) is left for the next one.
//
// With sudo, all of this is done by root, so a user never touches what root runs.
func bootstrap() string {
	return `umask 077
echo "` + proto.Hello + ` $(uname -s) $(uname -m) $(id -u)"
read -r size sum keep || exit 1
me=$(id -u)
home=$HOME
[ "$me" = 0 ] && home=/root
p=
trap 'rm -rf "$p"' EXIT
same() { [ "$(sha256sum 2>/dev/null <"$1")" = "$sum  -" ]; }
mine() {
  [ -d "$1" ] && [ ! -L "$1" ] && [ -O "$1" ] && { [ -k "${1%/*}" ] || [ "${1%/*}" = "$home" ]; } && chmod 700 "$1"
}
for t in ` + places + `; do
  d=$t/` + proto.KeepPrefix + `$me
  mine "$d" 2>/dev/null || continue
  [ "$keep" = 1 ] || { rm -rf "$d"; continue; }
  f=$d/$sum
  [ -f "$f" ] && [ ! -L "$f" ] && [ -O "$f" ] && same "$f" && "$f" probe </dev/null 2>/dev/null || continue
  touch "$f"
  "$f"
  exit
done
echo "` + proto.Send + `"
ok=
for t in ` + places + `; do
  d=$(mktemp -d "$t/` + proto.TempPrefix + `XXXXXXXX" 2>/dev/null) || continue
  if [ -z "$p" ]; then head -c "$size" >"$d/helper"; else cp "$p/helper" "$d/helper"; rm -rf "$p"; fi
  p=$d
  chmod 700 "$p/helper"
  if "$p/helper" probe </dev/null 2>/dev/null; then ok=1; break; fi
done
[ -n "$ok" ] || { echo "no directory on this host allows running programs" >&2; exit 1; }
if [ "$keep" = 1 ] && same "$p/helper"; then
  d=$t/` + proto.KeepPrefix + `$me
  mkdir "$d" 2>/dev/null
  if mine "$d" 2>/dev/null && mv -f "$p/helper" "$d/$sum" 2>/dev/null; then
    rm -rf "$p"
    p=
    # The ones of other versions, unless somebody still uses them.
    find "$d" -type f ! -name "$sum" -mtime +0 -exec rm -f {} + 2>/dev/null
    "$d/$sum"
    exit
  fi
fi
"$p/helper"
`
}

type Options struct {
	Keep         bool // leave the helper there for the next execution
	Share        Share
	Sudo         bool
	SudoPassword string
	Password     string // of the user, when the server takes no key
	KeyPassword  string
	SSHConfig    string
	KnownHosts   string                           // one more file with servers to trust, when it exists
	Trace        func(format string, args ...any) // tells how it went; nil is nobody
	// Command opens the server. Nil is the ssh program of this computer.
	Command func(ctx context.Context, h *project.Host, script string) *exec.Cmd
	// Dir is where the steps start when the host is this computer.
	Dir string
}

// here starts the same helper without ssh.
func here(dir string) func(context.Context, *project.Host, string) *exec.Cmd {
	return func(ctx context.Context, _ *project.Host, script string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, "sh", "-c", script)
		cmd.Dir = dir
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "CAPIOPS_") { // the master password can be there
				cmd.Env = append(cmd.Env, kv)
			}
		}
		// Ctrl+C is for capiops, which tells the helper to stop.
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		return cmd
	}
}

type Conn struct {
	io.Reader
	io.WriteCloser
	cmd  *exec.Cmd
	errs *stderr
}

// Open connects and returns when the helper is ready for a plan. A connection
// that an earlier execution left open is used, and when it does not answer
// anymore, like after a reboot, a new one is made.
func Open(ctx context.Context, h *project.Host, o Options) (*Conn, error) {
	if h.Here && o.Command == nil {
		o.Command = here(o.Dir)
	}
	if o.Command != nil {
		return start(ctx, h, o, "", false)
	}
	socket := o.Share.socket(ctx, h, o)
	if socket == "" || !isOpen(socket) {
		return start(ctx, h, o, socket, false)
	}
	c, err := start(ctx, h, o, socket, true)
	if errors.Is(err, errSilent) && ctx.Err() == nil {
		if o.Trace != nil {
			o.Trace("the open connection does not answer anymore: making another")
		}
		leave(ctx, socket, "stop")
		return start(ctx, h, o, socket, false)
	}
	return c, err
}

// slow is how long a host has to let us in and to start a shell. It is a lot, for
// one that is very busy, but without an end one that hangs there would hold its
// execution forever.
var slow = 2 * time.Minute

// errSilent is for an open connection that died.
var errSilent = errors.New("the open connection did not answer")

func start(ctx context.Context, h *project.Host, o Options, socket string, open bool) (*Conn, error) {
	script := bootstrap()
	if o.Sudo {
		sudo := "sudo -n"
		if o.SudoPassword != "" {
			sudo = "sudo -S -p '" + proto.SudoPrompt + "'"
		}
		script = `s=` + quote(script) + `
if [ "$(id -u)" = 0 ]; then sh -c "$s"; else ` + sudo + ` sh -c "$s"; fi`
	}
	script = "echo " + proto.Open + "\n" + script
	command := o.Command
	if command == nil {
		command = func(ctx context.Context, h *project.Host, script string) *exec.Cmd {
			return sshCommand(ctx, h, script, o, socket)
		}
	}
	cmd := command(ctx, h, script)
	trace := o.Trace
	if trace == nil {
		trace = func(string, ...any) {}
	}
	// The last one is the script that receives the helper.
	trace("$ %s '…'", strings.Join(cmd.Args[:max(len(cmd.Args)-1, 1)], " "))
	since := time.Now()
	lap := func() time.Duration {
		took := time.Since(since).Round(time.Millisecond)
		since = time.Now()
		return took
	}
	cmd.WaitDelay = 3 * time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	errs := &stderr{password: o.SudoPassword, in: in, stop: func() { _ = in.Close() }}
	cmd.Stderr = errs
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	r := bufio.NewReader(out)
	c := &Conn{Reader: r, WriteCloser: in, cmd: cmd, errs: errs}

	fail := func(err error) (*Conn, error) {
		_ = c.Close()
		if raw := errs.raw(); raw != "" {
			trace("ssh said: %s", raw)
		}
		if said := errs.explain(); said != "" {
			err = errors.New(said)
		}
		return nil, err
	}
	if open {
		timer := time.AfterFunc(patience, func() { _ = cmd.Process.Kill() })
		_, err := waitFor(r, proto.Open)
		timer.Stop()
		if err != nil {
			_ = c.Close()
			return nil, errSilent
		}
	}
	timer := time.AfterFunc(slow, func() { _ = cmd.Process.Kill() })
	line, err := waitFor(r, proto.Hello)
	if !timer.Stop() {
		_ = c.Close()
		if socket != "" { // ssh would wait for that shell, also after this program let it go
			leave(ctx, socket, "exit")
		}
		return nil, errors.New("the host let us in, but its shell did not answer in time")
	}
	if err != nil {
		return fail(errors.New("could not connect"))
	}
	hello := strings.Fields(line)[1:]
	if len(hello) != 3 {
		return fail(errors.New("unexpected answer from the host"))
	}
	how := "connected"
	if open {
		how = "used the open connection"
	}
	trace("%s in %s: %s %s, user %s", how, lap(), hello[0], hello[1], hello[2])
	helper, err := bundle.Helper(hello[0], hello[1])
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	keep := "0"
	if o.Keep {
		keep = "1"
	}
	if _, err := fmt.Fprintf(in, "%d %x %s\n", len(helper), sha256.Sum256(helper), keep); err != nil {
		return fail(err)
	}
	next, err := waitFor(r, proto.Send, proto.Ready)
	if err != nil {
		return fail(errors.New("the helper did not start"))
	}
	if next == proto.Ready {
		trace("the helper was there already, and it started in %s", lap())
		return c, nil
	}
	if _, err := in.Write(helper); err != nil {
		return fail(err)
	}
	if _, err := waitFor(r, proto.Ready); err != nil {
		return fail(errors.New("the helper did not start"))
	}
	left := "It is deleted at the end"
	if o.Keep {
		left = "It stays there for the next time, when there is a safe place for it"
	}
	trace("sent the helper, %.1f MB, and it started in %s. %s", float64(len(helper))/1e6, lap(), left)
	return c, nil
}

// Close ends the connection. The helper stops when its input ends.
func (c *Conn) Close() error {
	_ = c.WriteCloser.Close()
	err := c.cmd.Wait()
	if errors.Is(err, exec.ErrWaitDelay) {
		// It ended well. An old ssh keeps stderr open in a connection that stays.
		return nil
	}
	return err
}

// Stderr is what the server or ssh complained about.
func (c *Conn) Stderr() string { return c.errs.explain() }

// waitFor skips what login scripts print before the line that matters.
func waitFor(r *bufio.Reader, marks ...string) (string, error) {
	for range 1000 {
		line, err := r.ReadString('\n')
		line = strings.TrimSpace(line)
		for _, mark := range marks {
			if line == mark || strings.HasPrefix(line, mark+" ") {
				return line, nil
			}
		}
		if err != nil {
			return "", err
		}
	}
	return "", errors.New("the host wrote too much before answering")
}

// access are the options of ssh that say how to get into a host.
func access(h *project.Host, o Options) (args []string) {
	if o.SSHConfig != "" {
		args = append(args, "-F", o.SSHConfig)
	}
	if _, err := os.Stat(o.KnownHosts); o.KnownHosts != "" && err == nil {
		args = append(args, "-o", `GlobalKnownHostsFile=/etc/ssh/ssh_known_hosts /etc/ssh/ssh_known_hosts2 "`+o.KnownHosts+`"`)
	}
	if h.Port != 0 {
		args = append(args, "-p", strconv.Itoa(h.Port))
	}
	if h.User != "" {
		args = append(args, "-l", h.User)
	}
	if h.Key != "" {
		key := h.Key
		if rest, ok := strings.CutPrefix(key, "~/"); ok {
			if home, err := os.UserHomeDir(); err == nil {
				key = filepath.Join(home, rest)
			}
		}
		args = append(args, "-i", key)
	}
	return args
}

// Terminal is the ssh command for a person: what it asks and is not in the
// vault, like whether a new host is the right one, the person answers. more
// goes to ssh as it is: a command, or options like -L.
func Terminal(ctx context.Context, h *project.Host, o Options, more []string) (args, env []string) {
	args = access(h, o)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "CAPIOPS_") {
			env = append(env, kv)
		}
	}
	if o.Password != "" || o.KeyPassword != "" {
		env = append(append(env, askpassEnv(ctx, args, h.Address, o)...), envPerson+"=1")
		args = append(args, "-o", "NumberOfPasswordPrompts=1")
	}
	args = append(args, "-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=15", h.Address)
	return append(append([]string{"ssh"}, args...), more...), env
}

// Shell is Terminal for who is not in front of this computer, in a window of a
// browser. Nothing that they type is for ssh itself, that would do it here, and
// a host that nobody confirmed is refused.
func Shell(ctx context.Context, h *project.Host, o Options) *exec.Cmd {
	args, env := Terminal(ctx, h, o, []string{"-tt", "-e", "none", "-o", "StrictHostKeyChecking=yes", "-o", "ClearAllForwardings=yes", "-o", "PermitLocalCommand=no"})
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Env = append(env, "TERM=xterm-256color")
	return cmd
}

func sshCommand(ctx context.Context, h *project.Host, script string, o Options, socket string) *exec.Cmd {
	args := access(h, o)
	if socket != "" {
		args = append(args, shareArgs(socket, o.Share.Seconds)...)
	}
	var env []string
	if o.Password == "" && o.KeyPassword == "" {
		args = append(args, "-o", "BatchMode=yes")
	} else {
		env = askpassEnv(ctx, args, h.Address, o)
		// Nobody is there to confirm an unknown server: refuse it, as BatchMode does.
		args = append(args, "-o", "StrictHostKeyChecking=yes", "-o", "NumberOfPasswordPrompts=1")
	}
	args = append(args, "-T", "-o", "ConnectTimeout=10", "-o", "Compression=yes", "-o", "ServerAliveInterval=15")
	// sh -c, because the login shell there can be another one.
	args = append(args, "--", h.Address, "sh -c "+quote(script))
	cmd := exec.CommandContext(ctx, "ssh", args...)
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	return cmd
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// stderr keeps what was said and answers sudo when it asks for the password.
type stderr struct {
	mu       sync.Mutex
	buf      bytes.Buffer
	password string
	in       io.Writer
	stop     func()
	asked    int
}

func (e *stderr) Write(p []byte) (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.buf.Len() < 64<<10 {
		e.buf.Write(p)
	}
	for asked := strings.Count(e.buf.String(), proto.SudoPrompt); e.asked < asked; {
		e.asked++
		if e.asked > 1 {
			e.stop() // asking again means the password was wrong
			break
		}
		_, _ = io.WriteString(e.in, e.password+"\n")
	}
	return len(p), nil
}

// raw is everything that was said.
func (e *stderr) raw() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return strings.TrimSpace(strings.ReplaceAll(e.buf.String(), proto.SudoPrompt, ""))
}

func (e *stderr) explain() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	text := strings.TrimSpace(strings.ReplaceAll(e.buf.String(), proto.SudoPrompt, ""))
	has := func(s string) bool { return strings.Contains(text, s) }
	switch {
	case e.asked > 1:
		return "the sudo password was not accepted"
	case has("a password is required") || has("interactive authentication is required"):
		return "sudo on this host asks for a password: run again with --ask-sudo"
	case has("Host key verification failed"):
		return "this host is not known yet, or its identity changed: see it with `cops host trust NAME`"
	case has("Permission denied (") || has("Permission denied, please"):
		return "the host did not accept your SSH key or password"
	case has("Could not resolve hostname"):
		return "address not found"
	case has("Connection refused"):
		return "the host refused the connection on this port"
	case has("timed out"):
		return "the host did not answer in time"
	}
	if lines := strings.Split(text, "\n"); len(lines) > 5 {
		text = strings.Join(lines[len(lines)-5:], "\n")
	}
	return text
}

// Wait is Close for a run that already ended.
func (c *Conn) Wait() error {
	if err := c.Close(); err != nil {
		return fmt.Errorf("the connection ended badly: %w", err)
	}
	return nil
}
