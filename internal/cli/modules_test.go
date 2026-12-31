package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/official/officialtest"
	"github.com/capikit/capiops/internal/project"
)

func TestModuleCommands(t *testing.T) {
	g := officialtest.New(t)
	g.Add("wall", "1.0.0", "", "one")
	g.Add("wall", "1.1.0", "", "two")
	g.Add("later", "1.0.0", "", "three")
	g.Publish(1)
	t.Setenv(envHome, t.TempDir())
	t.Chdir(t.TempDir())
	if out, err := typed(t, "", "init"); err != nil {
		t.Fatal(err, out)
	}
	ok := func(line string, want ...string) {
		t.Helper()
		out, err := typed(t, "", strings.Fields(line)...)
		if err != nil {
			t.Errorf("%s: %v", line, err)
		}
		for _, w := range want {
			if no, wrong := strings.CutPrefix(w, "!"); strings.Contains(out, no) == wrong {
				t.Errorf("%s: %q in\n%s", line, w, out)
			}
		}
	}
	bad := func(line, want string) {
		t.Helper()
		if out, err := typed(t, "", strings.Fields(line)...); err == nil || !strings.Contains(err.Error()+out, want) {
			t.Errorf("%s: %v, and not %q", line, err, want)
		}
	}
	ok("module list", "module.wall", "not installed", "built in")
	ok("modules ls --available", "module.wall", "!built in")
	ok("module list --installed", "!module.wall", "built in")
	bad("module list --installed --available", "installed")

	// Before it is here, everybody says how to have it, without the internet.
	put(t, "tasks/t.yaml", "- name: t\n  hosts: all\n  steps:\n    - name: x\n      module.wall: {}\n")
	g.Off = true
	bad("lint", `"module.wall" is an official module that is not in this project. To install it: cops module install wall`)
	put(t, "tasks/t.yaml", "- name: t\n  hosts: all\n  steps:\n    - name: x\n      wall: {}\n")
	bad("lint", `"wall" is an official module that is not in this project, and is written module.wall. To install it: cops module install wall`)
	put(t, "tasks/t.yaml", "- name: t\n  hosts: all\n  steps:\n    - name: x\n      module.wall: {}\n")
	ok("module list", "built in", "!module.wall")
	bad("module list --available", "could not be reached")
	g.Off = false

	ok("module install wall@1.0.0", "Installed wall 1.0.0", "module.wall")
	ok("lint")
	ok("module list", "there is 1.1.0")
	ok("module show module.wall", "official 1.0.0", "port")
	if err := os.RemoveAll("modules"); err != nil {
		t.Fatal(err)
	}
	bad("lint", "its files are not here. To bring them: cops module install")
	ok("module list --installed", "missing")
	ok("module install", "Installed wall 1.0.0")
	ok("module update", "Updated wall: 1.0.0 → 1.1.0")
	ok("module update wall", "wall 1.1.0 is the latest version")
	ok("module disable wall", "wall is disabled", "Used by t")
	bad("lint", "cops module enable wall")
	put(t, "hosts.yaml", "hosts: {a: {address: 192.0.2.1}}\n")
	bad("run t --check", "cops module enable wall")
	ok("module list --installed", "disabled")
	ok("module enable module.wall", "wall is enabled")
	bad("module delete wall", "These tasks use it, and will not run: t. To delete wall without a question, add --yes")
	ok("module rm wall --yes", "Deleted wall", "will not run: t")
	bad("module delete file --yes", "is built in")
	bad("module disable file", "is built in")

	// Of files.
	if err := os.WriteFile("mine.tar.gz", g.Module("mine", "0.1.0", "x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("all.tar.gz", g.Everything(), 0o600); err != nil {
		t.Fatal(err)
	}
	bad("module install ./mine.tar.gz", "If you trust who made it, add --yes")
	if _, err := os.Stat("modules/mine"); err == nil {
		t.Error("it was installed without anybody saying yes")
	}
	ok("module install ./mine.tar.gz --yes", "Nobody signed this module", "module.yaml", "SHA-256 ", "Installed mine")
	ok("module list --installed", "not official")
	bad("module install all.tar.gz", "cops module install NAME --from all.tar.gz")
	g.Off = true
	ok("module install wall --from all.tar.gz", "Installed wall 1.1.0")
	ok("module update --from all.tar.gz", "wall 1.1.0 is the latest version")
	bad("module update", "could not be reached")

	g.Off = false
	m := &g.List.Modules[0]
	m.Versions[0].Defect = "it closes SSH"
	g.Publish(2)
	ok("module list", "has a defect")
	ok("module rm wall --yes")
	bad("module install wall@1.1.0", "it closes SSH")
	if _, err := os.Stat(project.ModulesFile); err != nil {
		t.Error(err)
	}
}

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll("tasks", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
