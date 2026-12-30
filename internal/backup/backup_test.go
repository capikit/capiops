package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"testing"

	"filippo.io/age"
)

// Not even a backup made by somebody else writes outside of its directory.
func TestStaysInside(t *testing.T) {
	const password = "a long password"
	outside := t.TempDir()
	for name, entries := range map[string][]tar.Header{
		"up":           {{Name: "capiops/../../x", Typeflag: tar.TypeReg}},
		"up, first":    {{Name: "../x", Typeflag: tar.TypeReg}},
		"root":         {{Name: "/x/y", Typeflag: tar.TypeReg}},
		"by a link":    {{Name: "capiops/l", Typeflag: tar.TypeSymlink, Linkname: outside}, {Name: "capiops/l/x", Typeflag: tar.TypeReg}},
		"over a link":  {{Name: "capiops/l", Typeflag: tar.TypeSymlink, Linkname: outside + "/x"}, {Name: "capiops/l", Typeflag: tar.TypeReg}},
		"hard link":    {{Name: "capiops/l", Typeflag: tar.TypeLink, Linkname: "/etc/passwd"}},
		"other folder": {{Name: "p/x", Typeflag: tar.TypeReg}},
		"no database":  {{Name: "capiops/hosts.yaml", Typeflag: tar.TypeReg}},
	} {
		var b bytes.Buffer
		to, _ := age.NewScryptRecipient(password)
		to.SetWorkFactor(10)
		sealed, _ := age.Encrypt(&b, to)
		zipped := gzip.NewWriter(sealed)
		out := tar.NewWriter(zipped)
		for _, h := range entries {
			h.Mode = 0o644
			if err := out.WriteHeader(&h); err != nil {
				t.Fatal(err)
			}
		}
		_, _, _ = out.Close(), zipped.Close(), sealed.Close()
		dir := t.TempDir()
		if err := Extract(&b, password, dir); err == nil {
			t.Errorf("%s: extracted", name)
		}
		if left, _ := os.ReadDir(outside); len(left) > 0 {
			t.Errorf("%s: wrote outside", name)
		}
	}
}
