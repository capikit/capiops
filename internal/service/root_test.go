package service

import (
	"bytes"
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/capikit/capiops/internal/vault"
)

// The whole life of the service, with programs that only pretend to be the ones of
// systemd. It writes in the real places, so it runs only where there is no systemd:
// in the container of `make test-root`.
func TestRootInstall(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	if _, err := os.Lstat("/etc/systemd"); err == nil {
		t.Skip("this is a real computer")
	}
	ctx, tmp := t.Context(), t.TempDir()
	t.Setenv("PATH", tmp+":"+os.Getenv("PATH"))
	put := func(path, text string) {
		t.Helper()
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(text), 0o755)); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	put(filepath.Dir(unit)+"/.keep", "")
	put(tmp+"/systemctl", "#!/bin/sh\necho \"$*\" >> "+tmp+"/calls\n")
	put(tmp+"/useradd", "#!/bin/sh\necho '"+Name+":x:990:990::"+Dir+":/usr/sbin/nologin' >> /etc/passwd\n")
	self := tmp + "/cops"
	put(self, "#!/bin/sh\necho one\n")

	var did []string
	prepare := func(want ...string) {
		t.Helper()
		did = nil
		err := Prepare(ctx, self, func(doing, _ string, work func() error) error {
			did = append(did, strings.Fields(doing)[0])
			return work()
		})
		if err != nil || strings.Join(did, " ") != strings.Join(want, " ") {
			t.Fatalf("%v, and not %v: %v", did, want, err)
		}
	}

	// Here nothing can seal a key, so the unit does not ask for one.
	prepare("Copying", "Creating", "Writing")
	if read(Program) != read(self) || read(unit) != text(false) || read(tmp+"/calls") != "daemon-reload\n" {
		t.Error(read(unit), read(tmp+"/calls"))
	}
	for path, want := range map[string]struct {
		mode os.FileMode
		uid  uint32
	}{Program: {0o755, 0}, Dir: {0o700, 990}, unit: {0o644, 0}} {
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if uid := info.Sys().(*syscall.Stat_t).Uid; info.Mode().Perm() != want.mode || uid != want.uid {
			t.Errorf("%s: %v of %d", path, info.Mode(), uid)
		}
	}
	prepare() // again, with nothing new

	// A newer program only takes the place of the old one, and runs as the service.
	put(self, "#!/bin/sh\necho \"$(id -u) $CAPIOPS_HOME $SECRET $*\"\n")
	prepare("Copying")
	t.Setenv("SECRET", "of root")
	var out bytes.Buffer
	if err := Do(ctx, &out, "vault", "init"); err != nil || out.String() != "990 "+Dir+"  vault init\n" {
		t.Errorf("%q %v", out.String(), err)
	}

	// A key that the service could not read is not left there.
	put(tmp+"/systemd-creds", "#!/bin/sh\n[ \"$1\" = decrypt ] && exec cat \"$3\"\nfor last; do :; done\ncat > \"$last\"\n")
	put(tmp+"/systemd-run", "#!/bin/sh\nexit 1\n")
	prepare("Preparing")
	if left, _ := filepath.Glob(key + "*"); len(left) > 0 || read(unit) != text(false) {
		t.Errorf("%v\n%s", left, read(unit))
	}
	put(tmp+"/systemd-run", "#!/bin/sh\ncat "+key+".new\n")
	prepare("Preparing", "Writing")
	info, err := os.Lstat(key)
	if err != nil || info.Mode().Perm() != 0o600 || read(unit) != text(true) || !strings.Contains(text(true), vault.Credential) {
		t.Errorf("%v %v", info, err)
	}
	sealed := read(key)
	// A command of the service opens the vault too, and the key does not stay behind.
	put(self, "#!/bin/sh\ncat \"$CREDENTIALS_DIRECTORY/"+vault.Credential+"\"; stat -c %u:%a \"$CREDENTIALS_DIRECTORY\"\n")
	prepare("Copying")
	out.Reset()
	if err := Do(ctx, &out, "config", "list"); err != nil || out.String() != sealed+"990:700\n" {
		t.Errorf("%q %v", out.String(), err)
	}
	if left, _ := filepath.Glob(inMemory + "/capiops-*"); len(left) > 0 {
		t.Error(left)
	}
	prepare()
	if read(key) != sealed {
		t.Error("the key of the vault changed: what it closed would not open anymore")
	}

	// Uninstalling keeps the data, and the key that opens it.
	put(Dir+"/projects/shop/hosts.yaml", "hosts:\n")
	if err := errors.Join(Start(ctx), Uninstall(ctx)); err != nil || Installed() {
		t.Errorf("%v %v", Installed(), err)
	}
	if read(Dir+"/projects/shop/hosts.yaml") == "" || read(key) != sealed || !strings.HasSuffix(read(tmp+"/calls"), "restart capiops\ndisable --now --quiet capiops\ndaemon-reload\n") {
		t.Error(read(tmp + "/calls"))
	}
	prepare("Writing")

	// What is of something else with the same name is not touched.
	refused := func(want string) {
		t.Helper()
		if err := Prepare(ctx, self, func(_, _ string, work func() error) error { return work() }); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v, and not %q", err, want)
		}
	}
	if err := os.Lchown(Dir, 0, 0); err != nil {
		t.Fatal(err)
	}
	refused(Dir + " is not of the user")
	put("/etc/passwd", strings.ReplaceAll(read("/etc/passwd"), ":"+Dir+":", ":/home/capiops:"))
	if u, err := user.Lookup(Name); err != nil || u.HomeDir != "/home/capiops" {
		t.Fatal(u, err)
	}
	refused("of something else")
}
