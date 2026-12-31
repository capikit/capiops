package main

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aead.dev/minisign"
)

func TestSign(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	pub, priv, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := minisign.EncryptKey("the password", priv)
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("key", string(sealed))
	t.Setenv("CAPIKIT_RELEASE_KEY", filepath.Join(dir, "key"))
	// Opening a key is slow on purpose: once with each password.
	with := func(password string) error {
		return run([]string{"v1.2.3", "sums", "sh", "-c", "echo hello > sums"}, func(string) (string, error) { return password, nil })
	}
	has := func(err error, want string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v, not %q", err, want)
		}
	}
	has(run([]string{"1.2", "sums", "true"}, nil), "use:")
	has(with("wrong"), "not the password")
	write(installer, `KEY="${CAPIOPS_PUBLIC_KEY:-another}"`)
	has(sign(priv, "v1.2.3", "sums", []string{"true"}), "not the one that")
	write(installer, `KEY="${CAPIOPS_PUBLIC_KEY:-`+pub.String()+`}"`)
	has(sign(priv, "v1.2.3", "sums", []string{"false"}), "nothing was signed")
	if _, err := os.Stat("sums.minisig"); err == nil {
		t.Error("signed without the check")
	}
	// The list of the modules says what it is, and nothing else is signed as one.
	write("list", `{"made":"2026-05-01T10:00:00Z","modules":[{"name":"a"}]}`)
	write("other", "00  capiops_linux_amd64\n")
	password := func(string) (string, error) { return "the password", nil }
	has(run([]string{"modules", "other"}, password), "not a list of modules")
	if err := run([]string{"modules", "list"}, password); err != nil {
		t.Fatal(err)
	}
	if sig, err := os.ReadFile("list.minisig"); err != nil || !strings.Contains(string(sig), "trusted comment: capiops modules 2026-05-01T10:00:00Z\n") {
		t.Errorf("%v\n%s", err, sig)
	}
	if err := with("the password"); err != nil {
		t.Fatal(err)
	}
	sig, err := os.ReadFile("sums.minisig")
	if err != nil || !minisign.Verify(pub, []byte("hello\n"), sig) || !strings.Contains(string(sig), "trusted comment: capiops v1.2.3\n") {
		t.Errorf("%v\n%s", err, sig)
	}
}

// A new key signs what the installer and the program take, and never replaces
// another one.
func TestNew(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("CAPIKIT_RELEASE_KEY", filepath.Join("home", "release.key"))
	for _, dir := range []string{filepath.Dir(installer), filepath.Dir(program)} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(installer, []byte("A=1\nKEY=\"${CAPIOPS_PUBLIC_KEY:-old}\"\nB=2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	as := func(password string) func(string) (string, error) {
		return func(string) (string, error) { return password, nil }
	}
	if err := run([]string{"new"}, as("short")); err == nil {
		t.Error("a weak password")
	}
	if err := run([]string{"new"}, as("a long enough password")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat("home/release.key"); err != nil || info.Mode().Perm() != 0o600 {
		t.Error(info, err)
	}
	script, _ := os.ReadFile(installer)
	text, _ := os.ReadFile(program)
	var pub minisign.PublicKey
	if err := pub.UnmarshalText(text); err != nil || string(script) != "A=1\nKEY=\"${CAPIOPS_PUBLIC_KEY:-"+pub.String()+"}\"\nB=2\n" {
		t.Errorf("%v\n%s", err, script)
	}
	if err := run([]string{"v1.2.3", "sums", "sh", "-c", "echo hello > sums"}, as("a long enough password")); err != nil {
		t.Error(err)
	}
	before, _ := os.ReadFile("home/release.key")
	if err := run([]string{"new"}, as("a long enough password")); err == nil || !strings.Contains(err.Error(), "already a key") {
		t.Error(err)
	}
	if after, _ := os.ReadFile("home/release.key"); string(after) != string(before) {
		t.Error("the key was replaced")
	}
}
