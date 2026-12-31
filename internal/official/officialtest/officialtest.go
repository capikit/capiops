// Package officialtest is a GitHub with official modules, for the tests of the
// others: the key that signs them is made for each test.
package officialtest

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"aead.dev/minisign"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/update"
)

type GitHub struct {
	t *testing.T
	// Files are by name, whatever the release.
	Files map[string][]byte
	// Off is no internet.
	Off  bool
	Key  minisign.PrivateKey
	List official.List
}

// New takes the place of GitHub and of the key until the test ends.
func New(t *testing.T) *GitHub {
	t.Helper()
	public, private, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	g := &GitHub{t: t, Files: map[string][]byte{}, Key: private}
	// As GitHub does, the same address goes on giving what it gave before.
	var given sync.Map
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := g.Files[path.Base(r.URL.Path)]
		if old, had := given.LoadOrStore(r.URL.String(), b); had && ok && path.Base(r.URL.Path) == official.ListFile {
			b = old.([]byte)
		}
		if g.Off || !ok || !strings.Contains(r.URL.Path, "/releases/download/modules") {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(b)
	}))
	key, download := update.Key, update.Download
	update.Key, update.Download = public.String(), s.URL
	t.Cleanup(func() { s.Close(); update.Key, update.Download = key, download })
	return g
}

// Module is an archive as the ones of capiops are.
func (g *GitHub) Module(name, version, says string) []byte {
	g.t.Helper()
	script := []byte("#!/bin/sh\necho '{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":false,\"message\":\"" + says + "\"}}'\n")
	b, err := official.Pack(name, []official.File{
		{Name: "module.yaml", Content: []byte("module: " + name + "\nversion: " + version + "\ndescription: It says " + says + "\nparams:\n  port: { default: \"\", description: A port }\nrun: " + name + "\ncheck: true\n")},
		{Name: name, Program: true, Content: script},
	})
	if err != nil {
		g.t.Fatal(err)
	}
	return b
}

// Add puts a new version of a module in the list, that Publish signs.
func (g *GitHub) Add(name, version, needs, says string) {
	g.t.Helper()
	b := g.Module(name, version, says)
	m, err := official.Open(b)
	if err != nil {
		g.t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	v := official.Version{Version: version, Needs: needs, Release: "modules-1", SHA256: hex.EncodeToString(sum[:]), Files: official.Mark(m.Files), Size: int64(len(b))}
	i := slices.IndexFunc(g.List.Modules, func(l official.Listed) bool { return l.Name == name })
	if i < 0 {
		i = len(g.List.Modules)
		g.List.Modules = append(g.List.Modules, official.Listed{Name: name})
	}
	l := &g.List.Modules[i]
	l.Description, l.Versions = m.Description, slices.Insert(l.Versions, 0, v)
	g.Files[name+"-"+version+".tar.gz"] = b
}

// Publish signs the list as one of this hour of a day.
func (g *GitHub) Publish(hour int) {
	g.t.Helper()
	g.List.Made = time.Date(2026, 5, 1, hour, 0, 0, 0, time.UTC)
	text, err := json.Marshal(g.List)
	if err != nil {
		g.t.Fatal(err)
	}
	g.Files[official.ListFile] = Sign(g.t, g.Key, text, official.Purpose(g.List.Made))
}

// Sign makes the file of a list, right or not.
func Sign(t *testing.T, key minisign.PrivateKey, text []byte, comment string) []byte {
	t.Helper()
	b, err := json.Marshal(official.Signed{Text: string(text), Signature: string(minisign.SignWithComments(key, text, comment, ""))})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Everything is the file for a place with no internet.
func (g *GitHub) Everything() []byte {
	g.t.Helper()
	var out bytes.Buffer
	z := gzip.NewWriter(&out)
	w := tar.NewWriter(z)
	add := func(name string) {
		b := g.Files[name]
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(b))}); err != nil {
			g.t.Fatal(err)
		}
		if _, err := w.Write(b); err != nil {
			g.t.Fatal(err)
		}
	}
	add(official.ListFile)
	for _, m := range g.List.Modules {
		if p, ok := m.Latest(); ok {
			add(p.File())
		}
	}
	if w.Close() != nil || z.Close() != nil {
		g.t.Fatal("the archive was not written")
	}
	return out.Bytes()
}
