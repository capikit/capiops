package helper

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	d := t.TempDir()
	if err := os.MkdirAll(d+"/real/in", 0o755); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"abs": d + "/real", "rel": "real/../real", "gone": "real/new", "loop": "loop"} {
		if err := os.Symlink(target, filepath.Join(d, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		path, want string
		follow     bool
	}{
		{"/abs/in", "/real/in", true}, {"/rel/in/new/more", "/real/in/new/more", true},
		{"/gone", "/real/new", true}, {"/gone", "/gone", false}, {"/abs", "/abs", false}, {"/abs/in", "/real/in", false},
	} {
		if got, err := resolve(d+c.path, c.follow, false); err != nil || got != d+c.want {
			t.Errorf("%s: %s %v", c.path, got, err)
		}
	}
	if _, err := resolve(d+"/loop", true, false); err == nil {
		t.Error("a link to itself has no end")
	}
	if os.Geteuid() == 0 {
		if err := os.Lchown(d+"/abs", 1000, 1000); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"/abs", "/abs/in", "/abs/new"} {
		if _, err := resolve(d+path, true, true); err == nil || !strings.Contains(err.Error(), "does not belong to root") {
			t.Errorf("root went through the link of somebody else: %s %v", path, err)
		}
	}
	if got, err := resolve(d+"/abs", false, true); err != nil || got != d+"/abs" {
		t.Errorf("a link that is removed is not followed: %s %v", got, err)
	}
}

// The directory is changed for a link after it was looked at.
func TestPlaceHoldsTheDirectory(t *testing.T) {
	d := t.TempDir()
	for _, name := range []string{"/app", "/etc"} {
		if err := os.Mkdir(d+name, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	p, err := placeOf(d+"/app/file", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(d+"/app", d+"/old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("etc", d+"/app"); err != nil {
		t.Fatal(err)
	}
	if err := replace(p.path, []byte("x"), 0o600, -1, -1); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(d + "/etc"); len(left) > 0 {
		t.Error("it wrote through the link")
	}
	if _, err := os.Stat(d + "/old/file"); err != nil {
		t.Error(err)
	}
	if err := os.Symlink(d+"/etc", d+"/old/link"); err != nil {
		t.Fatal(err)
	}
	if err := setAttributes(d+"/old/link", -1, -1, 0o700); err == nil {
		t.Error("it changed what the link points to")
	}
	_, err = os.Open(p.path + "x")
	p.done(&err)
	if err == nil || !strings.Contains(err.Error(), d+"/app/filex") {
		t.Errorf("the name that people know is not in it: %v", err)
	}
	if _, err := placeOf(d+"/none/x", true); err != nil {
		t.Error("the directory may not exist yet:", err)
	}
}
