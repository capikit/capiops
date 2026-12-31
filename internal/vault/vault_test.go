package vault

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/capikit/capiops/internal/store"
)

// open opens a home and one project of it, as another program would.
func open(t *testing.T, dir, password string) *Project {
	t.Helper()
	h, err := store.OpenHome(filepath.Join(dir, "home.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	t.Setenv(EnvPassword, password)
	v, err := New(h, "")
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv(EnvPassword) != "" {
		t.Error("the password stayed in the environment")
	}
	return v.Of(project(t, dir, "one"))
}

func project(t *testing.T, dir, name string) *store.Store {
	t.Helper()
	s, err := store.Open(filepath.Join(dir, name+".db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestVault(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	v := open(t, dir, "")
	if err := v.Set(ctx, "a", "valor-secreto", ""); !errors.Is(err, ErrNoVault) {
		t.Errorf("no vault: %v", err)
	}
	if err := v.Create(ctx, "curta"); !errors.Is(err, ErrShort) {
		t.Errorf("short password: %v", err)
	}
	if err := v.Create(ctx, "senha mestra um"); err != nil {
		t.Fatal(err)
	}
	if err := v.Create(ctx, "senha mestra dois"); !errors.Is(err, ErrExists) {
		t.Errorf("second vault: %v", err)
	}
	if err := v.Set(ctx, "a", "valor-secreto", ""); err != nil {
		t.Fatal(err)
	}

	if _, err := open(t, dir, "").Get(ctx, "a"); !errors.Is(err, ErrLocked) {
		t.Errorf("locked: %v", err)
	}
	if _, err := open(t, dir, "senha mestra errada").Get(ctx, "a"); !errors.Is(err, ErrPassword) {
		t.Errorf("wrong password: %v", err)
	}
	again := open(t, dir, "senha mestra um")
	if got, err := again.Get(ctx, "a"); err != nil || got != "valor-secreto" {
		t.Errorf("%q, %v", got, err)
	}
	// One password opens every project, and each one has its own key.
	two := again.Of(project(t, dir, "two"))
	if err := two.Set(ctx, "a", "other", ""); err != nil {
		t.Fatal(err)
	}
	was, sealed, _ := again.store.Secret(ctx, "a")
	if _, err := two.Unseal(ctx, sealed, "secret:a"); err == nil {
		t.Error("a project opened what is of another")
	}
	if err := again.ChangePassword(ctx, "senha mestra dois"); err != nil {
		t.Fatal(err)
	}
	if _, err := open(t, dir, "senha mestra um").Get(ctx, "a"); !errors.Is(err, ErrPassword) {
		t.Errorf("old password: %v", err)
	}
	last := open(t, dir, "senha mestra dois")
	if got, err := last.Get(ctx, "a"); err != nil || got != "valor-secreto" {
		t.Errorf("%q, %v", got, err)
	}
	if got, err := last.Of(project(t, dir, "two")).Get(ctx, "a"); err != nil || got != "other" {
		t.Errorf("the other project, after another password: %q, %v", got, err)
	}

	// A sealed value does not work under another name.
	was.Name = "b"
	_ = again.store.SetSecret(ctx, *was, sealed, nil)
	if _, err := again.Get(ctx, "b"); err == nil {
		t.Error("a moved secret was opened")
	}
	all, _ := filepath.Glob(filepath.Join(dir, "*.db*"))
	if len(all) < 3 {
		t.Error(all)
	}
	for _, name := range all {
		b, _ := os.ReadFile(name)
		if bytes.Contains(b, []byte("valor-secreto")) {
			t.Errorf("%s has the secret in the clear", name)
		}
		if info, err := os.Stat(name); err == nil && info.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v", name, info.Mode())
		}
	}
}

// A project goes to another vault with what it has, and leaves the one before.
func TestMoveTo(t *testing.T) {
	ctx, here, there := t.Context(), t.TempDir(), t.TempDir()
	from, to := open(t, here, ""), open(t, there, "")
	if err := errors.Join(from.Create(ctx, "a long password"), to.Create(ctx, "another password"), from.Set(ctx, "a", "x", "")); err != nil {
		t.Fatal(err)
	}
	if _, err := to.Of(from.store).Get(ctx, "a"); err == nil {
		t.Error("opened by the wrong vault")
	}
	if err := from.MoveTo(ctx, to.Vault); err != nil {
		t.Fatal(err)
	}
	if got, err := to.Of(from.store).Get(ctx, "a"); err != nil || got != "x" {
		t.Errorf("%q %v", got, err)
	}
	if _, err := from.Vault.Of(from.store).Get(ctx, "a"); err == nil {
		t.Error("the vault before still opens it")
	}
}

func TestPasswordFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "password")
	if err := os.WriteFile(file, []byte("a long password\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvPassword, "")
	t.Setenv(EnvFile, file)
	if got, err := FromEnv(); err != nil || got != "a long password" {
		t.Errorf("%q %v", got, err)
	}
	t.Setenv(EnvFile, file+"x")
	if _, err := FromEnv(); err == nil {
		t.Error("a file that does not exist")
	}
}
