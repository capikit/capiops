package app

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/backup"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/vault"
)

const (
	master = "the master password"
	ofFile = "the one of the backup"
)

// at opens a home as another program, or the same one after it started again.
func at(t *testing.T, dir string, serve bool) *Home {
	t.Helper()
	h, err := OpenHome(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	if serve {
		if err := h.Vault.Serve(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	return h
}

func keep(t *testing.T, h *Home, name, value string) {
	t.Helper()
	a, err := h.Project(name)
	if err == nil {
		err = a.Vault.Set(t.Context(), "s", value, "")
	}
	if err != nil {
		t.Fatal(err)
	}
}

func kept(t *testing.T, h *Home, name string) (string, error) {
	t.Helper()
	a, err := h.Project(name)
	if err != nil {
		t.Fatal(err)
	}
	return a.Vault.Get(t.Context(), "s")
}

func status(t *testing.T, h *Home) vault.Status {
	t.Helper()
	st, err := h.Vault.Status(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestServerOpensAlone(t *testing.T) {
	dir := t.TempDir()
	h := at(t, dir, true)
	if st := status(t, h); st != (vault.Status{Exists: true, Open: true, Alone: true}) {
		t.Fatalf("%+v", st)
	}
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	keep(t, h, "shop", "secret")
	key := filepath.Join(dir, files.Private, files.ServerKey)
	if info, err := os.Stat(key); err != nil || info.Mode().Perm() != 0o600 {
		t.Error(info, err)
	}
	// It started again, and nobody typed anything. Also another program there.
	for _, serve := range []bool{true, false} {
		if v, err := kept(t, at(t, dir, serve), "shop"); v != "secret" {
			t.Error(serve, v, err)
		}
	}
	if err := h.Vault.ChangePassword(t.Context(), master); !errors.Is(err, vault.ErrAlone) {
		t.Error("it got a master password:", err)
	}

	// Who has only the data does not open it, and nothing makes another key.
	if err := os.Rename(key, key+".away"); err != nil {
		t.Fatal(err)
	}
	lost := at(t, dir, false)
	if _, err := kept(t, lost, "shop"); !errors.Is(err, vault.ErrServer) {
		t.Error("without the key:", err)
	}
	if st := status(t, lost); st.Open || !st.Alone {
		t.Errorf("%+v", st)
	}
	if err := lost.Vault.Serve(t.Context()); !errors.Is(err, vault.ErrKey) {
		t.Error(err)
	}
	if _, err := os.Stat(key); !errors.Is(err, os.ErrNotExist) {
		t.Error("it made another key, that opens nothing")
	}

	// systemd gives the key in a directory of its own.
	creds := t.TempDir()
	text, err := os.ReadFile(key + ".away")
	if err == nil {
		err = os.WriteFile(filepath.Join(creds, vault.Credential), text, 0o400)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CREDENTIALS_DIRECTORY", creds)
	if v, err := kept(t, at(t, dir, true), "shop"); v != "secret" {
		t.Error(v, err)
	}
	if os.Getenv("CREDENTIALS_DIRECTORY") != "" {
		t.Error("the programs of the tasks would know where the key is")
	}
}

// A server that had a master password asks for it only once more.
func TestServerThatHadPassword(t *testing.T) {
	for name, env := range map[string]string{"typed": "", "of the environment": master} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			h := at(t, dir, false)
			if err := errors.Join(h.Vault.Create(t.Context(), master), h.Create("shop", "")); err != nil {
				t.Fatal(err)
			}
			keep(t, h, "shop", "secret")
			t.Setenv(vault.EnvPassword, env)
			h = at(t, dir, true)
			if env == "" {
				if st := status(t, h); st.Open || st.Alone {
					t.Fatalf("%+v", st)
				}
				if err := h.Vault.Open(t.Context(), "another password"); !errors.Is(err, vault.ErrPassword) {
					t.Error(err)
				}
				if err := h.Vault.Open(t.Context(), master); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv(vault.EnvPassword, "")
			if v, err := kept(t, at(t, dir, true), "shop"); v != "secret" {
				t.Error(v, err)
			}
		})
	}
}

func TestBackupOfServer(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	h := at(t, dir, true)
	for _, name := range []string{"shop", "blog"} {
		if err := h.Create(name, ""); err != nil {
			t.Fatal(err)
		}
		keep(t, h, name, "secret of "+name)
	}
	save(t, filepath.Join(dir, ".ssh", "id_ed25519"), "the key of the hosts")
	if _, err := h.Backup(ctx, "", ""); !errors.Is(err, vault.ErrLocked) {
		t.Error("without a password:", err)
	}
	if _, err := h.Backup(ctx, "short", ""); !errors.Is(err, vault.ErrShort) {
		t.Error(err)
	}
	all, err := h.Backup(ctx, ofFile, "")
	if err != nil {
		t.Fatal(err)
	}
	defer all.Close()

	// What opens this computer, and the others, does not leave.
	out := t.TempDir()
	if err := backup.Extract(all, ofFile, out); err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(out, func(path string, _ os.DirEntry, err error) error {
		if strings.Contains(path, ".ssh") || filepath.Base(path) == files.ServerKey {
			t.Error("in the backup:", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	bring := func(to *Home, from *Backup, whole bool) {
		t.Helper()
		b := from.ReadCloser.(io.ReadSeeker)
		if _, err := b.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		if r, err := to.Restore(context.Background(), b, ofFile, ""); err != nil || r.Whole != whole {
			t.Fatal(r, err)
		}
	}
	// In a new server, which has its own key.
	other := t.TempDir()
	bring(at(t, other, true), all, true)
	again := at(t, other, true)
	if v, err := kept(t, again, "blog"); v != "secret of blog" || !status(t, again).Alone {
		t.Error(v, err)
	}
	// In a computer, where the password of the file is the master password.
	pc := t.TempDir()
	bring(at(t, pc, false), all, true)
	mine := at(t, pc, false)
	if st := status(t, mine); st.Alone || st.Open {
		t.Errorf("%+v", st)
	}
	if err := mine.Vault.Open(ctx, ofFile); err != nil {
		t.Fatal(err)
	}
	if v, err := kept(t, mine, "shop"); v != "secret of shop" {
		t.Error(v, err)
	}
	// Only one, in a server that is in use, and from a computer to it.
	one, err := h.Backup(ctx, ofFile, "shop")
	if err != nil {
		t.Fatal(err)
	}
	defer one.Close()
	used := at(t, t.TempDir(), true)
	if err := used.Create("other", ""); err != nil {
		t.Fatal(err)
	}
	bring(used, one, false)
	if v, err := kept(t, used, "shop"); v != "secret of shop" {
		t.Error(v, err)
	}
}

// Each backup takes a lot of memory, so the second waits for the first.
func TestBackupsTakeTurns(t *testing.T) {
	h := at(t, t.TempDir(), true)
	done, err := h.turn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	soon, stop := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer stop()
	if _, err := h.Backup(soon, ofFile, ""); !errors.Is(err, context.DeadlineExceeded) {
		t.Error("two at once:", err)
	}
	if _, err := h.Restore(soon, strings.NewReader(""), ofFile, ""); !errors.Is(err, context.DeadlineExceeded) {
		t.Error("two at once:", err)
	}
	done()
	b, err := h.Backup(t.Context(), ofFile, "")
	if err != nil {
		t.Fatal(err)
	}
	_ = b.Close()
}
