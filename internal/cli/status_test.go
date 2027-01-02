package cli

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/creack/pty"
)

func TestServing(t *testing.T) {
	for text, want := range map[string]bool{`{"status":"ok","name":"capiops"}`: true, `{"status":"ok"}`: false, "hello": false} {
		s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(text)) }))
		at, on := serving(t.Context(), strings.TrimPrefix(s.URL, "https://"))
		if on != want || at != s.URL {
			t.Error(text, at, on)
		}
		s.Close()
		if _, on := serving(t.Context(), strings.TrimPrefix(s.URL, "https://")); on {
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
	was, wasDay := commit, day
	t.Cleanup(func() { commit, day = was, wasDay })
	commit, day = "0123456789abcdef", "2026-01-02"
	// Without a terminal the line never changes: the update of the versions that
	// are out there compares all of it.
	if out, err := typed(t, "", "version"); err != nil || out != "capiops "+version+"\n" {
		t.Errorf("%q %v", out, err)
	}
	if out, err := typed(t, "", "version", "-o", "json"); err != nil || !strings.Contains(out, commit) || !strings.Contains(out, day) {
		t.Errorf("%q %v", out, err)
	}
	screen, tty, err := pty.Open()
	if err != nil {
		t.Skip("no terminal here:", err)
	}
	defer screen.Close()
	defer tty.Close()
	stdout := os.Stdout
	os.Stdout = tty
	c := root()
	c.SetArgs([]string{"version"})
	c.SetOut(tty)
	err = c.ExecuteContext(t.Context())
	os.Stdout = stdout
	got, _ := bufio.NewReader(screen).ReadString('\n')
	if err != nil || strings.TrimSpace(got) != "capiops "+version+" (0123456, 2026-01-02)" {
		t.Errorf("%q %v", got, err)
	}
	for _, flag := range []string{"--version", "-v"} {
		if out, err := typed(t, "", flag); err == nil {
			t.Errorf("%s: %q", flag, out)
		}
	}
}
