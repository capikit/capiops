package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// terminal is one that nobody types in, because an editor needs it.
func terminal(t *testing.T) *os.File {
	t.Helper()
	ptmx, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ptmx.Close() })
	fd := int(ptmx.Fd())
	n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err == nil {
		err = unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0)
	}
	if err != nil {
		t.Fatal(err)
	}
	tty, err := os.OpenFile("/dev/pts/"+strconv.Itoa(n), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tty.Close() })
	return tty
}

// Only --from chooses the template: the name of a task never does.
func TestTaskCreate(t *testing.T) {
	t.Setenv(envHome, t.TempDir())
	t.Chdir(t.TempDir())
	if out, err := typed(t, "", "init"); err != nil {
		t.Fatal(err, out)
	}
	old := os.Stdin
	os.Stdin = terminal(t)
	defer func() { os.Stdin = old }()
	// An editor that leaves what it was given, and one more line.
	editor := filepath.Join(t.TempDir(), "editor")
	if err := os.WriteFile(editor, []byte("#!/bin/sh\necho '# edited' >> \"$1\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", editor)
	t.Setenv("VISUAL", "")
	for _, c := range []struct {
		args string
		file string
		from bool
	}{
		{"nginx", "tasks/nginx.yaml", false},
		{"web/site --from nginx", "tasks/web/site.yaml", true},
	} {
		cmd := root()
		cmd.SetArgs(strings.Fields("task create " + c.args))
		if err := cmd.ExecuteContext(t.Context()); err != nil {
			t.Fatal(c.args, err)
		}
		text, err := os.ReadFile(c.file)
		if err != nil || strings.Contains(string(text), "nginx -t") != c.from || !strings.Contains(string(text), "# edited") {
			t.Errorf("%s: %v\n%s", c.args, err, text)
		}
	}
	if _, err := typed(t, "", "task", "create", "x", "--from", "nope"); err == nil {
		t.Error("there is no such template")
	}
}
