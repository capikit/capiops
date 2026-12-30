package core

import (
	"archive/tar"
	"bytes"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/capikit/capiops/internal/proto"
)

// Files of every size arrive whole, whatever the number of pieces.
func TestPieces(t *testing.T) {
	random := func(n int) string {
		b := make([]byte, n)
		r := rand.NewChaCha8([32]byte{1})
		_, _ = r.Read(b)
		return string(b)
	}
	d := t.TempDir()
	for name, size := range map[string]int{"none": 0, "one": 1, "exact": proto.Piece, "more": proto.Piece + 1, "many": 9*proto.Piece + 7} {
		want := random(size)
		files := map[string]string{
			"files/x":      want,
			"tasks/t.yaml": "hosts: a\nsteps: [{copy: {from: x, to: " + d + "/" + name + "}}]",
		}
		if sum, got := runWith(t, t.Context(), Request{}, files); sum.Failed() != 0 || statuses(got) != "changed" {
			t.Fatalf("%s: %+v", name, got)
		}
		if b, err := os.ReadFile(filepath.Join(d, name)); err != nil || string(b) != want {
			t.Errorf("%s: arrived with %d bytes, %v", name, len(b), err)
		}
		if _, got := runWith(t, t.Context(), Request{}, files); statuses(got) != "ok" {
			t.Errorf("%s, again: %s", name, statuses(got))
		}
	}

	want := random(3 * proto.Piece)
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	if err := w.WriteHeader(&tar.Header{Name: "inside", Mode: 0o644, Size: int64(len(want)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(want)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	_, got := runWith(t, t.Context(), Request{}, map[string]string{
		"files/x.tar": b.String(), "tasks/t.yaml": "hosts: a\nsteps: [{archive: {from: x.tar, to: " + d + "/out}}]",
	})
	if arrived, err := os.ReadFile(d + "/out/inside"); err != nil || string(arrived) != want || statuses(got) != "changed" {
		t.Errorf("archive: %v %+v", err, got)
	}
	// Nothing is left where it was put together.
	if left, _ := filepath.Glob("/var/tmp/" + proto.TempPrefix + "*"); len(left) != 0 {
		t.Error("left behind:", left)
	}
}
