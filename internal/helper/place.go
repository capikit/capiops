package helper

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// place is a path that is about to be changed, with its directory held open.
// Somebody of the host who can write in one of the directories of the path
// cannot send root to another file, not even by changing a directory for a link
// in the middle of the work.
type place struct {
	real string // without links
	path string // the same, through the directory that is open
	dir  *os.File
}

// placeOf follows the links of a path. The last part is followed only if asked:
// who removes a link removes the link, and not what it points to.
func placeOf(name string, follow bool) (*place, error) {
	real, err := resolve(name, follow, os.Geteuid() == 0)
	if err != nil {
		return nil, err
	}
	p := &place{real: real, path: real}
	if err := p.open(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return p, nil
}

// resolve is like filepath.EvalSymlinks, but the end may not exist yet, and
// root only follows a link that root made.
func resolve(name string, follow, root bool) (string, error) {
	parts := func(s string) []string {
		return strings.FieldsFunc(s, func(r rune) bool { return r == '/' })
	}
	at, todo := "/", parts(filepath.Clean(name))
	for links := 0; len(todo) > 0; {
		next := filepath.Join(at, todo[0])
		todo = todo[1:]
		if len(todo) == 0 && !follow {
			return next, nil
		}
		info, err := os.Lstat(next)
		if errors.Is(err, fs.ErrNotExist) {
			return filepath.Join(append([]string{next}, todo...)...), nil
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&fs.ModeSymlink == 0 {
			at = next
			continue
		}
		if links++; links > 40 {
			return "", fmt.Errorf("%s: too many links", name)
		}
		if uid, _ := ownerOf(info); root && uid != 0 {
			return "", fmt.Errorf("%s is a link that does not belong to root, and it could send root to any other file: use the path it points to, or do the step without sudo", next)
		}
		target, err := os.Readlink(next)
		if err != nil {
			return "", err
		}
		if filepath.IsAbs(target) {
			at = "/"
		}
		todo = append(parts(target), todo...)
	}
	return at, nil
}

// open holds the directory, going down one by one without following any link.
func (p *place) open() error {
	if p.dir != nil {
		return nil
	}
	const flags = unix.O_PATH | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC
	dir := filepath.Dir(p.real)
	fd, err := unix.Open("/", flags, 0)
	if err != nil {
		return err
	}
	for _, name := range strings.FieldsFunc(dir, func(r rune) bool { return r == '/' }) {
		next, err := unix.Openat(fd, name, flags, 0)
		_ = unix.Close(fd)
		if err != nil {
			return &fs.PathError{Op: "open", Path: dir, Err: err}
		}
		fd = next
	}
	base := filepath.Base(p.real)
	if p.real == "/" {
		base = "."
	}
	p.dir = os.NewFile(uintptr(fd), dir)
	p.path = fmt.Sprintf("/proc/self/fd/%d/%s", fd, base)
	return nil
}

// parents makes the directories that are missing on the way.
func (p *place) parents() error {
	if p.dir == nil {
		if err := os.MkdirAll(filepath.Dir(p.real), 0o755); err != nil {
			return err
		}
	}
	return p.open()
}

// done lets the directory go, and puts the names that people know in an error.
func (p *place) done(err *error) {
	if p.dir == nil {
		return
	}
	_ = p.dir.Close()
	if held := filepath.Dir(p.path); *err != nil && strings.Contains((*err).Error(), held) {
		dir := strings.TrimSuffix(filepath.Dir(p.real), "/")
		*err = &placeError{strings.ReplaceAll(strings.ReplaceAll((*err).Error(), held+"/", dir+"/"), held, dir), *err}
	}
}

type placeError struct {
	text string
	err  error
}

func (e *placeError) Error() string { return e.text }
func (e *placeError) Unwrap() error { return e.err }

// setAttributes changes exactly what is there now, and never what a link points to.
func setAttributes(path string, uid, gid int, mode fs.FileMode) error {
	fd, err := unix.Open(path, unix.O_PATH|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return &fs.PathError{Op: "open", Path: path, Err: err}
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("%s became a link", path)
	}
	if uid >= 0 || gid >= 0 {
		if err := unix.Fchownat(fd, "", uid, gid, unix.AT_EMPTY_PATH); err != nil {
			return &fs.PathError{Op: "chown", Path: path, Err: err}
		}
	}
	return os.Chmod(fmt.Sprintf("/proc/self/fd/%d", fd), mode)
}

// openHere opens a file to read, but not through a link.
func openHere(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
}
