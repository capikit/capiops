// Package official has the modules of capiops that are not inside of the
// program: they are in modules/ of its repository, and are downloaded only when
// somebody asks for one.
//
// One signed list has all of them, with the SHA-256 of the archive of each one,
// so a new module does not need a new version of capiops. The signature is made
// outside of GitHub, with the key of the releases, and nothing of the list is
// read before it is checked.
package official

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"aead.dev/minisign"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/update"
)

const (
	// MostArchive is what the archive of one module can have.
	MostArchive = 48 << 20

	// Tag is the release of GitHub with the list, and nothing else that is new.
	// The archives are in others, called Tag and a number: a new one only starts
	// when the last is full (GitHub takes 1000 files in each). All of them are
	// pre-releases, so none is ever the latest, and their names are not versions:
	// `cops update` and the installer do not see them.
	Tag = "modules"
	// ListFile is the list and its signature, together: they are never seen one
	// without the other while a new one is sent.
	ListFile = "modules.json"
	// Everything is one file with the list and all the archives, for a place
	// with no internet.
	Everything = "capiops-modules.tar.gz"

	mostList = 4 << 20
	mostAll  = 2 << 30 // of Everything, open
)

var (
	// ErrOffline is when the list or an archive could not be downloaded.
	ErrOffline = errors.New("the official modules could not be reached")
	// ErrUntrusted is for what the key of capiops did not sign, or is not what
	// it signed.
	ErrUntrusted = errors.New("nothing was changed")
	// ErrNoPackage is for a file that does not start as Everything does.
	ErrNoPackage = errors.New("this file is not the one with the official modules, " + Everything)
)

func untrusted(format string, args ...any) error {
	return fmt.Errorf("%s, so %w", fmt.Sprintf(format, args...), ErrUntrusted)
}

// List is what was signed. Made is also its version: a newer one comes after.
type List struct {
	Made    time.Time `json:"made"`
	Modules []Listed  `json:"modules"`
}

// Listed is an official module, with all the versions that it had, the newest
// first. An archive is never replaced, and an old one can always be asked for.
type Listed struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Versions    []Version `json:"versions"`
}

type Version struct {
	Version string `json:"version"`
	Needs   string `json:"needs,omitempty"`  // the oldest capiops that it works with
	Defect  string `json:"defect,omitempty"` // why nobody should install it anymore
	Release string `json:"release"`          // the one of GitHub where the archive is
	SHA256  string `json:"sha256"`           // of the archive
	Files   string `json:"files"`            // the Mark of what is inside of it
	Size    int64  `json:"size"`
}

// Pick is one version of a module.
type Pick struct {
	Name string
	Version
}

// File is the name of its archive, which never has another content.
func (p Pick) File() string { return p.Name + "-" + p.Version.Version + ".tar.gz" }

// Purpose is the signed comment of a list. The same key signs the releases,
// whose comment is `capiops v1.2.3`: neither can take the place of the other.
func Purpose(made time.Time) string { return "capiops modules " + stamp(made) }

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

var (
	name    = regexp.MustCompile(`^[a-z][a-z0-9-]{0,40}$`)
	version = regexp.MustCompile(`^\d{1,6}\.\d{1,6}\.\d{1,6}$`)
	release = regexp.MustCompile(`^modules-[1-9]\d{0,4}$`)
	digest  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Newer says whether the version a comes after b.
func Newer(a, b string) bool { return update.Newer("v"+a, "v"+b) }

// Read checks the signature of a list, and only then opens it.
func Read(text, signature []byte) (List, error) { return read(update.Key, text, signature) }

func read(public string, text, signature []byte) (out List, err error) {
	var key minisign.PublicKey
	if err := key.UnmarshalText([]byte(public)); err != nil {
		return out, err
	}
	var s minisign.Signature
	if !minisign.Verify(key, text, signature) || s.UnmarshalText(signature) != nil {
		return out, untrusted("the list of official modules is not signed with the key of capiops")
	}
	if !strings.HasPrefix(s.TrustedComment, "capiops modules ") {
		return out, untrusted("this signature of capiops is not of a list of modules, but of %q", project.Plain(s.TrustedComment))
	}
	if err := json.Unmarshal(text, &out); err != nil {
		return List{}, fmt.Errorf("the list of official modules cannot be read: %w", err)
	}
	if s.TrustedComment != Purpose(out.Made) {
		return List{}, untrusted("this signature is of another list of modules")
	}
	return out, out.valid()
}

func (l List) valid() error {
	seen := map[string]bool{}
	for i, m := range l.Modules {
		if !name.MatchString(m.Name) || seen[m.Name] || len(m.Versions) == 0 {
			return fmt.Errorf("the list of official modules has a mistake in %q", m.Name)
		}
		seen[m.Name] = true
		l.Modules[i].Description = project.Plain(m.Description)
		for j, v := range m.Versions {
			if !version.MatchString(v.Version) || !digest.MatchString(v.SHA256) || !digest.MatchString(v.Files) || !release.MatchString(v.Release) ||
				v.Needs != "" && !update.Valid(v.Needs) || j > 0 && !Newer(m.Versions[j-1].Version, v.Version) {
				return fmt.Errorf("the list of official modules has a mistake in %q, in the version %q", m.Name, v.Version)
			}
			m.Versions[j].Defect = project.Plain(v.Defect)
		}
	}
	return nil
}

// Find gives a module by its name.
func (l List) Find(name string) (Listed, bool) {
	i := slices.IndexFunc(l.Modules, func(m Listed) bool { return m.Name == name })
	if i < 0 {
		return Listed{}, false
	}
	return l.Modules[i], true
}

// Latest is the newest version without a defect.
func (m Listed) Latest() (Pick, bool) {
	for _, v := range m.Versions {
		if v.Defect == "" {
			return Pick{m.Name, v}, true
		}
	}
	return Pick{}, false
}

// Exactly gives one version.
func (m Listed) Exactly(version string) (Pick, bool) {
	for _, v := range m.Versions {
		if v.Version == version {
			return Pick{m.Name, v}, true
		}
	}
	return Pick{}, false
}

// Fits says why this version cannot be installed by this capiops. A build of
// your own has no version to compare.
func (p Pick) Fits(capiops string) error {
	if p.Defect != "" {
		return fmt.Errorf("%s %s has a serious defect, and is not installed: %s", p.Name, p.Version.Version, p.Defect)
	}
	if p.Needs == "" || !update.Valid(capiops) || !update.Newer(p.Needs, capiops) {
		return nil
	}
	return fmt.Errorf("%s %s needs capiops %s, and this one is %s: run `cops update` first", p.Name, p.Version.Version, p.Needs, capiops)
}

// Checked opens the archive of a module, if it is the one of the list.
func (p Pick) Checked(archive []byte) (*Module, error) {
	if got := sha256.Sum256(archive); hex.EncodeToString(got[:]) != p.SHA256 {
		return nil, untrusted("%s is not the file of the signed list, by its SHA-256", p.File())
	}
	m, err := Open(archive)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.File(), err)
	}
	if m.Name != p.Name || m.Version != p.Version.Version || Mark(m.Files) != p.Files {
		return nil, fmt.Errorf("%s has another module inside, %s %s", p.File(), m.Name, project.Plain(m.Version))
	}
	return m, nil
}

// Signed is ListFile. The list is a text, exactly as it was signed.
type Signed struct {
	Text      string `json:"list"`
	Signature string `json:"signature"`
}

func (s Signed) Read() (List, error) { return Read([]byte(s.Text), []byte(s.Signature)) }

// ReadBy is for who makes the next list, when the last one is of a key of before.
// The program itself takes only its own key, with Read.
func (s Signed) ReadBy(key string) (List, error) {
	return read(key, []byte(s.Text), []byte(s.Signature))
}

// Fetch downloads the list.
func Fetch(ctx context.Context) (Signed, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	// The list changes and its address does not, and GitHub can give the old one
	// for some minutes to who asks the same as before.
	text, err := asset(ctx, Tag, ListFile+"?at="+strconv.FormatInt(time.Now().UnixNano(), 36), mostList)
	if err != nil {
		return Signed{}, err
	}
	return open(text)
}

func open(text []byte) (s Signed, err error) {
	if json.Unmarshal(text, &s) != nil {
		return s, untrusted("%s is not a signed list of modules", ListFile)
	}
	return s, nil
}

// Download brings a module, already checked.
func Download(ctx context.Context, p Pick) (*Module, error) {
	archive, err := asset(ctx, p.Release, p.File(), MostArchive)
	if err != nil {
		return nil, err
	}
	return p.Checked(archive)
}

func asset(ctx context.Context, tag, name string, limit int64) ([]byte, error) {
	text, err := update.Asset(ctx, tag, name, limit)
	name, _, _ = strings.Cut(name, "?")
	switch {
	case errors.Is(err, update.ErrMissing):
		return nil, fmt.Errorf("%w: %s: %w", ErrOffline, name, err)
	case err != nil:
		return nil, fmt.Errorf("%w: %w", ErrOffline, err)
	}
	return text, nil
}

// Package reads Everything as it arrives: first the list, that has to be checked
// by who takes something, and then the newest archive of each module.
type Package struct {
	Signed
	files *tar.Reader
}

// IsPackage says whether a file starts as Everything does. It is enough to give
// what comes first in it.
func IsPackage(start []byte) bool {
	z, err := gzip.NewReader(bytes.NewReader(start))
	if err != nil {
		return false
	}
	h, err := tar.NewReader(z).Next()
	return err == nil && h.Name == ListFile
}

func OpenPackage(r io.Reader) (*Package, error) {
	z, err := gzip.NewReader(r)
	if err != nil {
		return nil, ErrNoPackage
	}
	p := &Package{files: tar.NewReader(io.LimitReader(z, mostAll))}
	h, err := p.files.Next()
	if err != nil || h.Name != ListFile || h.Typeflag != tar.TypeReg {
		return nil, ErrNoPackage
	}
	text, err := all(p.files, mostList)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ListFile, err)
	}
	p.Signed, err = open(text)
	return p, err
}

// Take gives these modules. The others are not even opened.
func (p *Package) Take(want []Pick) (map[string]*Module, error) {
	out := map[string]*Module{}
	for len(out) < len(want) {
		h, err := p.files.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("the file did not come whole: %w", err)
		}
		i := slices.IndexFunc(want, func(l Pick) bool { return l.File() == h.Name })
		if i < 0 {
			continue
		}
		archive, err := all(p.files, MostArchive)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", want[i].File(), err)
		}
		if out[want[i].Name], err = want[i].Checked(archive); err != nil {
			return nil, err
		}
	}
	for _, l := range want {
		if out[l.Name] == nil {
			return nil, fmt.Errorf("the file does not have %s: it only has the newest version of each module", l.File())
		}
	}
	return out, nil
}

// all reads up to a limit, and refuses what has more.
func all(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = fmt.Errorf("it is larger than %d MB", limit>>20)
	}
	return b, err
}

// keptFile has the newest list that was seen by a capiops, in its home.
const keptFile = files.Private + "/modules-list"

// Kept is the last list that was seen, without going to the internet.
func Kept(home string) (List, bool) {
	text, err := os.ReadFile(filepath.Join(home, keptFile))
	if err != nil {
		return List{}, false
	}
	s, err := open(text)
	if err != nil {
		return List{}, false
	}
	l, err := s.Read()
	return l, err == nil
}

// Keep checks a list and keeps it for the next time. One older than the last
// that was seen is refused: it can be an attempt to bring back a module with a
// defect.
func Keep(home string, s Signed) (List, error) {
	l, err := s.Read()
	if err != nil {
		return List{}, err
	}
	unlock, err := files.Lock(home)
	if err != nil {
		return List{}, err
	}
	defer unlock()
	if last, ok := Kept(home); ok && l.Made.Before(last.Made) {
		return List{}, untrusted("this list of official modules is of %s, and a newer one, of %s, was already seen here. Somebody can be giving an old one", stamp(l.Made), stamp(last.Made))
	} else if ok && l.Made.Equal(last.Made) {
		return l, nil
	}
	text, err := json.Marshal(s)
	if err != nil {
		return List{}, err
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return List{}, err
	}
	defer root.Close()
	return l, files.Replace(root, keptFile, text, 0o600)
}
