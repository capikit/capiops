package config

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func write(t *testing.T, text string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, File), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func content(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, File))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSetKeepsTheRest(t *testing.T) {
	dir := write(t, "# meu\nforks: 5   # poucos\n\n\nkeep_runs: \"200\"\n")
	for _, kv := range [][2]string{{Forks, "9"}, {KeepRuns, "300"}, {SSHConfig, "~/x: #y"}} {
		if _, _, err := Set(Project, dir, dir, kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}
	want := "# meu\nforks: 9 # poucos\n\n\nkeep_runs: 300\nssh_config: '~/x: #y'\n"
	if got := content(t, dir); got != want {
		t.Errorf("%q", got)
	}
	v, err := Load(Project, dir)
	if err != nil || v.GetInt(Forks) != 9 || v.GetString(SSHConfig) != "~/x: #y" || v.GetInt(KeepRuns) != 300 {
		t.Errorf("%v %v", v, err)
	}
	if _, _, err := Set(Project, dir, dir, Forks, ""); err != nil || !strings.Contains(content(t, dir), "forks: 50 # poucos") {
		t.Errorf("back to the default: %v", err)
	}
	t.Setenv("CAPIOPS_FORKS", "3")
	if all, err := Settings(Project, dir); err != nil || all[0].Value != "3" || all[0].Env != "CAPIOPS_FORKS" {
		t.Errorf("%+v %v", all, err)
	}
	t.Setenv("CAPIOPS_FORKS", "muitos")
	if _, err := Load(Project, dir); err == nil || !strings.Contains(err.Error(), "CAPIOPS_FORKS") {
		t.Errorf("%v", err)
	}
}

func TestNewFile(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := Set(Project, dir, dir, KeepRuns, "7"); err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(Template(Project), "# keep_runs: 200", "keep_runs: 7", 1); content(t, dir) != want {
		t.Error(content(t, dir))
	}
}

func TestRefuses(t *testing.T) {
	for _, text := range []string{"forks: 0", "forks: [1]", "fork: 1", "forks: 1\nforks: 2", "listen: 1.2.3.4:80", "- a", "forks: ["} {
		dir := write(t, text)
		if _, err := Load(Project, dir); err == nil {
			t.Errorf("%q was accepted", text)
		}
		if _, _, err := Set(Project, dir, dir, KeepRuns, "3"); err == nil || content(t, dir) != text {
			t.Errorf("%q: a broken file was changed: %v", text, err)
		}
	}
	for name, value := range map[string]string{"nada": "1", Forks: "x", Listen: "x:y"} {
		if _, _, err := Set(ScopeOf(name), t.TempDir(), t.TempDir(), name, value); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Changes at the same time are all kept: nobody writes over what another one
// has just saved.
func TestSetAtTheSameTime(t *testing.T) {
	dir := write(t, Template(Project))
	var wg sync.WaitGroup
	for range 10 {
		for _, kv := range [][2]string{{Forks, "11"}, {KeepRuns, "22"}, {SSHConfig, "/x/y"}} {
			wg.Go(func() {
				if _, _, err := Set(Project, dir, dir, kv[0], kv[1]); err != nil {
					t.Error(err)
				}
				if _, err := Load(Project, dir); err != nil {
					t.Error("half a file was read:", err)
				}
			})
		}
	}
	wg.Wait()
	got := content(t, dir)
	for _, want := range []string{"forks: 11", "keep_runs: 22", "ssh_config: /x/y"} {
		if !strings.Contains(got, want) {
			t.Errorf("lost %s in\n%s", want, got)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".config*")); len(left) != 0 {
		t.Error("left behind:", left)
	}
}

func TestList(t *testing.T) {
	for text, want := range map[string]string{
		"":                                  "",
		"task_dirs:\n":                      "",
		"task_dirs: ~/a\n":                  "~/a",
		"task_dirs: [~/a, /b c]\n":          "~/a|/b c",
		"task_dirs:\n  - ~/a\n  - '/b,c'\n": "~/a|/b,c",
	} {
		v, err := Load(Project, write(t, text))
		if err != nil {
			t.Fatal(text, err)
		}
		if got := strings.Join(List(v, TaskDirs), "|"); got != want || strings.Join(ListIn([]byte(text), TaskDirs), "|") != want {
			t.Errorf("%q: %q", text, got)
		}
	}
	if err := Check(Project, []byte("task_dirs: {a: b}")); err == nil {
		t.Error("a map is not a list")
	}
	for text, want := range map[string]string{
		Template(Project):                           strings.Replace(Template(Project), "# task_dirs: []", "task_dirs: [~/x, /y z]", 1),
		"task_dirs: [a]\nforks: 2\n":                "task_dirs: [~/x, /y z]\nforks: 2\n",
		"task_dirs:\n  - a\n  - b\n# k\nforks: 2\n": "task_dirs: [~/x, /y z]\n# k\nforks: 2\n",
		"task_dirs:\n  - a # why\n":                 "",
		"task_dirs: [a,\n  b]\n":                    "",
	} {
		dir := write(t, text)
		_, _, err := Set(Project, dir, dir, TaskDirs, " ~/x, /y z ")
		got, _ := os.ReadFile(filepath.Join(dir, File))
		if want == "" {
			if err == nil || string(got) != text {
				t.Errorf("%q should be left alone: %q", text, got)
			}
			continue
		}
		if err != nil || string(got) != want {
			t.Errorf("%q: %v\n%s", text, err, got)
		}
		all, _ := Settings(Project, dir)
		if s := all[slices.IndexFunc(all, func(s Setting) bool { return s.Name == TaskDirs })]; s.Value != "~/x, /y z" || s.Default != "" {
			t.Errorf("%+v", s)
		}
		if _, _, err := Set(Project, dir, dir, TaskDirs, ""); err != nil {
			t.Error(err)
		}
	}
	t.Setenv("CAPIOPS_TASK_DIRS", "/env, ~/two")
	if v, err := Load(Project, t.TempDir()); err != nil || strings.Join(List(v, TaskDirs), "|") != "/env|~/two" {
		t.Error("the environment should win", err)
	}
}

func TestLogLevel(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := Set(Home, dir, dir, LogLevel, "debug"); err != nil {
		t.Fatal(err)
	}
	if v, err := Load(Home, dir); err != nil || v.GetString(LogLevel) != "debug" {
		t.Error(v, err)
	}
	if _, _, err := Set(Home, dir, dir, LogLevel, "loud"); err == nil || !strings.Contains(err.Error(), "debug, info, warn, error") {
		t.Error(err)
	}
}

// Each option is of one of the two files, and the other one refuses it.
func TestScopes(t *testing.T) {
	for _, text := range []string{"listen: here", "listen: 1.2.3.4:99999", "forks: 3"} {
		if err := Check(Home, []byte(text)); err == nil {
			t.Errorf("%q was accepted", text)
		}
	}
	for _, s := range []Scope{Home, Project} {
		for _, o := range Options(s) {
			if o.Scope != s || ScopeOf(o.Name) != s || !strings.Contains(Template(s), "# "+o.Name+": ") {
				t.Errorf("%+v", o)
			}
		}
	}
}

// Each option is in one section of the file, and the lines fit in a terminal.
func TestTemplate(t *testing.T) {
	for _, o := range options {
		if n := strings.Count(Template(o.scope), "\n# "+o.name+": "); n != 1 {
			t.Errorf("%s is %d times in the file: put it in one of the sections", o.name, n)
		}
	}
	for _, s := range []Scope{Project, Home} {
		for line := range strings.SplitSeq(Template(s), "\n") {
			if len(line) > 80 {
				t.Errorf("long: %s", line)
			}
		}
	}
	for name, x := range examples {
		o, err := find(ScopeOf(name), name)
		if err == nil {
			_, err = read(o.scope, []byte(name+": "+x))
		}
		if err != nil {
			t.Errorf("the example of %s: %v", name, err)
		}
	}
}
