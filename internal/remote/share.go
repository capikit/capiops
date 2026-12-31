package remote

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/capikit/capiops/internal/project"
)

// Share lets the next execution use the connection of this one, that ssh leaves
// open for a while (its ControlMaster).
type Share struct {
	Seconds int    // how long it stays open with nobody using it; 0 is no sharing
	Dir     string // where its sockets are. Who can open them gets in the host
	Scope   string // connections of different ones are never shared, like of two projects
}

// patience is how long an open connection has to answer before another is made.
const patience = 10 * time.Second

// socket is the one of a host, or empty when it cannot be shared. It depends on
// everything that says who gets in and how: with another user, key or password
// of the vault, or after one of them was replaced, it is another connection.
func (s Share) socket(ctx context.Context, h *project.Host, o Options) string {
	if s.Seconds <= 0 || s.Dir == "" {
		return ""
	}
	args := access(h, o)
	if !o.Only && ownSharing(ctx, args, h.Address) { // of a credential, capiops decides
		return ""
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return ""
	}
	info, err := os.Lstat(s.Dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0o077 != 0 {
		return ""
	}
	if st, ok := info.Sys().(*syscall.Stat_t); !ok || int(st.Uid) != os.Geteuid() {
		return ""
	}
	// ssh gives up when it cannot make the socket, so see that before: the name
	// may be too long, or the disk may not take one. This name is as long as the
	// one that ssh uses while it makes its own.
	try := filepath.Join(s.Dir, "try-"+rand.Text()+rand.Text()[:20])
	l, err := net.Listen("unix", try)
	if err != nil {
		return ""
	}
	_ = l.Close()
	who := []string{s.Scope, h.Name, h.Address, string(h.Access.Credential), o.Revision}
	for _, ref := range []project.SecretRef{h.Access.Password, h.Access.KeyPassword} {
		now := ""
		if ref != "" && o.Revise != nil {
			now = o.Revise(string(ref))
		}
		who = append(who, string(ref), now)
	}
	return filepath.Join(s.Dir, fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%q", append(who, args...))))[:32])
}

// ownSharing says whether ~/.ssh/config already shares the connections of this
// host: then it decides.
func ownSharing(ctx context.Context, args []string, address string) bool {
	lines, err := settings(ctx, args, address)
	if err != nil {
		return true // ssh says what is wrong when it connects
	}
	for _, line := range lines {
		if v, ok := strings.CutPrefix(line, "controlpath "); ok && strings.TrimSpace(v) != "none" {
			return true
		}
	}
	return false
}

func shareArgs(socket string, seconds int) []string {
	return []string{
		"-o", "ControlMaster=auto", "-o", "ControlPath=" + strings.ReplaceAll(socket, "%", "%%"),
		"-o", fmt.Sprintf("ControlPersist=%d", seconds),
	}
}

// unshared makes ssh open its own connection, and leave none.
var unshared = []string{"-o", "ControlMaster=no", "-o", "ControlPath=none"}

func isOpen(socket string) bool {
	info, err := os.Lstat(socket)
	return err == nil && info.Mode()&fs.ModeSocket != 0
}

// leave stops using a shared connection that does not answer. With stop, whoever
// is still in it goes on, and with exit it ends for all.
func leave(ctx context.Context, socket, how string) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_ = exec.CommandContext(ctx, "ssh", "-O", how, "-o", "ControlPath="+strings.ReplaceAll(socket, "%", "%%"), "--", "host").Run()
	_ = os.Remove(socket) // when it is of a program that is gone
}
