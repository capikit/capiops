package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const one = "- name: %s\n  hosts: a\n  steps:\n    - copy: {from: page, to: /x}\n"

// A task is found by its name, in any file of any directory.
func TestTaskDirs(t *testing.T) {
	other := write(t, map[string]string{
		"tasks/deep/er/y.yaml": strings.ReplaceAll(one, "%s", "far away"),
		"tasks/.git/z.yaml":    strings.ReplaceAll(one, "%s", "hidden"),
		"files/page":           "theirs",
	})
	home := write(t, map[string]string{"mine/h.yaml": strings.ReplaceAll(one, "%s", "at home")})
	t.Setenv("HOME", home)
	dir := write(t, map[string]string{
		HostsFile:          "hosts: {a: }",
		"config.yaml":      "task_dirs:\n  - " + other + "/tasks\n  - ~/mine\n  - more\n  - tasks/sub\n  - gone\n",
		"files/page":       "ours",
		"tasks/a.yaml":     strings.ReplaceAll(one, "%s", "one") + strings.ReplaceAll(one, "%s", "two") + "- name: caller\n  hosts: a\n  steps:\n    - task: far away\n    - task: deep\n",
		"tasks/sub/b.yaml": strings.ReplaceAll(one, "%s", "deep"),
		"tasks/bad.yaml":   "- name: broken\n  steps: [\n",
		"more/m.yaml":      strings.ReplaceAll(one, "%s", "relative"),
	})
	if err := os.WriteFile(filepath.Join(dir, "tasks/old.yaml"), []byte("hosts: a\nsteps: [{run: id}]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(p.taskNames(), ","); got != "at home,broken,caller,deep,far away,one,relative,two" {
		t.Errorf("%s", got)
	}
	for name, want := range map[string]string{
		"two": "", "deep": "", "caller": "", "broken": "tasks/bad.yaml: line", "old": "starts with `- name:`", "none": "there is no task",
		"far away": "", "hidden": "there is no task",
	} {
		tk, err := p.Task(name)
		if want != "" {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		b, err := p.Build(tk, p.Hosts["a"], nil, nil, true)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		var all []string
		for _, text := range b.Files {
			all = append(all, string(text.content))
		}
		// Each one uses the files/ that is next to its directory of tasks.
		if got := strings.Join(all, ""); (name == "far away") != (got == "theirs") || name == "caller" && len(all) != 2 {
			t.Errorf("%s: %q", name, all)
		}
	}

	far := filepath.Join(other, "tasks/deep/er/y.yaml")
	text, mark, err := ReadText(dir, far)
	if err != nil || !strings.Contains(text, "far away") {
		t.Fatal(text, err)
	}
	if _, warning, err := WriteText(dir, far, text+"# more\n", mark); err != nil || warning != "" {
		t.Error(warning, err)
	}
	if _, warning, err := WriteText(dir, "tasks/new.yaml", strings.ReplaceAll(one, "%s", "two"), ""); err != nil || !strings.Contains(warning, "more than one task") {
		t.Error("the name of another file:", warning, err)
	}
	if err := os.Symlink("/etc/hostname", filepath.Join(other, "tasks/link.yaml")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		filepath.Join(other, "files/page"), filepath.Join(other, "x.yaml"), other + "/tasks/../x.yaml", other + "/tasks/.git/z.yaml",
		other + "/tasks/link.yaml", "/etc/passwd", "more/m.yaml", "tasks/../hosts.yaml",
	} {
		if _, _, err := ReadText(dir, name); err == nil {
			t.Error("it should not be read:", name)
		}
	}
	files := strings.Join(p.Files(), " ")
	for _, f := range []string{far, "tasks/sub/b.yaml", "tasks/old.yaml", filepath.Join(dir, "more/m.yaml")} {
		if strings.Count(files, f) != 1 {
			t.Errorf("%s is not once in %s", f, files)
		}
	}
	if got := Problems(dir, "config.yaml", "forks: 1\ntask_dirs: [more, gone]\n", nil); len(got) != 1 || got[0].Line != 2 {
		t.Errorf("%+v", got)
	}
	if got := Problems(dir, far, strings.Replace(text, "from:", "form:", 1), nil); len(got) != 1 || got[0].Line != 4 {
		t.Errorf("%+v", got)
	}
}
