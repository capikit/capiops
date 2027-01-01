package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"aead.dev/minisign"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/update"
)

// The program and the installer trust the same key, where the tool looks for it.
func TestOneKeyEverywhere(t *testing.T) {
	tool := tool()
	public, err := tool.Program.PublicKey("")
	if err != nil {
		t.Fatal(err)
	}
	if text, err := os.ReadFile(filepath.Join("../..", tool.PublicKey)); err != nil || string(text) != update.Key {
		t.Errorf("%s is not the key of the program: %v", tool.PublicKey, err)
	}
	for _, p := range tool.AlsoIn {
		text, err := os.ReadFile(filepath.Join("../..", p.File))
		if err != nil {
			t.Fatal(err)
		}
		all := regexp.MustCompile(p.Pattern).FindAllStringSubmatch(string(text), -1)
		if len(all) != 1 || all[0][1] != public.String() {
			t.Errorf("%s has %q, and the program %s", p.File, all, public)
		}
	}
}

// What publishes the list only replaces the file that has all the modules.
func TestOnlyOneFileIsReplaced(t *testing.T) {
	if l := tool().Lists; len(l) != 1 || !slices.Equal(l[0].Replace, []string{official.Everything}) {
		t.Errorf("%+v", l)
	}
}

func TestListModules(t *testing.T) {
	dir := t.TempDir()
	write := ""
	run := func(_ context.Context, args ...string) (string, error) {
		if got := strings.Join(args, " "); got != "go run ./tools/modules list dist/modules" {
			t.Errorf("not expected: %s", got)
		}
		if write == "broken" {
			return "", errors.New(write)
		}
		if write != "" {
			return "new", errors.Join(os.MkdirAll(filepath.Join(dir, folder), 0o755), os.WriteFile(filepath.Join(dir, folder, textFile), []byte(write), 0o644))
		}
		return "nothing changed", nil
	}
	if text, said, err := listModules(t.Context(), dir, run); text != nil || said != "nothing changed" || err != nil {
		t.Error(text, said, err)
	}
	write = "broken"
	if _, _, err := listModules(t.Context(), dir, run); err == nil {
		t.Error("it did not work, and no error")
	}
	write = "the list"
	if text, said, err := listModules(t.Context(), dir, run); string(text) != write || said != "new" || err != nil {
		t.Error(text, said, err)
	}
}

func TestSignModules(t *testing.T) {
	public, private, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := public.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	before := update.Key
	update.Key = string(key)
	t.Cleanup(func() { update.Key = before })

	dir, out := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, folder), 0o755); err != nil {
		t.Fatal(err)
	}
	text, err := json.Marshal(official.List{Made: time.Now().UTC().Truncate(time.Second), Modules: []official.Listed{{Name: "a",
		Versions: []official.Version{{Version: "1.0.0", Release: "modules-1", SHA256: strings.Repeat("a", 64), Size: 1, Files: strings.Repeat("b", 64)}}}}})
	if err != nil {
		t.Fatal(err)
	}
	run := func(_ context.Context, args ...string) (string, error) {
		if got := strings.Join(args, " "); got != "go run ./tools/modules pack dist/modules" {
			t.Errorf("not expected: %s", got)
		}
		signature, err := os.ReadFile(filepath.Join(dir, folder, textFile+".minisig"))
		if err != nil {
			return "", err
		}
		// With the comment that who installs asks for, and of the key of the program.
		if _, err := official.Read(text, signature); err != nil {
			t.Error(err)
		}
		return "", errors.Join(os.WriteFile(filepath.Join(dir, folder, official.Everything), []byte("all"), 0o644),
			os.WriteFile(filepath.Join(dir, folder, official.ListFile), []byte("signed"), 0o644))
	}
	signed, err := signModules(t.Context(), dir, out, run, text, private)
	if all, _ := os.ReadFile(filepath.Join(out, official.Everything)); err != nil || string(signed) != "signed" || string(all) != "all" {
		t.Errorf("%s, %s, %v", signed, all, err)
	}
	for _, other := range []string{"", "{}", "abc  capiops_linux_amd64\n"} {
		if _, err := signModules(t.Context(), dir, out, run, []byte(other), private); err == nil {
			t.Errorf("it signed %q as a list of modules", other)
		}
	}
}

// A version is only signed when all that checked its commit ended well.
func TestReady(t *testing.T) {
	for want, runs := range map[string]string{
		"":               `{"total_count":2,"check_runs":[{"name":"test","status":"completed","conclusion":"success"},{"name":"slow","status":"completed","conclusion":"skipped"}]}`,
		"well: slow":     `{"total_count":3,"check_runs":[{"name":"test","status":"in_progress"},{"name":"slow","status":"completed","conclusion":"failure"},{"name":"web","status":"completed","conclusion":"success"}]}`,
		"at work: test":  `{"total_count":1,"check_runs":[{"name":"test","status":"in_progress"}]}`,
		"did not show":   `{"total_count":0,"check_runs":[]}`,
		"could not read": `no`,
	} {
		err := ready(t.Context(), "v9.9.9", func(_ context.Context, path string) ([]byte, error) { return []byte(runs), nil })
		if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", want, err)
		}
	}
	err := ready(t.Context(), "v9.9.9", func(context.Context, string) ([]byte, error) { return nil, errors.New("Not Found") })
	if err == nil || !strings.Contains(err.Error(), "could not find the release v9.9.9") {
		t.Error(err)
	}
}
