package official

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/capikit/capiops/internal/project"
)

// What a module can have. An archive is of somebody who can be anyone.
const (
	mostFiles   = 1000
	mostInside  = 128 << 20
	mostName    = 200
	moduleFile  = "module.yaml"
	badContents = "this is not the archive of a module: "
)

// Module is what an archive has inside, with nothing written yet.
type Module struct {
	project.Module
	Files  []File
	SHA256 string // of the archive
}

// File is one of a module.
type File struct {
	Name    string // from the directory of the module, with /
	Program bool   // it can run
	Content []byte
}

// Open reads a .tar.gz or a .zip, with the module in it or in its only directory.
// It takes files and directories, and nothing that could write outside, take the
// place of something or get more power: links, devices, two names that are the
// same in some system, setuid.
func Open(archive []byte) (*Module, error) {
	if len(archive) > MostArchive {
		return nil, fmt.Errorf(badContents+"it is larger than %d MB", MostArchive>>20)
	}
	in := &inside{paths: map[string]entry{}}
	var err error
	switch {
	case bytes.HasPrefix(archive, []byte("PK\x03\x04")):
		err = in.zip(archive)
	case bytes.HasPrefix(archive, []byte{0x1f, 0x8b}):
		err = in.tar(archive)
	default:
		err = errors.New("it has to be a .tar.gz or a .zip")
	}
	if err != nil {
		return nil, fmt.Errorf(badContents+"%w", err)
	}
	m := &Module{Files: in.lifted()}
	i := slices.IndexFunc(m.Files, func(f File) bool { return f.Name == moduleFile })
	if i < 0 {
		return nil, errors.New(badContents + "it has no module.yaml, at its start or in its only directory")
	}
	read, err := project.ReadModule(m.Files[i].Content)
	if err != nil {
		return nil, errors.New(project.Plain(err.Error()))
	}
	m.Module = *read
	if !slices.ContainsFunc(m.Files, func(f File) bool { return m.Runs(f.Name) }) {
		return nil, fmt.Errorf(badContents+"it does not have %q, the program of its module.yaml", m.Run)
	}
	for i, f := range m.Files {
		m.Files[i].Program = f.Program || m.Runs(f.Name)
	}
	sum := sha256.Sum256(archive)
	m.SHA256 = hex.EncodeToString(sum[:])
	return m, nil
}

type entry struct {
	exact string
	file  bool
}

type inside struct {
	files []File
	paths map[string]entry // by the name in lowercase, also of the directories
	count int
	size  int64
}

// add checks one thing of an archive. A directory only has its name checked: it
// exists because of what is in it.
func (in *inside) add(name string, mode fs.FileMode, r io.Reader) error {
	if in.count++; in.count > mostFiles {
		return fmt.Errorf("it has more than %d files", mostFiles)
	}
	shown := project.Plain(name)
	clean := path.Clean(strings.TrimSuffix(strings.TrimPrefix(name, "./"), "/"))
	switch {
	case mode&^(fs.ModePerm|fs.ModeDir|fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky) != 0:
		return fmt.Errorf("%q is not a file nor a directory", shown)
	case mode&(fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky) != 0:
		return fmt.Errorf("%q asks for special permissions (setuid)", shown)
	case mode.IsDir() && clean == ".":
		return nil
	case shown != name || !utf8.ValidString(name) || strings.Contains(name, `\`) || len(name) > mostName:
		return fmt.Errorf("the name %q is not a good one", shown)
	case !filepath.IsLocal(clean) || clean == "." || clean != strings.TrimSuffix(strings.TrimPrefix(name, "./"), "/"):
		return fmt.Errorf("the name %q leads to outside of the module", shown)
	}
	for at := clean; at != "."; at = path.Dir(at) {
		me := entry{exact: at, file: at == clean && !mode.IsDir()}
		old, ok := in.paths[strings.ToLower(at)]
		if ok && (old != me || me.file) {
			return fmt.Errorf("it has %q twice, or with a name that differs only in upper and lower case", shown)
		}
		in.paths[strings.ToLower(at)] = me
	}
	if mode.IsDir() {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(r, mostInside-in.size+1))
	if err != nil {
		return err
	}
	if in.size += int64(len(b)); in.size > mostInside {
		return fmt.Errorf("it has more than %d MB inside", mostInside>>20)
	}
	in.files = append(in.files, File{Name: clean, Program: mode&0o111 != 0, Content: b})
	return nil
}

func (in *inside) tar(archive []byte) error {
	z, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return err
	}
	// The names, and what is skipped, count too.
	t := tar.NewReader(io.LimitReader(z, mostInside+mostFiles*4096))
	for {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		mode := h.FileInfo().Mode()
		switch h.Typeflag {
		case tar.TypeXGlobalHeader: // the one that `git archive` writes
			continue
		case tar.TypeReg, tar.TypeDir:
		default:
			mode |= fs.ModeIrregular
		}
		if err := in.add(h.Name, mode, t); err != nil {
			return err
		}
	}
}

func (in *inside) zip(archive []byte) error {
	z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			return err
		}
		mode := f.Mode()
		if strings.HasSuffix(f.Name, "/") {
			mode |= fs.ModeDir
		}
		if err := errors.Join(in.add(f.Name, mode, r), r.Close()); err != nil {
			return err
		}
	}
	return nil
}

// lifted takes out the directory that is around everything.
func (in *inside) lifted() []File {
	top := ""
	for _, f := range in.files {
		dir, _, ok := strings.Cut(f.Name, "/")
		if !ok || top != "" && dir != top {
			return in.files
		}
		top = dir
	}
	for i := range in.files {
		in.files[i].Name = strings.TrimPrefix(in.files[i].Name, top+"/")
	}
	return in.files
}

// Pack makes an archive that only depends on what is in it: no dates, no owners,
// always in the same order.
func Pack(dir string, files []File) ([]byte, error) {
	files = slices.SortedFunc(slices.Values(files), func(a, b File) int { return cmp.Compare(a.Name, b.Name) })
	var out bytes.Buffer
	z, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	t := tar.NewWriter(z)
	for _, f := range files {
		mode := int64(0o644)
		if f.Program {
			mode = 0o755
		}
		h := &tar.Header{Typeflag: tar.TypeReg, Name: path.Join(dir, f.Name), Mode: mode, Size: int64(len(f.Content)), ModTime: time.Unix(0, 0), Format: tar.FormatUSTAR}
		if err := t.WriteHeader(h); err != nil {
			return nil, err
		}
		if _, err := t.Write(f.Content); err != nil {
			return nil, err
		}
	}
	err = errors.Join(t.Close(), z.Close())
	return out.Bytes(), err
}

// Mark is the fingerprint of the files of a module, by their names and contents.
func Mark(files []File) string {
	files = slices.SortedFunc(slices.Values(files), func(a, b File) int { return cmp.Compare(a.Name, b.Name) })
	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%q %x\n", f.Name, sha256.Sum256(f.Content))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ReadDir has the files of a directory. What is not a file, like a link, counts
// with its name, and nothing is followed.
func ReadDir(in fs.FS) (out []File, err error) {
	err = fs.WalkDir(in, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f := File{Name: name}
		if d.Type().IsRegular() {
			f.Content, err = fs.ReadFile(in, name)
		} else {
			f.Name += " (" + d.Type().String() + ")"
		}
		out = append(out, f)
		return err
	})
	return out, err
}
