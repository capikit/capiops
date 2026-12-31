package helper

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/capikit/capiops/internal/proto"
	"github.com/sourcegraph/jsonrpc2"
)

func (s *session) copy(c proto.Copy) (changed bool, detail string, err error) {
	if len(c.Needs) > 0 && !s.check && !slices.ContainsFunc(c.Needs, installed) {
		return false, "", fmt.Errorf("this host does not have %s: install it with the module package", c.Needs[0])
	}
	at, err := placeOf(c.To, true) // written through a link, instead of replacing it
	if err != nil {
		return false, "", err
	}
	defer at.done(&err)
	uid, gid, err := owner(c.Attributes)
	if err != nil && s.check {
		// An earlier step may be the one that creates it.
		return true, err.Error(), nil
	}
	if err != nil {
		return false, "", err
	}

	mode, sum := fs.FileMode(0o644), ""
	info, err := os.Lstat(at.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return false, "", err
	case !info.Mode().IsRegular():
		return false, "", fmt.Errorf("%s is not a regular file", at.real)
	default:
		mode = info.Mode().Perm()
		st := info.Sys().(*syscall.Stat_t)
		if uid < 0 {
			uid = int(st.Uid)
		}
		if gid < 0 {
			gid = int(st.Gid)
		}
		if sum, err = digest(s.ctx, at.path); err != nil {
			return false, "", err
		}
	}
	if c.Mode != 0 {
		mode = fs.FileMode(c.Mode)
	}

	var what []string
	if info == nil {
		what = append(what, s.created())
	} else {
		st := info.Sys().(*syscall.Stat_t)
		if sum != c.SHA256 {
			what = append(what, s.replaced())
		}
		if info.Mode().Perm() != mode {
			what = append(what, fmt.Sprintf("mode %04o → %04o", info.Mode().Perm(), mode))
		}
		if int(st.Uid) != uid || int(st.Gid) != gid {
			what = append(what, s.reowned())
		}
	}
	if len(what) == 0 {
		return false, "", nil
	}
	detail = strings.Join(what, ", ")
	if s.check {
		return true, detail, nil
	}

	if sum == c.SHA256 {
		return true, detail, setAttributes(at.path, uid, gid, mode)
	}
	if err := at.parents(); err != nil {
		return false, "", err
	}
	return true, detail, replaceWith(at.path, func(w io.Writer) error { return s.fetch(c.SHA256, w) }, mode, uid, gid)
}

func replace(to string, content []byte, mode fs.FileMode, uid, gid int) error {
	return replaceWith(to, func(w io.Writer) error { _, err := w.Write(content); return err }, mode, uid, gid)
}

// replaceWith swaps the file in one move, so nobody ever reads half of it.
func replaceWith(to string, write func(io.Writer) error, mode fs.FileMode, uid, gid int) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(to), ".capiops-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if err = write(tmp); err != nil {
		return err
	}
	if uid >= 0 || gid >= 0 {
		if err = tmp.Chown(uid, gid); err != nil {
			return err
		}
	}
	if err = tmp.Chmod(mode); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), to)
}

// ahead is how many pieces are asked for before the first of them arrives, so
// that a distant host does not wait for each one.
const ahead = 4

// fetch writes a file of the controller, one piece at a time. What was written
// is good only when there is no error.
func (s *session) fetch(sum string, to io.Writer) error {
	ask := func(from int64) (jsonrpc2.Waiter, error) {
		return s.conn.DispatchCall(s.ctx, proto.MethodFile, proto.FileRequest{SHA256: sum, From: from})
	}
	h := sha256.New()
	size, done := int64(-1), int64(0)
	next := int64(0) // the one to ask for
	var asked []jsonrpc2.Waiter
	for size < 0 || done < size {
		for len(asked) == 0 || size > 0 && len(asked) < ahead && next < size {
			w, err := ask(next)
			if err != nil {
				return fmt.Errorf("the file did not arrive: %w", err)
			}
			asked, next = append(asked, w), next+proto.Piece
		}
		var f proto.File
		if err := asked[0].Wait(s.ctx, &f); err != nil {
			return fmt.Errorf("the file did not arrive: %w", err)
		}
		asked = asked[1:]
		if size < 0 {
			size = f.Size
		}
		if f.Size != size || int64(len(f.Content)) != min(size-done, proto.Piece) {
			return errors.New("the file that arrived is not the expected one")
		}
		h.Write(f.Content)
		if _, err := to.Write(f.Content); err != nil {
			return err
		}
		done += int64(len(f.Content))
	}
	if hex.EncodeToString(h.Sum(nil)) != sum {
		return errors.New("the file that arrived is not the expected one")
	}
	s.trace.add("received a file from your computer: %d bytes, sha256 %s", size, sum[:12])
	return nil
}

func digest(ctx context.Context, path string) (string, error) {
	f, err := openHere(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, whileLasts{ctx, f}); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// owner returns -1 for what the step does not set.
func owner(c proto.Attributes) (uid, gid int, err error) {
	uid, gid = -1, -1
	if c.Owner != "" {
		if uid, err = strconv.Atoi(c.Owner); err != nil {
			u, err := user.Lookup(c.Owner)
			if err != nil {
				return 0, 0, fmt.Errorf("user %q does not exist on the host", c.Owner)
			}
			uid, _ = strconv.Atoi(u.Uid)
		}
	}
	if c.Group != "" {
		if gid, err = strconv.Atoi(c.Group); err != nil {
			g, err := user.LookupGroup(c.Group)
			if err != nil {
				return 0, 0, fmt.Errorf("group %q does not exist on the host", c.Group)
			}
			gid, _ = strconv.Atoi(g.Gid)
		}
	}
	return uid, gid, nil
}

func ownerOf(info fs.FileInfo) (uid, gid int) {
	st := info.Sys().(*syscall.Stat_t)
	return int(st.Uid), int(st.Gid)
}

// installed also looks where the programs of root are, which can be out of the PATH.
func installed(program string) bool {
	_, err := exec.LookPath(program)
	_, err2 := os.Stat(filepath.Join("/usr/sbin", program))
	return err == nil || err2 == nil
}
