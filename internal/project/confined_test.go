package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfined(t *testing.T) {
	out := filepath.Join(t.TempDir(), "id_ed25519")
	dir := t.TempDir()
	for _, d := range []string{"files", ".capiops", "conf"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{out, filepath.Join(dir, "files/a"), filepath.Join(dir, "files/.env"), filepath.Join(dir, "conf/b"), filepath.Join(dir, ".capiops/db"), filepath.Join(dir, ".env")} {
		if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, l := range []string{"files/link", "link"} {
		if err := os.Symlink(out, filepath.Join(dir, l)); err != nil {
			t.Fatal(err)
		}
	}
	up, err := filepath.Rel(filepath.Join(dir, "files"), out)
	if err != nil {
		t.Fatal(err)
	}
	for from, want := range map[string]bool{
		"a": true, ".env": true, "conf/b": true,
		out: false, up: false, "link": false, ".capiops/db": false, "../.capiops/db": false, "conf/../.capiops/db": false,
	} {
		if _, err := (&Project{Confined: true}).readFile(dir, from); (err == nil) != want {
			t.Errorf("%s: %v", from, err)
		}
		if _, err := (&Project{}).readFile(dir, from); err != nil && from != ".capiops/db" && from != "conf/../.capiops/db" {
			t.Errorf("%s, by an admin: %v", from, err)
		}
	}
}
