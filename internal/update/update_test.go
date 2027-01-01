package update

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aead.dev/minisign"
)

// The installer and the program take the releases of the same key.
func TestKeyOfTheInstaller(t *testing.T) {
	script, err := os.ReadFile("../../deploy/setup.sh")
	if err != nil {
		t.Fatal(err)
	}
	var key minisign.PublicKey
	if err := key.UnmarshalText([]byte(Key)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(script), "CAPIOPS_PUBLIC_KEY:-"+key.String()+"}") {
		t.Error("deploy/setup.sh has another key")
	}
}

func TestNewer(t *testing.T) {
	order := []string{"abc1234", "v0.9.0", "v1.0.0-rc.1", "v1.0.0-rc.2", "v1.0.0", "v1.2.0", "v1.10.0"}
	for i, a := range order {
		for j, b := range order {
			if Newer(a, b) != (i > j) {
				t.Error(a, b)
			}
		}
	}
}

func github(t *testing.T, files map[string]string) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		text, ok := files[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(text))
	}))
	api, download, key := API, Download, Key
	API, Download = s.URL, s.URL
	t.Cleanup(func() { s.Close(); API, Download, Key = api, download, key })
}

func TestReleases(t *testing.T) {
	const signed = `"assets":[{"name":"SHA256SUMS.minisig"}]`
	github(t, map[string]string{"repos/capikit/capiops/releases": `[
		{"tag_name":"v1.2.0",` + signed + `},
		{"tag_name":"v1.10.0",` + signed + `},
		{"tag_name":"v1.11.0","assets":[{"name":"SHA256SUMS"}]},
		{"tag_name":"v1.12.0","prerelease":true,` + signed + `},
		{"tag_name":"v1.13.0","draft":true,` + signed + `},
		{"tag_name":"modules","prerelease":true,"assets":[{"name":"modules.json"},{"name":"capiops-modules.tar.gz"}]},
		{"tag_name":"modules-1",` + signed + `},
		{"tag_name":"nightly",` + signed + `}]`})
	all, err := Releases(t.Context())
	if err != nil || len(all) != 2 || all[0].Version != "v1.10.0" || all[1].Version != "v1.2.0" {
		t.Error(all, err)
	}
	github(t, map[string]string{"repos/capikit/capiops/releases": `[]`})
	if _, err := Releases(t.Context()); err != ErrNone {
		t.Error(err)
	}
}

// Only what its owner signed, for this version of this program, is taken, and
// nothing is left behind of what is refused.
func TestGet(t *testing.T) {
	pub, key, _ := minisign.GenerateKey(rand.Reader)
	_, stranger, _ := minisign.GenerateKey(rand.Reader)
	const program = "#!/bin/sh\necho capiops v1.2.3\n"
	sums := fmt.Sprintf("%x  %s\n%x  THIRD_PARTY_NOTICES.txt\n", sha256.Sum256([]byte(program)), asset(), sha256.Sum256(nil))
	sign := func(k minisign.PrivateKey, sums, comment string) string {
		return string(minisign.SignWithComments(k, []byte(sums), comment, ""))
	}
	good := sign(key, sums, "capiops v1.2.3")
	for name, c := range map[string]struct{ program, sums, signature, want string }{
		"signed":            {program, sums, good, ""},
		"not signed":        {program, sums, "", "not signed yet"},
		"another key":       {program, sums, sign(stranger, sums, "capiops v1.2.3"), "not of the key"},
		"another version":   {program, sums, sign(key, sums, "capiops v1.2.2"), "another release"},
		"a list of modules": {program, sums, sign(key, sums, "capiops modules 2026-05-01T00:00:00Z"), "another release"},
		"a sister":          {program, sums, sign(key, sums, "capibox v1.2.3"), "another release"},
		"changed sums":      {program, sums + "\n", good, "not of the key"},
		"changed program":   {program + "rm", sums, good, "SHA-256"},
		"no file for here":  {program, "00  other\n", sign(key, "00  other\n", "capiops v1.2.3"), "no file for this computer"},
		"a broken sentence": {program, sums, "hello", "not of the key"},
	} {
		t.Run(name, func(t *testing.T) {
			at := "capikit/capiops/releases/download/v1.2.3/"
			files := map[string]string{at + asset(): c.program, at + sumsFile: c.sums}
			if c.signature != "" {
				files[at+signature] = c.signature
			}
			github(t, files)
			Key = pub.String()
			dir := t.TempDir()
			var path string
			var seen int64
			sum, err := Signed(t.Context(), "v1.2.3")
			if err == nil {
				path, err = Get(t.Context(), sum, filepath.Join(dir, "capiops"), func(r io.Reader, total int64) io.Reader { seen = total; return r })
			}
			if c.want != "" {
				left, _ := os.ReadDir(dir)
				if err == nil || !strings.Contains(err.Error(), c.want) || path != "" || len(left) != 0 {
					t.Error(path, err, left)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if seen != int64(len(program)) {
				t.Error("nobody knows how much is left:", seen)
			}
			if err := Try(t.Context(), path, "v1.2.3"); err != nil {
				t.Error(err)
			}
			if err := Try(context.Background(), path, "v1.2.4"); err == nil {
				t.Error("it says another version")
			}
		})
	}
	if _, err := Signed(t.Context(), "../../other"); err == nil {
		t.Error("that is not a version")
	}
	if _, err := Get(t.Context(), Sum{}, filepath.Join(t.TempDir(), "x"), nil); err == nil {
		t.Error("nobody looked at the signature")
	}
}
