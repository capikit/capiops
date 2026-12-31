package helper

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"strings"

	"github.com/capikit/capiops/internal/proto"
)

// entry is something inside an archive.
type entry struct {
	name   string
	mode   fs.FileMode // with the type
	target string      // of a link
	hard   bool        // the link is another name of the same file
	size   int64
	open   func() (io.Reader, error)
}

type archiveFile interface {
	io.ReaderAt
	io.ReadSeeker
}

// each goes through the archive once. The format comes from the content.
func (s *session) each(f archiveFile, write func(entry) error) error {
	do := func(e entry) error {
		if err := s.ctx.Err(); err != nil {
			return err
		}
		open := e.open
		e.open = func() (io.Reader, error) {
			r, err := open()
			return whileLasts{s.ctx, r}, err
		}
		return write(e)
	}
	head := make([]byte, 6)
	n, _ := f.ReadAt(head, 0)
	head = head[:n]
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	switch {
	case bytes.HasPrefix(head, []byte("PK")):
		return eachZip(f, size, do)
	case bytes.HasPrefix(head, []byte{0x1f, 0x8b}):
		r, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		return eachTar(r, do)
	case bytes.HasPrefix(head, []byte("BZh")):
		return eachTar(bzip2.NewReader(f), do)
	case bytes.HasPrefix(head, []byte{0xfd, '7', 'z', 'X', 'Z'}):
		return s.through("xz", f, do)
	case bytes.HasPrefix(head, []byte{0x28, 0xb5, 0x2f, 0xfd}):
		return s.through("zstd", f, do)
	}
	return eachTar(f, do)
}

// through opens the formats that only a program of the host knows.
func (s *session) through(program string, f io.Reader, do func(entry) error) error {
	if _, err := exec.LookPath(program); err != nil {
		return fmt.Errorf("this host does not have %s to open the archive: install it with the module package", program)
	}
	ctx, stop := context.WithCancel(s.ctx)
	defer stop()
	r, w := io.Pipe()
	defer r.Close()
	go func() { w.CloseWithError(execute(ctx, nil, f, w, io.Discard, program, "-dc")) }()
	return eachTar(r, do)
}

// whileLasts reads until the time of the step ends.
type whileLasts struct {
	ctx context.Context
	io.Reader
}

func (r whileLasts) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(p)
}

func eachTar(r io.Reader, do func(entry) error) error {
	t := tar.NewReader(r)
	for {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading the archive: %w", err)
		}
		e := entry{name: h.Name, mode: h.FileInfo().Mode(), size: h.Size, open: func() (io.Reader, error) { return t, nil }}
		switch h.Typeflag {
		case tar.TypeReg, tar.TypeDir:
		case tar.TypeSymlink:
			e.target = h.Linkname
		case tar.TypeLink:
			e.target, e.hard = h.Linkname, true
		case tar.TypeXGlobalHeader:
			continue
		default:
			return fmt.Errorf("the archive has %s, which is not a file, a directory nor a link", h.Name)
		}
		if err := do(e); err != nil {
			return err
		}
	}
}

func eachZip(f io.ReaderAt, size int64, do func(entry) error) error {
	z, err := zip.NewReader(f, size)
	if err != nil {
		return fmt.Errorf("reading the archive: %w", err)
	}
	one := func(m *zip.File) error {
		r, err := m.Open()
		if err != nil {
			return err
		}
		defer r.Close()
		e := entry{name: m.Name, mode: m.Mode(), size: int64(m.UncompressedSize64), open: func() (io.Reader, error) { return r, nil }}
		if e.mode&fs.ModeSymlink != 0 {
			target, err := io.ReadAll(io.LimitReader(r, 4096))
			if err != nil {
				return err
			}
			e.target = string(target)
		}
		return do(e)
	}
	for _, m := range z.File {
		if err := one(m); err != nil {
			return err
		}
	}
	return nil
}

func (s *session) archive(a proto.Archive) (changed bool, detail string, err error) {
	if a.Creates != "" {
		if _, err := os.Lstat(a.Creates); err == nil {
			return false, a.Creates + " already exists", nil
		}
	}
	uid, gid, err := owner(a.Attributes)
	if err != nil {
		if s.check {
			return true, err.Error(), nil
		}
		return false, "", err
	}
	var f archiveFile
	if a.Path == "" {
		file, err := s.held()
		if err != nil {
			return false, "", err
		}
		defer file.Close()
		if err := s.fetch(a.SHA256, file); err != nil {
			return false, "", err
		}
		f = file
	} else {
		file, err := os.Open(a.Path)
		if errors.Is(err, fs.ErrNotExist) && s.check {
			return true, "the archive is not there yet", nil
		}
		if err != nil {
			return false, "", err
		}
		defer file.Close()
		f = file
	}
	at, err := placeOf(a.To, true)
	if err != nil {
		return false, "", err
	}
	defer at.done(&err)
	if _, err := os.Lstat(at.path); errors.Is(err, fs.ErrNotExist) {
		if s.check {
			return true, "would unpack it", nil
		}
		if err := errors.Join(at.parents(), os.Mkdir(at.path, 0o755)); err != nil {
			return false, "", err
		}
	}
	// Nothing that is written through a Root leaves its directory, whatever the
	// names and the links of the archive say.
	root, err := os.OpenRoot(at.path)
	if err != nil {
		return false, "", err
	}
	defer root.Close()

	// The first time only looks. What is different is written in the second.
	todo := map[string]bool{}
	err = s.each(f, func(e entry) error {
		if e.name = strip(e.name, a.Strip); e.name == "" {
			return nil
		}
		if e.hard {
			e.target = strip(e.target, a.Strip)
		}
		same, err := e.same(root)
		if err == nil && same && (uid >= 0 || gid >= 0) {
			var info fs.FileInfo
			if info, err = root.Lstat(e.name); err == nil {
				u, g := ownerOf(info)
				same = (uid < 0 || u == uid) && (gid < 0 || g == gid)
			}
		}
		if !same {
			todo[e.name] = true
		}
		return err
	})
	if err != nil || len(todo) == 0 {
		return false, "", err
	}
	detail = s.did("unpacked ", "unpack ") + plural(len(todo), "item") + " that " + map[bool]string{true: "was", false: "were"}[len(todo) == 1] + " missing or different"
	if s.check {
		return true, detail, nil
	}
	modes := map[string]fs.FileMode{} // of directories, which must stay open until the end
	err = s.each(f, func(e entry) error {
		if e.name = strip(e.name, a.Strip); !todo[e.name] {
			return nil
		}
		if e.hard {
			e.target = strip(e.target, a.Strip)
		}
		if e.mode.IsDir() {
			modes[e.name] = e.mode.Perm()
		}
		if err := e.write(root); err != nil {
			return fmt.Errorf("%s: %w", e.name, err)
		}
		if uid >= 0 || gid >= 0 {
			return root.Lchown(e.name, uid, gid)
		}
		return nil
	})
	if err != nil {
		return false, "", err
	}
	for name, mode := range modes {
		if err := root.Chmod(name, mode); err != nil {
			return false, "", err
		}
	}
	return true, detail, nil
}

// held is a file without a name, which is gone when it is closed or when the
// helper ends. /var/tmp comes first because /tmp is often in memory.
func (s *session) held() (*os.File, error) {
	f, err := os.CreateTemp("/var/tmp", proto.TempPrefix)
	if err != nil {
		if f, err = os.CreateTemp(s.base, proto.TempPrefix); err != nil {
			return nil, err
		}
	}
	return f, os.Remove(f.Name())
}

// strip drops the first directories of a name, and gives "" when nothing is left.
func strip(name string, n int) string {
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	for ; n > 0 && name != ""; n-- {
		_, name, _ = strings.Cut(name, "/")
	}
	return name
}

func (e entry) same(root *os.Root) (bool, error) {
	info, err := root.Lstat(e.name)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	switch {
	case e.hard:
		other, err := root.Lstat(e.target)
		return err == nil && os.SameFile(info, other), nil
	case info.Mode().Type() != e.mode.Type():
		return false, nil
	case e.mode&fs.ModeSymlink != 0:
		now, err := root.Readlink(e.name)
		return now == e.target, err
	case info.Mode().Perm() != e.mode.Perm():
		return false, nil
	case e.mode.IsDir():
		return true, nil
	case info.Size() != e.size:
		return false, nil
	}
	now, err := root.Open(e.name)
	if err != nil {
		return false, err
	}
	defer now.Close()
	in, err := e.open()
	if err != nil {
		return false, err
	}
	return equal(now, in)
}

func equal(a, b io.Reader) (bool, error) {
	x, y := make([]byte, 64<<10), make([]byte, 64<<10)
	for {
		n, err := io.ReadFull(a, x)
		m, err2 := io.ReadFull(b, y)
		if !bytes.Equal(x[:n], y[:m]) {
			return false, nil
		}
		end := errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
		end2 := errors.Is(err2, io.EOF) || errors.Is(err2, io.ErrUnexpectedEOF)
		switch {
		case err != nil && !end:
			return false, err
		case err2 != nil && !end2:
			return false, err2
		case end || end2:
			return end && end2, nil
		}
	}
}

func (e entry) write(root *os.Root) error {
	if e.mode.IsDir() {
		if info, err := root.Stat(e.name); err == nil && !info.IsDir() {
			return errors.New("there is a file in the place of the directory")
		}
		return root.MkdirAll(e.name, 0o755)
	}
	if err := root.MkdirAll(path.Dir(e.name), 0o755); err != nil {
		return err
	}
	// Taken out and not written over: a program that is running can be replaced.
	if err := root.Remove(e.name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	switch {
	case e.hard:
		return root.Link(e.target, e.name)
	case e.mode&fs.ModeSymlink != 0:
		return root.Symlink(e.target, e.name)
	}
	in, err := e.open()
	if err != nil {
		return err
	}
	out, err := root.OpenFile(e.name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Chmod(e.mode.Perm()), out.Close())
}
