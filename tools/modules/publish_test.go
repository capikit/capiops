package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/update"
)

// github takes the place of gh.
type github struct {
	releases map[string][]string
	calls    []string // what changed something
	broken   string   // the command that fails
}

func (g *github) run(_ context.Context, args ...string) (string, error) {
	if args[0] != "gh" {
		return "", fmt.Errorf("not expected: %q", args)
	}
	verb := args[1]
	if verb == "release" {
		verb = args[2]
	}
	if verb == g.broken {
		return "", errors.New("no network")
	}
	if verb == "api" {
		out := ""
		for release, files := range g.releases {
			for _, f := range files {
				out += release + " " + f + "\n"
			}
		}
		return out, nil
	}
	release, rest := args[3], args[4:]
	_, ok := g.releases[release]
	if !ok && verb != "create" {
		return "", errors.New("release not found")
	}
	switch verb {
	case "view":
		return "", nil
	case "create":
		g.releases[release] = nil
	case "upload":
		for _, path := range rest {
			name := filepath.Base(path)
			if slices.Contains(g.releases[release], name) {
				return "", errors.New("it is there already")
			}
			g.releases[release] = append(g.releases[release], name)
		}
	default:
		return "", fmt.Errorf("not expected: %q", args)
	}
	g.calls = append(g.calls, strings.Join(args[2:], " "))
	return "", nil
}

func archives(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		puts(t, dir, map[string]string{name + ".tar.gz": name})
	}
	return dir
}

func full(files int) (names []string) {
	for i := range files {
		names = append(names, fmt.Sprintf("old-1.0.%d.tar.gz", i))
	}
	return names
}

func TestPublish(t *testing.T) {
	g := &github{releases: map[string][]string{"v1.0.0": {"a-1.0.0.tar.gz"}, "modules": {"b-1.0.0.tar.gz"}}}
	dir := archives(t, "a-1.0.0", "b-1.0.0")
	if err := publish(t.Context(), g.run, dir); err != nil {
		t.Fatal(err)
	}
	// The files of a version and of the list are not archives of modules.
	if got := g.releases["modules-1"]; !slices.Equal(got, []string{"a-1.0.0.tar.gz", "b-1.0.0.tar.gz"}) {
		t.Errorf("%q", got)
	}
	if len(g.calls) != 3 || !strings.HasPrefix(g.calls[0], "create modules-1 --prerelease --latest=false --target ") {
		t.Errorf("a release of modules can be taken for the latest version: %q", g.calls)
	}
	for _, c := range g.calls {
		if strings.Contains(c, "--clobber") {
			t.Errorf("an archive is never replaced: %s", c)
		}
	}
	// Again, with one that is new.
	g.calls = nil
	puts(t, dir, map[string]string{"b-1.0.1.tar.gz": "x"})
	if err := publish(t.Context(), g.run, dir); err != nil {
		t.Fatal(err)
	}
	if len(g.calls) != 1 || !strings.HasPrefix(g.calls[0], "upload modules-1 ") || !strings.HasSuffix(g.calls[0], "b-1.0.1.tar.gz") {
		t.Errorf("%q", g.calls)
	}
}

func TestPublishWhenOneIsFull(t *testing.T) {
	g := &github{releases: map[string][]string{"modules-2": full(most - 1), "modules-1": full(most), "modules-x": {"c"}}}
	if err := publish(t.Context(), g.run, archives(t, "a-1.0.0", "b-1.0.0")); err != nil {
		t.Fatal(err)
	}
	if len(g.releases["modules-2"]) != most || !slices.Equal(g.releases["modules-3"], []string{"b-1.0.0.tar.gz"}) {
		t.Errorf("%d, %q", len(g.releases["modules-2"]), g.releases["modules-3"])
	}
}

func TestPublishFails(t *testing.T) {
	dir := archives(t, "a-1.0.0")
	for _, broken := range []string{"api", "view", "create", "upload"} {
		g := &github{releases: map[string][]string{}, broken: broken}
		if err := publish(t.Context(), g.run, dir); err == nil {
			t.Error(broken)
		}
		if broken != "upload" && len(g.calls) > 0 {
			t.Errorf("%s: it changed something: %q", broken, g.calls)
		}
	}
	if err := publish(t.Context(), (&github{}).run, t.TempDir()); err == nil || !strings.Contains(err.Error(), "make modules") {
		t.Error("nothing to send:", err)
	}
}

// The copy of the other commit is made, and nothing of it is left.
func TestSince(t *testing.T) {
	temp := t.TempDir()
	root := source(t, "1.0.0", "one")
	t.Setenv("TMPDIR", temp)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Chdir(root)
	git := func(args ...string) {
		t.Helper()
		if _, err := command(t.Context(), append([]string{"git", "-c", "user.name=Ana", "-c", "user.email=ana@example.com"}, args...)...); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	git("add", ".")
	git("commit", "-q", "-m", "first")
	git("switch", "-q", "-c", "work")
	if err := run(t.Context(), []string{"check", "main"}); err != nil {
		t.Error("nothing changed:", err)
	}
	puts(t, root, map[string]string{"sdk/sdk.go": "package sdk\n\nfunc Say() { println(\"two\") }\n"})
	if err := run(t.Context(), []string{"check", "main"}); err == nil || !strings.Contains(err.Error(), "make raise-modules") {
		t.Error("a change that is not in a commit yet:", err)
	}
	// From another folder of the repository.
	t.Chdir(filepath.Join(root, "sdk"))
	if err := run(t.Context(), []string{"raise", "main"}); err != nil {
		t.Fatal(err)
	}
	if text, _ := os.ReadFile(filepath.Join(root, "modules/a/module.yaml")); !strings.Contains(string(text), "\nversion: 1.0.1\n") {
		t.Errorf("%s", text)
	}
	if err := run(t.Context(), []string{"check"}); err == nil || !strings.Contains(err.Error(), "origin/main") {
		t.Error("there is no origin/main here:", err)
	}
	stopped, stop := context.WithCancel(t.Context())
	stop()
	if err := since(stopped, "main", false); err == nil {
		t.Error("it went on after Ctrl+C")
	}
	if left, _ := os.ReadDir(temp); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
	if trees, _ := os.ReadDir(filepath.Join(root, ".git/worktrees")); len(trees) > 0 {
		t.Errorf("git still knows the copy: %v", trees)
	}
}

// From what GitHub has to the list, and nothing to sign when it has all.
func TestList(t *testing.T) {
	root, out := source(t, "1.0.0", "one"), t.TempDir()
	t.Chdir(root)
	private := key(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(out, "there", filepath.Base(r.URL.Path)))
	}))
	defer srv.Close()
	before := update.Download
	update.Download = srv.URL
	t.Cleanup(func() { update.Download = before })

	g := &github{releases: map[string][]string{}}
	if err := list(t.Context(), g.run, out); err == nil || !strings.Contains(err.Error(), "GitHub does not have a-1.0.0.tar.gz yet") {
		t.Error(err)
	}
	archive, err := os.ReadFile(filepath.Join(out, "a-1.0.0.tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	puts(t, out, map[string]string{"there/a-1.0.0.tar.gz": string(archive)})
	g.releases["modules-1"] = []string{"a-1.0.0.tar.gz"}
	if err := list(t.Context(), g.run, out); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(out, textFile))
	if err != nil {
		t.Fatal(err)
	}
	var l official.List
	if err := json.Unmarshal(text, &l); err != nil || len(l.Modules) != 1 || l.Modules[0].Versions[0].Release != "modules-1" {
		t.Fatalf("%+v %v", l, err)
	}
	// Signed and published, there is nothing new.
	l.Made = l.Made.Add(-time.Hour)
	if err := errors.Join(sign(private, out, l), pack(t.Context(), out)); err != nil {
		t.Fatal(err)
	}
	signed, err := os.ReadFile(filepath.Join(out, "modules.json"))
	if err != nil {
		t.Fatal(err)
	}
	puts(t, out, map[string]string{"there/modules.json": string(signed)})
	again := t.TempDir()
	if err := list(t.Context(), g.run, again); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(again, textFile)); !errors.Is(err, os.ErrNotExist) {
		t.Error("a list with nothing new:", err)
	}
}

func TestUse(t *testing.T) {
	for _, args := range [][]string{nil, {"build"}, {"publish"}, {"check", "a", "b"}, {"other"}} {
		if err := run(t.Context(), args); err == nil || !strings.HasPrefix(err.Error(), "use: ") {
			t.Errorf("%q: %v", args, err)
		}
	}
}
