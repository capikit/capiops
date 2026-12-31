// Package backup puts the home, with its projects, in one encrypted file, and
// opens it again.
//
// The file is a .tar.gz inside an age file (https://age-encryption.org) with a
// password, so other programs can open it too, without capiops.
package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"filippo.io/age"

	"github.com/capikit/capiops/internal/files"
)

// Ext ends the name of every backup. Older ones that are in the home do not go
// inside of the new one.
const Ext = ".tar.gz.age"

// Prefix starts the folder, inside files.Private, of a backup being made or
// opened.
const Prefix = "backup-"

// top is the directory where everything is, in the file.
const top = "capiops"

// Cost is how much work each guess of the password takes, as a power of two: 18
// is about a second. Only the tests change it.
var Cost = 18

// ErrPassword is for a password that does not open the file.
var ErrPassword = errors.New("that is not the password of this backup: it is the master password that you had on that day")

// Content is what goes in a backup.
type Content struct {
	// Trees are the directories and files that go, by their place in the home. One
	// that has a place inside of another goes instead of what is there.
	Trees map[string]string
	// Databases are copies that nobody is changing, by their place in the home.
	Databases map[string]string
}

// Write puts it in w.
func Write(ctx context.Context, w io.Writer, c Content, password string) error {
	to, err := age.NewScryptRecipient(password)
	if err != nil {
		return err
	}
	to.SetWorkFactor(Cost)
	sealed, err := age.Encrypt(w, to)
	if err != nil {
		return err
	}
	zipped := gzip.NewWriter(sealed)
	out := tar.NewWriter(zipped)
	if err := c.write(ctx, out); err != nil {
		return err
	}
	return errors.Join(out.Close(), zipped.Close(), sealed.Close())
}

func (c Content) write(ctx context.Context, out *tar.Writer) error {
	for _, place := range slices.Sorted(maps.Keys(c.Trees)) {
		if err := c.tree(ctx, out, place); err != nil {
			return err
		}
	}
	for _, place := range slices.Sorted(maps.Keys(c.Databases)) {
		if err := add(out, c.Databases[place], path.Join(top, place)); err != nil {
			return err
		}
	}
	return nil
}

func (c Content) tree(ctx context.Context, out *tar.Writer, place string) error {
	from := c.Trees[place]
	return filepath.WalkDir(from, func(at string, e fs.DirEntry, err error) error {
		if err = errors.Join(err, ctx.Err()); err != nil {
			return err
		}
		rel, err := filepath.Rel(from, at)
		if err != nil {
			return err
		}
		rel = path.Join(place, filepath.ToSlash(rel))
		_, other := c.Trees[rel]
		if other = other && rel != place; other || temporary(rel) {
			if e.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		return add(out, at, path.Join(top, rel))
	})
}

// temporary is what makes no sense in another place, and the databases, which
// are copied apart.
func temporary(rel string) bool {
	if rel == ".ssh" { // of a server, whose home is the directory of the data
		return true
	}
	in, base := filepath.Split(rel)
	if filepath.Base(in) != files.Private {
		return strings.HasSuffix(base, Ext)
	}
	return base == "lock" || base == files.ServerKey || strings.HasPrefix(base, files.Database) || strings.HasPrefix(base, files.HomeDatabase) ||
		strings.HasPrefix(base, files.EditPrefix) || strings.HasPrefix(base, files.ModulePrefix) || strings.HasPrefix(base, Prefix)
}

// add does not follow links: they are kept as links.
func add(out *tar.Writer, at, name string) error {
	info, err := os.Lstat(at)
	if err != nil {
		return err
	}
	h := &tar.Header{Name: name, Mode: int64(info.Mode().Perm()), ModTime: info.ModTime()}
	switch {
	case info.IsDir():
		h.Typeflag, h.Name = tar.TypeDir, name+"/"
	case info.Mode()&fs.ModeSymlink != 0:
		h.Typeflag = tar.TypeSymlink
		if h.Linkname, err = os.Readlink(at); err != nil {
			return err
		}
	case info.Mode().IsRegular():
		f, err := os.Open(at)
		if err != nil {
			return err
		}
		defer f.Close()
		h.Typeflag, h.Size = tar.TypeReg, info.Size()
		if err := out.WriteHeader(h); err != nil {
			return err
		}
		if _, err := io.CopyN(out, f, h.Size); err != nil {
			return fmt.Errorf("%s changed while it was copied: %w", at, err)
		}
		return nil
	default:
		return nil // a socket or a device is not a file of a project
	}
	return out.WriteHeader(h)
}

// each opens a backup and gives its entries. It reads until the end, so a file
// that was cut or changed is an error.
func each(r io.Reader, password string, do func(name string, h *tar.Header, content io.Reader) error) error {
	id, err := age.NewScryptIdentity(password)
	if err != nil {
		return err
	}
	plain, err := age.Decrypt(r, id)
	var other *age.NoIdentityMatchError
	if errors.As(err, &other) {
		return ErrPassword
	}
	if err != nil {
		return fmt.Errorf("this is not a backup of capiops, or it is damaged: %w", err)
	}
	damaged := func(err error) error { return fmt.Errorf("this backup is damaged: %w", err) }
	zipped, err := gzip.NewReader(plain)
	if err != nil {
		return damaged(err)
	}
	in, found := tar.NewReader(zipped), false
	for {
		h, err := in.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return damaged(err)
		}
		first, name, _ := strings.Cut(path.Clean(h.Name), "/")
		if first != top || (name != "" && !filepath.IsLocal(name)) {
			return damaged(fmt.Errorf("the name %q", h.Name))
		}
		found = found || name == path.Join(files.Private, files.HomeDatabase)
		if name == "" {
			continue
		}
		if err := do(name, h, in); err != nil {
			return err
		}
	}
	if _, err := io.Copy(io.Discard, zipped); err != nil {
		return damaged(err)
	}
	if _, err := io.Copy(io.Discard, plain); err != nil {
		return damaged(err)
	}
	if !found {
		return damaged(errors.New("it has no database"))
	}
	return nil
}

// Check opens a backup and reads all of it, without writing anything.
func Check(r io.Reader, password string) error {
	return each(r, password, func(_ string, _ *tar.Header, content io.Reader) error {
		_, err := io.Copy(io.Discard, content)
		return err
	})
}

// Extract writes what is in a backup in dir, which has to be there and empty.
func Extract(r io.Reader, password, dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	return errors.Join(each(r, password, func(name string, h *tar.Header, content io.Reader) error {
		if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
			return err
		}
		return put(root, name, h, content)
	}), root.Close())
}

// put never leaves root, also through a link that came before in the backup.
func put(root *os.Root, name string, h *tar.Header, content io.Reader) error {
	mode := fs.FileMode(h.Mode).Perm()
	switch h.Typeflag {
	case tar.TypeDir:
		return root.MkdirAll(name, mode|0o700)
	case tar.TypeSymlink:
		return root.Symlink(h.Linkname, name)
	case tar.TypeReg:
		f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode|0o200)
		if err != nil {
			return err
		}
		_, err = io.Copy(f, content)
		return errors.Join(err, f.Close())
	}
	return fmt.Errorf("this backup has something that is not a file: %q", h.Name)
}
