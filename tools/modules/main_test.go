package main

import (
	"crypto/rand"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aead.dev/minisign"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/update"
)

func puts(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(text), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
}

// source is a repository with one module and a package that it uses.
func source(t *testing.T, version, said string) string {
	t.Helper()
	gomod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	line := ""
	for l := range strings.Lines(string(gomod)) {
		if strings.HasPrefix(l, "go ") {
			line = l
		}
	}
	dir := t.TempDir()
	puts(t, dir, map[string]string{
		"go.mod":                "module example.test/x\n\n" + line,
		"sdk/sdk.go":            "package sdk\n\nfunc Say() { println(\"" + said + "\") }\n",
		"modules/a/main.go":     "package main\n\nimport \"example.test/x/sdk\"\n\nfunc main() { sdk.Say() }\n",
		"modules/a/module.yaml": "module: a\nversion: " + version + "\ndescription: It says something\nrun: a\ncheck: true\n",
	})
	return dir
}

func TestWhatChangedNeedsANewVersion(t *testing.T) {
	base := source(t, "1.0.9", "one")
	if err := compare(t.Context(), base, source(t, "1.0.9", "one"), false); err != nil {
		t.Error("the same source in another place:", err)
	}
	// Only the shared package changed.
	other := source(t, "1.0.9", "two")
	if err := compare(t.Context(), base, other, false); err == nil || !strings.Contains(err.Error(), "make raise-modules") {
		t.Error(err)
	}
	if err := compare(t.Context(), base, source(t, "1.0.8", "two"), false); err == nil {
		t.Error("an older version")
	}
	if err := compare(t.Context(), base, other, true); err != nil {
		t.Error(err)
	}
	if text, err := os.ReadFile(filepath.Join(other, "modules/a/module.yaml")); err != nil || !strings.Contains(string(text), "\nversion: 1.0.10\n") {
		t.Errorf("%s %v", text, err)
	}
	if err := compare(t.Context(), base, other, false); err != nil {
		t.Error(err)
	}
	if err := compare(t.Context(), t.TempDir(), other, false); err == nil {
		t.Error("a base that is not a repository")
	}
}

func key(t *testing.T) minisign.PrivateKey {
	t.Helper()
	public, private, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	text, err := public.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	before := update.Key
	update.Key = string(text)
	t.Cleanup(func() { update.Key = before })
	return private
}

func TestNextList(t *testing.T) {
	one, err := build(t.Context(), source(t, "1.0.0", "one"))
	if err != nil {
		t.Fatal(err)
	}
	two, err := build(t.Context(), source(t, "1.1.0", "two"))
	if err != nil {
		t.Fatal(err)
	}
	sent := map[string][]byte{"a-1.0.0.tar.gz": one[0].archive, "a-1.1.0.tar.gz": two[0].archive}
	where := map[string]string{"a-1.0.0.tar.gz": "modules-1", "a-1.1.0.tar.gz": "modules-2"}
	published := func(release, file string) ([]byte, error) { return sent[file], nil }
	made := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	first, news, err := next(official.List{}, one, nil, where, published, made)
	if err != nil || len(news) != 3 {
		t.Fatal(news, err)
	}
	if _, news, err := next(first, one, nil, where, published, made.Add(time.Hour)); err != nil || len(news) != 0 {
		t.Error("nothing changed:", news, err)
	}
	second, _, err := next(first, two, map[string]map[string]string{"a": {"1.0.0": "it loses files"}}, where, published, made.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	m, _ := second.Find("a")
	old, ok := m.Exactly("1.0.0")
	if latest, _ := m.Latest(); !ok || old.Defect == "" || old.Release != "modules-1" || latest.Version.Version != "1.1.0" || latest.Release != "modules-2" {
		t.Errorf("%+v", m)
	}
	if m, _ := first.Find("a"); m.Versions[0].Defect != "" || len(m.Versions) != 1 {
		t.Error("the list of before changed")
	}
	if l, _, err := next(second, nil, map[string]map[string]string{"a": {"1.0.0": "it loses files"}}, where, published, made.Add(2*time.Hour)); err != nil || len(l.Modules) != 1 {
		t.Error("a module that is gone from the source stays for who has it:", err)
	}

	for name, try := range map[string]func() error{
		"another content of the same version": func() error {
			x := []built{one[0]}
			x[0].archive = two[0].archive
			_, _, err := next(first, x, nil, where, published, made.Add(time.Hour))
			return err
		},
		"GitHub has another one": func() error {
			_, _, err := next(first, two, nil, where, func(string, string) ([]byte, error) { return []byte("x"), nil }, made.Add(time.Hour))
			return err
		},
		"GitHub does not have it": func() error {
			_, _, err := next(first, two, nil, nil, published, made.Add(time.Hour))
			return err
		},
		"an older version": func() error {
			_, _, err := next(second, one[:0:0], map[string]map[string]string{"a": {"9.0.0": "x"}}, where, published, made.Add(2*time.Hour))
			return err
		},
		"a clock that went back": func() error {
			_, _, err := next(first, two, nil, where, published, made)
			return err
		},
	} {
		if try() == nil {
			t.Error(name)
		}
	}
}

// From the source to what somebody without internet installs.
func TestPack(t *testing.T) {
	all, err := build(t.Context(), source(t, "1.0.0", "one"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := write(dir, all); err != nil {
		t.Fatal(err)
	}
	private := key(t)
	read := func(_, file string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, file)) }
	l, _, err := next(official.List{}, all, nil, map[string]string{"a-1.0.0.tar.gz": "modules-1"}, read, time.Now().UTC().Truncate(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(sign(private, dir, l), pack(t.Context(), dir)); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(dir, official.Everything))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p, err := official.OpenPackage(f)
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.Signed.Read()
	if err != nil {
		t.Fatal(err)
	}
	m, _ := got.Find("a")
	pick, _ := m.Latest()
	if modules, err := p.Take([]official.Pick{pick}); err != nil || modules["a"].Version != "1.0.0" || len(modules["a"].Files) != 3 {
		t.Error(modules, err)
	}

	// Another key signed it.
	key(t)
	if err := pack(t.Context(), dir); !errors.Is(err, official.ErrUntrusted) {
		t.Error(err)
	}
}

// What only exists to try things is never in what is published.
func TestReleasesAreNotATry(t *testing.T) {
	out, err := exec.Command("git", "-C", "../..", "grep", "-lE", "tags[ =]+['\"]?trial|\"-tags\"").Output()
	if err != nil {
		t.Skip("this is not a copy of the repository")
	}
	for f := range strings.FieldsSeq(string(out)) {
		if f != "tools/modules/try.go" && f != "tools/modules/main_test.go" {
			t.Errorf("%s builds the cops that trusts another key", f)
		}
	}
}

// The list goes on from the last one even when the key that signed it was lost.
func TestListOfAKeyOfBefore(t *testing.T) {
	signed := func(k minisign.PrivateKey) official.Signed {
		text := []byte(`{"made":"2026-12-01T10:00:00Z","modules":[]}`)
		return official.Signed{Text: string(text), Signature: string(minisign.SignWithComments(k, text, "capiops modules 2026-12-01T10:00:00Z", ""))}
	}
	now, lost, stranger := key(t), key(t), key(t)
	public := func(k minisign.PrivateKey) string { return k.Public().(minisign.PublicKey).String() }
	update.Key = public(now)
	for name, c := range map[string]struct {
		by        minisign.PrivateKey
		again, ok bool
	}{"the key of now": {now, false, true}, "the lost one": {lost, true, true}, "of somebody else": {stranger, false, false}} {
		last, again, err := readLast(signed(c.by), []string{public(lost)})
		if (err == nil) != c.ok || again != c.again || c.ok == last.Made.IsZero() {
			t.Errorf("%s: %v %v %v", name, last, again, err)
		}
	}
	if _, err := signed(lost).Read(); err == nil {
		t.Error("the program itself took a list of the lost key")
	}
}
