package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestServing(t *testing.T) {
	for text, want := range map[string]bool{`{"status":"ok","name":"capiops"}`: true, `{"status":"ok"}`: false, "hello": false} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(text)) }))
		at, on := serving(t.Context(), strings.TrimPrefix(s.URL, "http://"))
		if on != want || at != s.URL {
			t.Error(text, at, on)
		}
		s.Close()
		if _, on := serving(t.Context(), strings.TrimPrefix(s.URL, "http://")); on {
			t.Error("closed, and it answers")
		}
	}
}

// To look makes nothing, and shows the way to begin.
func TestStatusOfNothing(t *testing.T) {
	user := t.TempDir()
	t.Setenv("HOME", user)
	t.Setenv(envHome, "")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Chdir(user)
	c := root()
	c.SetArgs([]string{"status"})
	if err := c.ExecuteContext(t.Context()); err != nil {
		t.Error(err)
	}
	if all, _ := os.ReadDir(user); len(all) > 0 {
		t.Error(all)
	}
}

func TestTilde(t *testing.T) {
	t.Setenv("HOME", "/home/user")
	for path, want := range map[string]string{"/home/user/x": "~/x", "/home/user.old/x": "/home/user.old/x", "/srv": "/srv"} {
		if got := tilde(path); got != want {
			t.Error(got)
		}
	}
}

// There is only one way to ask for the version, as in the others of the family.
func TestVersion(t *testing.T) {
	if out, err := typed(t, "", "version"); err != nil || out != "capiops "+version+"\n" {
		t.Errorf("%q %v", out, err)
	}
	for _, flag := range []string{"--version", "-v"} {
		if out, err := typed(t, "", flag); err == nil {
			t.Errorf("%s: %q", flag, out)
		}
	}
}
