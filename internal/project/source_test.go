package project

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/proto"
)

// A large file is never held: it is read in pieces, and only while it is the
// same one.
func TestSource(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big")
	want := bytes.Repeat([]byte("capiops"), proto.Piece/8*2+3)
	write := func(b []byte, at time.Time) {
		t.Helper()
		if err := os.WriteFile(path, b, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-time.Hour)
	write(want, past)
	var k sources
	s, err := k.read(path)
	if err != nil || s.content != nil || s.sum != made(want).sum {
		t.Fatal("a large file has to stay on the disk", err)
	}
	var got []byte
	for int64(len(got)) < s.size() {
		p, err := s.Piece(int64(len(got)))
		if err != nil || len(p.Content) == 0 || len(p.Content) > proto.Piece || p.Size != int64(len(want)) {
			t.Fatal(len(p.Content), p.Size, err)
		}
		got = append(got, p.Content...)
	}
	if !bytes.Equal(got, want) {
		t.Error("the pieces are not the file")
	}
	for _, from := range []int64{-1, s.size() + 1} {
		if _, err := s.Piece(from); err == nil {
			t.Error("there is nothing at", from)
		}
	}

	want[0] = 'C'
	write(want, past.Add(time.Minute))
	if _, err := s.Piece(0); err == nil {
		t.Error("it is another file now")
	}
	if again, err := k.read(path); err != nil || again.sum != made(want).sum {
		t.Error("the old one was remembered", err)
	}

	// Two changes at the same moment look the same, so a recent one is always
	// read again.
	now := time.Now()
	write([]byte("one"), now)
	if _, err := k.read(path); err != nil {
		t.Fatal(err)
	}
	write([]byte("two"), now)
	if s, err := k.read(path); err != nil || string(s.content) != "two" {
		t.Errorf("%q %v", s.content, err)
	}
}
