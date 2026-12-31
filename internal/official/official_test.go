package official_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"

	"aead.dev/minisign"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/official/officialtest"
	"github.com/capikit/capiops/internal/update"
)

func open(t *testing.T, b []byte) official.Signed {
	t.Helper()
	var s official.Signed
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

// Only a list that the key of capiops signed as a list is read.
func TestWhoSignedTheList(t *testing.T) {
	g := officialtest.New(t)
	g.Add("firewall", "1.0.0", "", "one")
	g.Publish(1)
	good := g.Files[official.ListFile]
	if l, err := open(t, good).Read(); err != nil || len(l.Modules) != 1 {
		t.Fatal(l, err)
	}
	_, stranger, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	text := []byte(open(t, good).Text)
	purpose := official.Purpose(g.List.Made)
	changed := open(t, good)
	changed.Text = strings.Replace(changed.Text, "firewall", "firewell", 1)
	comment := open(t, good)
	comment.Signature = strings.Replace(comment.Signature, "capiops modules 2026", "capiops modules 2027", 1)
	for name, s := range map[string]official.Signed{
		"another key":                open(t, officialtest.Sign(t, stranger, text, purpose)),
		"a release of capiops":       open(t, officialtest.Sign(t, g.Key, text, "capiops v1.2.3")),
		"the sums of a release":      open(t, officialtest.Sign(t, g.Key, []byte("00  capiops_linux_amd64\n"), "capiops v1.2.3")),
		"a sister":                   open(t, officialtest.Sign(t, g.Key, text, "capibox modules 2026-05-01T01:00:00Z")),
		"of another time":            open(t, officialtest.Sign(t, g.Key, text, official.Purpose(g.List.Made.Add(time.Hour)))),
		"changed after it":           changed,
		"a comment that was changed": comment,
		"no signature":               {Text: string(text)},
		"nothing":                    {},
	} {
		if l, err := s.Read(); !errors.Is(err, official.ErrUntrusted) || len(l.Modules) > 0 {
			t.Errorf("%s: %+v %v", name, l, err)
		}
	}
	g.Files[official.ListFile] = []byte("<html>")
	if _, err := official.Fetch(t.Context()); !errors.Is(err, official.ErrUntrusted) {
		t.Error(err)
	}
	g.Off = true
	if _, err := official.Fetch(t.Context()); !errors.Is(err, official.ErrOffline) || !errors.Is(err, update.ErrMissing) {
		t.Error(err)
	}
}

// What is signed can have a mistake too, and it does not go further.
func TestListWithMistakes(t *testing.T) {
	g := officialtest.New(t)
	for name, break_ := range map[string]func(*official.Listed){
		"a path in the name":    func(m *official.Listed) { m.Name = "../x" },
		"a path in the version": func(m *official.Listed) { m.Versions[0].Version = "1/../2" },
		"another release":       func(m *official.Listed) { m.Versions[0].Release = "v1.0.0" },
		"no sum":                func(m *official.Listed) { m.Versions[0].SHA256 = "" },
		"no version":            func(m *official.Listed) { m.Versions = nil },
		"needs what is not":     func(m *official.Listed) { m.Versions[0].Needs = "2" },
		"versions out of order": func(m *official.Listed) { m.Versions = append(m.Versions, m.Versions[0]) },
	} {
		g.List = official.List{}
		g.Add("a", "1.0.0", "", "x")
		break_(&g.List.Modules[0])
		g.Publish(1)
		if _, err := open(t, g.Files[official.ListFile]).Read(); err == nil {
			t.Error(name)
		}
	}
}

func TestOlderListIsRefused(t *testing.T) {
	g, home := officialtest.New(t), t.TempDir()
	if _, ok := official.Kept(home); ok {
		t.Error("there is nothing yet")
	}
	g.Add("a", "1.0.0", "", "x")
	g.Publish(1)
	first := open(t, g.Files[official.ListFile])
	g.Add("a", "1.0.1", "", "y")
	g.Publish(2)
	second := open(t, g.Files[official.ListFile])
	for i, s := range []official.Signed{first, first, second, second} {
		if _, err := official.Keep(home, s); err != nil {
			t.Error(i, err)
		}
	}
	if _, err := official.Keep(home, first); !errors.Is(err, official.ErrUntrusted) || !strings.Contains(err.Error(), "a newer one") {
		t.Error(err)
	}
	l, ok := official.Kept(home)
	if m, _ := l.Find("a"); !ok || len(m.Versions) != 2 {
		t.Error(l)
	}
}

func TestDownload(t *testing.T) {
	g := officialtest.New(t)
	g.Add("a", "1.0.0", "v0.5.0", "x")
	m, _ := g.List.Find("a")
	pick, _ := m.Latest()
	if got, err := official.Download(t.Context(), pick); err != nil || got.Name != "a" || got.SHA256 != pick.SHA256 {
		t.Error(got, err)
	}
	g.Files["a-1.0.0.tar.gz"] = g.Module("a", "1.0.0", "another thing")
	if _, err := official.Download(t.Context(), pick); !errors.Is(err, official.ErrUntrusted) {
		t.Error(err)
	}
	for version, ok := range map[string]bool{"v0.4.9": false, "v0.5.0": true, "v1.0.0": true, "dev": true} {
		if err := pick.Fits(version); (err == nil) != ok {
			t.Error(version, err)
		}
	}
	pick.Defect = "it loses files"
	if err := pick.Fits("v1.0.0"); err == nil || !strings.Contains(err.Error(), "it loses files") {
		t.Error(err)
	}
}

func TestEverythingInOneFile(t *testing.T) {
	g := officialtest.New(t)
	g.Add("a", "1.0.0", "", "x")
	g.Add("a", "1.1.0", "", "y")
	g.Add("b", "1.0.0", "", "z")
	g.Publish(1)
	file := g.Everything()
	if !official.IsPackage(file[:min(len(file), 512)]) || official.IsPackage(g.Files["a-1.0.0.tar.gz"]) || official.IsPackage(nil) {
		t.Error("it is known by how it starts")
	}
	take := func(name, version string) error {
		p, err := official.OpenPackage(bytes.NewReader(file))
		if err != nil {
			t.Fatal(err)
		}
		l, err := p.Signed.Read()
		if err != nil {
			t.Fatal(err)
		}
		m, _ := l.Find(name)
		pick, _ := m.Exactly(version)
		got, err := p.Take([]official.Pick{pick})
		if err == nil && got[name].Version != version {
			t.Error(got)
		}
		return err
	}
	if err := errors.Join(take("a", "1.1.0"), take("b", "1.0.0")); err != nil {
		t.Error(err)
	}
	if err := take("a", "1.0.0"); err == nil || !strings.Contains(err.Error(), "only has the newest") {
		t.Error(err)
	}
	g.Files["b-1.0.0.tar.gz"] = g.Module("b", "1.0.0", "other")
	file = g.Everything()
	if err := take("b", "1.0.0"); !errors.Is(err, official.ErrUntrusted) {
		t.Error(err)
	}
	if _, err := official.OpenPackage(strings.NewReader("hello")); !errors.Is(err, official.ErrNoPackage) {
		t.Error(err)
	}
}

// one is a file of an archive that somebody made on purpose.
type one struct {
	name string
	kind byte // of tar
	mode int64
	text string
}

const yaml = "module: a\nrun: go.sh\n"

func tarred(t *testing.T, all ...one) []byte {
	t.Helper()
	var out bytes.Buffer
	z := gzip.NewWriter(&out)
	w := tar.NewWriter(z)
	for _, x := range all {
		h := &tar.Header{Name: x.name, Typeflag: x.kind, Mode: x.mode, Size: int64(len(x.text))}
		if x.kind == 0 {
			h.Typeflag = tar.TypeReg
		}
		if x.kind == tar.TypeSymlink || x.kind == tar.TypeLink {
			h.Linkname, h.Size = x.text, 0
		}
		if err := w.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Size > 0 {
			if _, err := w.Write([]byte(x.text)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := errors.Join(w.Close(), z.Close()); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func zipped(t *testing.T, all ...one) []byte {
	t.Helper()
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, x := range all {
		h := &zip.FileHeader{Name: x.name, Method: zip.Deflate}
		mode := fs.FileMode(x.mode & 0o777)
		if x.kind == tar.TypeSymlink {
			mode |= fs.ModeSymlink
		}
		if x.mode&0o4000 != 0 {
			mode |= fs.ModeSetuid
		}
		h.SetMode(mode)
		w, err := z.CreateHeader(h)
		if err == nil && !strings.HasSuffix(x.name, "/") {
			_, err = w.Write([]byte(x.text))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestArchivesThatAreRefused(t *testing.T) {
	good := []one{{name: "a/module.yaml", mode: 0o644, text: yaml}, {name: "a/go.sh", mode: 0o755, text: "#!/bin/sh\n"}}
	for kind, pack := range map[string]func(*testing.T, ...one) []byte{"tar": tarred, "zip": zipped} {
		m, err := official.Open(pack(t, good...))
		if err != nil || m.Name != "a" || len(m.Files) != 2 || m.Files[1].Name != "go.sh" || !m.Files[1].Program {
			t.Fatal(kind, m, err)
		}
		if m, err := official.Open(pack(t, one{name: "module.yaml", text: yaml}, one{name: "go.sh", text: "x"})); err != nil || len(m.Files) != 2 {
			t.Error(kind, "without a directory:", err)
		}
		many := slices.Clone(good)
		for range 1001 {
			many = append(many, one{name: "a/" + rand.Text(), text: "x"})
		}
		for name, extra := range map[string][]one{
			"a path out":         {{name: "a/../../x", text: "x"}},
			"a path in and out":  {{name: "a/b/../c", text: "x"}},
			"from the start":     {{name: "/etc/passwd", text: "x"}},
			"of another system":  {{name: `a\..\x`, text: "x"}},
			"a link":             {{name: "a/link", kind: tar.TypeSymlink, text: "/etc/passwd"}},
			"twice":              {{name: "a/go.sh", text: "x"}},
			"only another case":  {{name: "a/GO.sh", text: "x"}},
			"a directory's case": {{name: "a/x/one", text: "x"}, {name: "a/X/two", text: "x"}},
			"a file as both":     {{name: "a/go.sh/x", text: "x"}},
			"more power":         {{name: "a/su", mode: 0o4755, text: "x"}},
			"a name that plays":  {{name: "a/\x1b[2Jx", text: "x"}},
			"a long name":        {{name: "a/" + strings.Repeat("x", 250), text: "x"}},
			"too many":           many[2:],
			"too large":          {{name: "a/big", text: strings.Repeat("\x00", 129<<20)}},
		} {
			if m, err := official.Open(pack(t, append(slices.Clone(good), extra...)...)); err == nil {
				t.Errorf("%s: %s: %v", kind, name, m.Files)
			} else if strings.Contains(err.Error(), "\x1b") {
				t.Errorf("%s: %s: the error plays with the screen: %q", kind, name, err)
			}
		}
	}
	for name, b := range map[string][]byte{
		"a hard link":       tarred(t, append(slices.Clone(good), one{name: "a/x", kind: tar.TypeLink, text: "a/go.sh"})...),
		"a device":          tarred(t, append(slices.Clone(good), one{name: "a/x", kind: tar.TypeChar})...),
		"a queue":           tarred(t, append(slices.Clone(good), one{name: "a/x", kind: tar.TypeFifo})...),
		"no program":        tarred(t, good[0]),
		"no module.yaml":    tarred(t, good[1]),
		"a name with ..":    tarred(t, one{name: "module.yaml", text: "module: ../x\nrun: go.sh\n"}, one{name: "go.sh", text: "x"}),
		"a program out":     tarred(t, one{name: "module.yaml", text: "module: a\nrun: ../go.sh\n"}, one{name: "go.sh", text: "x"}),
		"another thing":     []byte("hello"),
		"nothing":           nil,
		"cut in the middle": tarred(t, good...)[:60],
	} {
		if _, err := official.Open(b); err == nil {
			t.Error(name)
		}
	}
}

func TestPackIsAlwaysTheSame(t *testing.T) {
	files := []official.File{{Name: "module.yaml", Content: []byte(yaml)}, {Name: "go.sh", Program: true, Content: []byte("x")}}
	a, err1 := official.Pack("a", files)
	slices.Reverse(files)
	b, err2 := official.Pack("a", files)
	if err1 != nil || err2 != nil || !bytes.Equal(a, b) {
		t.Error(err1, err2)
	}
}
