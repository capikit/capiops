package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/official/officialtest"
	"github.com/capikit/capiops/internal/project/tasktest"
)

func TestCompletion(t *testing.T) {
	g := officialtest.New(t)
	g.Add("wall", "1.0.0", "", "one")
	g.Publish(1)
	home := t.TempDir()
	dir := filepath.Join(home, "projects", "shop")
	if err := os.MkdirAll(filepath.Join(dir, "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"hosts.yaml":      "hosts: {web1: {address: 1.1.1.1, groups: [web]}, web2: {groups: [web]}}",
		"tasks/site.yaml": "description: Publica\nhosts: web\nvars: {porta: 80}\nsteps: [{run: id}]",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(tasktest.List(name, text)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, err := app.OpenHome(home, "") // the directory is a home since the first use
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	ask := func(home string, words ...string) string {
		t.Setenv(envHome, home)
		var out bytes.Buffer
		c := root()
		c.SetOut(&out)
		c.SetErr(&bytes.Buffer{})
		c.SetArgs(append([]string{"__complete"}, words...))
		if err := c.ExecuteContext(t.Context()); err != nil {
			t.Fatal(words, err)
		}
		return out.String()
	}
	if got := ask(home, "config", "edit", ""); !strings.Contains(got, "listen") || strings.Contains(got, "forks") {
		t.Errorf("out of a project: %q", got)
	}
	t.Chdir(dir)
	for _, x := range []struct{ words, want, not string }{
		{"", "completion\tTurn on Tab", ""},
		{"run|", "site\tPublica", "web1"},
		{"run|site|--on|", "web\tgroup of 2", ""},
		{"run|site|--on|web1,", "web1,web2", "web1,web1"},
		{"run|site|--var|", "porta=\tnow: 80\n:6", ""},
		{"exec|", "web1\t1.1.1.1", ""},
		{"config|edit|", "listen\t", ""},
		{"module|install|", "wall\tIt says one", "file"},
		{"module|install|wall|", ":4", "wall"},
		{"module|install|./", "tar.gz", "wall"},
		{"module|show|", "service\t", "module.wall"},
		{"module|disable|", ":4", "file"},
		{"config|edit|listen|", "0.0.0.0:7070\t", ""},
		{"config|reset|listen|", ":4", "7070"},
		{"ui|--listen|", "0.0.0.0:7070\t", ""},
		{"host|", "show\tShow", "web1"},
		{"host|show|", "web1\t1.1.1.1", ""},
		{"host|show|web1|", ":4", "web2"},
		{"task|create|", ":4", "nginx"},
		{"task|create|shop|--from|", "docker\tInstalls", "empty"},
		{"template|show|", "nginx\tInstalls", ""},
		{"task|edit|", "site\tPublica", ""},
		{"execution|list|", "site\tPublica", "web1"},
		{"module|show|", "copy\tSends", ""},
		{"help|task|", "show\tPrint", ""},
		{"completion|", "zsh", ""},
		{"run|-p|", "shop\t2 hosts", ""},
		{"run|-p|shop|", "site\tPublica", ""},
		{"run|-p|nope|", ":4", "site"},
	} {
		got := ask(home, strings.Split(x.words, "|")...)
		if !strings.Contains(got, x.want) || x.not != "" && strings.Contains(got, x.not) {
			t.Errorf("%s: %q", x.words, got)
		}
	}
	t.Chdir(t.TempDir())
	if got := ask(t.TempDir(), "run", ""); got != ":4\n" {
		t.Errorf("without a project: %q", got)
	}
}
