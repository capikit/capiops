package remote

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/proto"
)

// lab is a computer with its own temporary directory, where the real
// bootstrap and the real helper run. Run `make helpers` before.
type lab struct {
	t   *testing.T
	tmp string
}

func newLab(t *testing.T) lab {
	tmp := t.TempDir()
	if err := os.Chmod(tmp, 0o777|os.ModeSticky); err != nil {
		t.Fatal(err)
	}
	before := places
	places = `"` + tmp + `"`
	t.Cleanup(func() { places = before })
	return lab{t, tmp}
}

func (s lab) kept() string {
	return filepath.Join(s.tmp, fmt.Sprintf("%s%d", proto.KeepPrefix, os.Getuid()))
}

// open says whether the helper had to be sent.
func (s lab) open(keep bool) (sent bool) {
	s.t.Helper()
	var said strings.Builder
	c, err := Open(s.t.Context(), &project.Host{Name: "a"}, Options{
		Keep:  keep,
		Trace: func(f string, a ...any) { fmt.Fprintf(&said, f+"\n", a...) },
		Command: func(ctx context.Context, _ *project.Host, script string) *exec.Cmd {
			return exec.CommandContext(ctx, "sh", "-c", script)
		},
	})
	if err != nil {
		s.t.Fatal(err, said.String())
	}
	if err := c.Close(); err != nil {
		s.t.Fatal(err)
	}
	return strings.Contains(said.String(), "sent the helper")
}

func (s lab) files() (names []string) {
	s.t.Helper()
	err := filepath.WalkDir(s.tmp, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, path)
		}
		return err
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return names
}

func TestHelperStays(t *testing.T) {
	s := newLab(t)
	if !s.open(true) || s.open(true) {
		t.Fatal("only the first one sends it")
	}
	files := s.files()
	if len(files) != 1 || filepath.Dir(files[0]) != s.kept() {
		t.Fatal(files)
	}
	info, err := os.Stat(s.kept())
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Error(info.Mode(), err)
	}

	// Another program in its place is never run.
	ran := filepath.Join(t.TempDir(), "ran")
	other := files[0] + ".other" // the one there can still be closing, and nobody writes in a program that runs
	if err := errors.Join(os.WriteFile(other, []byte("#!/bin/sh\ntouch "+ran+"\n"), 0o700), os.Rename(other, files[0])); err != nil {
		t.Fatal(err)
	}
	if !s.open(true) || s.open(true) {
		t.Error("a different one has to be replaced")
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("what was not the helper has run")
	}

	// A version of long ago goes away with the next one that comes, and one of
	// today may be of another computer.
	old, recent := filepath.Join(s.kept(), "old"), filepath.Join(s.kept(), "recent")
	for _, f := range []string{old, recent} {
		if err := os.WriteFile(f, nil, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-49 * time.Hour)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(files[0]); err != nil {
		t.Fatal(err)
	}
	s.open(true)
	if got := s.files(); len(got) != 2 || got[0] != files[0] && got[1] != files[0] {
		t.Error(got)
	}

	if !s.open(false) || len(s.files()) != 0 {
		t.Error("without keeping, nothing stays, not even the one that was there")
	}
}

// Where somebody else could change the helper, it is used once and deleted.
func TestHelperStaysOnlyWhereItIsSafe(t *testing.T) {
	for name, prepare := range map[string]func(s lab) error{
		"a link":               func(s lab) error { return os.Symlink(s.t.TempDir(), s.kept()) },
		"a file":               func(s lab) error { return os.WriteFile(s.kept(), nil, 0o600) },
		"a place of everybody": func(s lab) error { return os.Chmod(s.tmp, 0o777) },
	} {
		t.Run(name, func(t *testing.T) {
			s := newLab(t)
			if err := prepare(s); err != nil {
				t.Fatal(err)
			}
			if !s.open(true) || !s.open(true) {
				t.Error("it was kept")
			}
			for _, f := range s.files() {
				if f != s.kept() {
					t.Error("left behind:", f)
				}
			}
		})
	}
}

// A user cannot leave a directory for root to use.
func TestRootDoesNotUseTheHelperOfAnother(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	s := newLab(t)
	s.open(true)
	helper := s.files()[0]
	if err := os.Chown(s.kept(), 1000, 1000); err != nil {
		t.Fatal(err)
	}
	if !s.open(true) || !s.open(true) {
		t.Error("the directory of another user was used")
	}
	if err := os.Chown(s.kept(), 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(helper, 1000, 1000); err != nil {
		t.Fatal(err)
	}
	if !s.open(true) || s.open(true) {
		t.Error("the file of another user has to be replaced")
	}
}

// fakeSSH puts in the PATH an ssh made of this script.
func fakeSSH(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
}

// shortDir is one where a socket fits.
func shortDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "s")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func TestShare(t *testing.T) {
	fakeSSH(t, `case "$*" in *mine*) echo "controlpath /x/%C";; *) echo "controlmaster false";; esac`)
	dir := shortDir(t)
	ask := func(s Share, h project.Host) string { return s.socket(t.Context(), &h, Options{}) }
	base := Share{Seconds: 60, Dir: dir, Scope: "/one"}
	host := project.Host{Name: "a", Address: "192.0.2.1"}
	first := ask(base, host)
	if first == "" || first != ask(base, host) {
		t.Fatal("the same host has the same connection", first)
	}

	other := base
	other.Scope = "/two"
	password, user := host, host
	password.Access.Password, user.User = "x", "ana"
	for name, got := range map[string]string{
		"another project": ask(other, host), "another password": ask(base, password), "another user": ask(base, user),
	} {
		if got == "" || got == first {
			t.Errorf("%s shares the connection", name)
		}
	}

	own := host
	own.Address = "mine"
	off := base
	off.Seconds = 0
	long := base
	long.Dir = filepath.Join(dir, strings.Repeat("x", 90))
	for name, got := range map[string]string{
		"the ssh config has its own": ask(base, own), "0 seconds": ask(off, host), "a name that is too long": ask(long, host),
	} {
		if got != "" {
			t.Errorf("%s: %s", name, got)
		}
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := ask(base, host); got != "" {
		t.Error("others can see that directory")
	}
}

// An open connection that died is left, and another one is made.
func TestShareDied(t *testing.T) {
	newLab(t)
	mark := filepath.Join(t.TempDir(), "left")
	fakeSSH(t, `case "$*" in
-G*) exit 0;;
*"-O stop"*) : >`+mark+`; exit 0;;
esac
[ -e `+mark+` ] || exit 255
for last; do :; done
exec sh -c "$last"
`)
	h := &project.Host{Name: "a", Address: "192.0.2.1"}
	o := Options{Share: Share{Seconds: 60, Dir: shortDir(t)}}
	l, err := net.Listen("unix", o.Share.socket(t.Context(), h, o))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	c, err := Open(t.Context(), h, o)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Error(err)
	}
}

// A host that lets us in and says nothing more does not hold the execution.
func TestShellThatHangs(t *testing.T) {
	before := slow
	slow = 200 * time.Millisecond
	t.Cleanup(func() { slow = before })
	_, err := Open(t.Context(), &project.Host{Name: "a"}, Options{
		Command: func(ctx context.Context, _ *project.Host, _ string) *exec.Cmd {
			return exec.CommandContext(ctx, "sh", "-c", "echo "+proto.Open+"; exec sleep 60")
		},
	})
	if err == nil || !strings.Contains(err.Error(), "did not answer") {
		t.Error(err)
	}
}

// The connection that was left open for others ends too, or each execution would
// leave one more ssh waiting for that shell.
func TestShellThatHangsIsNotShared(t *testing.T) {
	before := slow
	slow = 200 * time.Millisecond
	t.Cleanup(func() { slow = before })
	mark := filepath.Join(t.TempDir(), "ended")
	fakeSSH(t, `case "$*" in
-G*) exit 0;;
*"-O exit"*) : >`+mark+`; exit 0;;
esac
echo `+proto.Open+`
exec sleep 60
`)
	o := Options{Share: Share{Seconds: 60, Dir: shortDir(t)}}
	if _, err := Open(t.Context(), &project.Host{Name: "a", Address: "192.0.2.1"}, o); err == nil {
		t.Error("it opened")
	}
	if _, err := os.Stat(mark); err != nil {
		t.Error("ssh stays there:", err)
	}
}
