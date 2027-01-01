package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The addresses are put together here so that this file passes the check itself.
const at = "@"

func TestFind(t *testing.T) {
	for text, want := range map[string][]string{
		"git" + at + "github.com:ana/shop.git":                               nil,
		"git" + at + "git.example.com:ana/shop.git SECRET-a" + at + "a.test": nil,
		"hello":                                nil,
		"git" + at + "code.shop.io:x.git":      {"git" + at + "code.shop.io"},
		"git" + at + "github.com.shop.io:x":    {"git" + at + "github.com.shop.io"},
		"https://ana:SECRET-abc" + at + "b.io": {"SECRET-abc" + at + "b.io"},
		"19:abc" + at + "thread.tacv2":         {at + "thread.tacv"},
	} {
		if got := find(text); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", text, got, want)
		}
	}
}

func TestHosts(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Chdir(t.TempDir())
	commit := func(text, message string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(".", "a.txt"), []byte(text+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t" + at + "example.com", "commit", "-q", "-m", message}} {
			if _, err := git(args...); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := git("init", "-q"); err != nil {
		t.Fatal(err)
	}
	server := "git" + at + "code.shop.io:x.git"
	for _, c := range []struct {
		name, text, message string
		ok                  bool
	}{
		{"start", "start", "start", true},
		{"a line", server, "docs: hello", false},
		{"the line goes away", "hello", "docs: hello", true},
		{"a line that must stay", server + " # private-check: ignore", "docs: hello", true},
		{"a message", "hello", "docs: from " + server, false},
	} {
		commit(c.text, c.message)
		base := "HEAD~1"
		if c.name == "start" {
			base = "all"
		}
		if err := hosts(base, "HEAD"); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if err := hosts("HEAD~2", "HEAD~1"); err != nil {
		t.Error("the change as a whole adds nothing:", err)
	}
	if err := hosts("all", "HEAD~1"); err == nil {
		t.Error("an old commit had one")
	}
	if err := hosts("nowhere", "HEAD"); err == nil {
		t.Error("a base there is not")
	}
}
