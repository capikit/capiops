package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/project"
)

// Which home, and which project of it, for every place where a person can be.
func TestWhichProject(t *testing.T) {
	user, other, loose := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("HOME", user)
	t.Setenv(envHome, "")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	mine := filepath.Join(user, ".local/share/capiops")
	make := func(dir string, names ...string) {
		h, err := app.OpenHome(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		defer h.Close()
		for _, n := range names {
			if err := h.Create(n, ""); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(loose, project.HostsFile), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	which := func(from, flag string) (string, string) {
		t.Helper()
		t.Chdir(from)
		h, err := openHome(false)
		if err != nil {
			return "", err.Error()
		}
		defer h.Close()
		name, err := (&options{project: flag, quiet: true}).choose(h)
		if err != nil {
			return "", err.Error()
		}
		conf := h.Dir
		if h.Dir == mine {
			conf = filepath.Join(user, ".config/capiops")
		}
		if h.Conf != conf {
			t.Errorf("the settings of %s are in %s", h.Dir, h.Conf)
		}
		return filepath.Join(h.Dir, name), ""
	}
	check := func(from, flag, want, mistake string) {
		t.Helper()
		got, err := which(from, flag)
		if got != want || !strings.Contains(err, mistake) || (mistake == "") != (err == "") {
			t.Errorf("from %s, -p %q: %q %q", from, flag, got, err)
		}
	}
	check(user, "", "", "cops init")
	// The list can be lost, or never have been in this computer.
	check(loose, "", "", loose+" is not in your list yet")
	if app.IsHome(mine) {
		t.Error("looking made a home")
	}
	make(mine, "one")
	make(other, "a", "b")
	check(user, "", "", "there is no project here. Go into the directory of one, or add --project one")
	check(user, "one", mine+"/one", "")
	check(mine+"/projects/one", "", mine+"/one", "")
	check(user, "nope", "", "There is: one")
	check(other, "", "", "or add --project NAME, with one of these: a, b")
	check(other+"/projects/b/tasks", "", other+"/b", "")
	check(other+"/projects/b", "a", other+"/a", "")
	// Never another one than the project where the person is.
	check(loose, "", "", loose+" is not in your list yet")
	check(loose, "one", mine+"/one", "")
	// One that a person keeps in another place is like the others.
	h, err := app.OpenHome(mine, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(h.Create("loose", loose), h.Close(), os.Mkdir(filepath.Join(loose, "tasks"), 0o700)); err != nil {
		t.Fatal(err)
	}
	check(loose, "", mine+"/loose", "")
	check(loose+"/tasks", "", mine+"/loose", "")
	check(user, "loose", mine+"/loose", "")
	check(other+"/projects/a", "", other+"/a", "")
	t.Setenv(envHome, other)
	check(user, "b", other+"/b", "")
	t.Setenv(envHome, "")
	t.Setenv("XDG_DATA_HOME", "/x/data")
	t.Setenv("XDG_CONFIG_HOME", "not/absolute")
	if dir, conf, err := homeDirs(); dir != "/x/data/capiops" || conf != filepath.Join(user, ".config/capiops") || err != nil {
		t.Error(dir, conf, err)
	}
}

// A project is a directory: a new one, the one where the person is, or one that
// came from another computer.
func TestInit(t *testing.T) {
	user := t.TempDir()
	home := filepath.Join(user, "home")
	t.Setenv("HOME", user)
	t.Setenv(envHome, home)
	do := func(from string, args ...string) (string, error) {
		t.Helper()
		t.Chdir(from)
		return typed(t, "", append([]string{"init"}, args...)...)
	}
	out, err := do(user, "shop")
	if err != nil || !strings.Contains(out, "cd ~/shop") {
		t.Fatal(out, err)
	}
	p, err := project.Load(filepath.Join(user, "shop"))
	if err != nil || len(p.Hosts)+len(p.Groups)+len(p.Vars)+len(p.Tasks())+len(p.Modules()) != 0 {
		t.Errorf("a new project has to be empty: %+v %v", p, err)
	}
	here := filepath.Join(user, "My Servers")
	if err := os.Mkdir(here, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := do(here); err != nil || !strings.Contains(out, "Project my-servers ready") || strings.Contains(out, "cd ") {
		t.Error(out, err)
	}
	// The same name in another place, and the way out.
	if _, err := do(user, "work/shop"); err == nil || !strings.Contains(err.Error(), "cops init work/shop --name shop-2") {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(user, "work")); err == nil {
		t.Error("something was left behind")
	}
	if _, err := do(user, "work/shop", "--name", "shop-2"); err != nil {
		t.Error(err)
	}
	if _, err := do(filepath.Join(user, "shop")); err == nil || !strings.Contains(err.Error(), `already the project "shop"`) {
		t.Error(err)
	}
	// Moved: the name follows it.
	if err := errors.Join(use(t, home, "shop"), os.Rename(filepath.Join(user, "shop"), filepath.Join(user, "work", "x"))); err != nil {
		t.Fatal(err)
	}
	if out, err := do(filepath.Join(user, "work", "x"), "--name", "shop"); err != nil || !strings.Contains(out, "files that were there") {
		t.Error(out, err)
	}
	// In the home itself, as in the container, it goes to its place.
	for _, from := range []string{home, filepath.Join(home, "projects")} {
		name := "in-" + filepath.Base(from)
		if _, err := do(from, name); err != nil {
			t.Error(err)
		}
		if _, err := os.Stat(filepath.Join(home, "projects", name, project.HostsFile)); err != nil {
			t.Error(err)
		}
	}
	for _, bad := range [][]string{{"all"}, {"."}, {"work"}, {"y", "--name", "A"}, {"y", "--name", ""}, {"y", "--name", "../x"}} {
		from := home
		if bad[0] == "work" {
			from, bad = "/", nil
		}
		if _, err := do(from, bad...); err == nil {
			t.Errorf("%q was created", bad)
		}
	}
	if info, err := os.Stat(home); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("others can read the home: %v %v", info, err)
	}
}

// use opens a project, which makes its database.
func use(t *testing.T, home, name string) error {
	t.Helper()
	h, err := app.OpenHome(home, "")
	if err != nil {
		return err
	}
	_, err = h.Project(name)
	return errors.Join(err, h.Close())
}

// Who deleted the directory by hand has a way to take the name out too.
func TestProjectDelete(t *testing.T) {
	t.Setenv(envHome, t.TempDir())
	t.Chdir(t.TempDir())
	check := func(line, want string) {
		t.Helper()
		out, err := typed(t, "", strings.Fields(line)...)
		if err != nil {
			out += err.Error()
		}
		if !strings.Contains(out, want) {
			t.Errorf("%s: %q is not in\n%s", line, want, out)
		}
	}
	check("init shop", "ready")
	check("init blog", "ready")
	if err := os.RemoveAll("shop"); err != nil {
		t.Fatal(err)
	}
	check("status", "cops project delete shop")
	check("project delete shop", "shop is not in the list anymore")
	check("project remove blog", "To bring it back")
	check("project list -o json", "[]")
	check("project delete shop", "not found")
	if _, err := os.Stat("blog/hosts.yaml"); err != nil {
		t.Error(err)
	}
}
