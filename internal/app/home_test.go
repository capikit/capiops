package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/backup"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/project"
)

func newHome(t *testing.T) (h *Home, user string) {
	t.Helper()
	user = t.TempDir()
	t.Setenv("HOME", user)
	h, err := OpenHome(filepath.Join(user, ".local/share/capiops"), filepath.Join(user, ".config/capiops"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h, user
}

func save(t *testing.T, path, text string) {
	t.Helper()
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(text), 0o644)); err != nil {
		t.Fatal(err)
	}
}

// A person chooses where a project is, and what was there stays.
func TestCreateInAnotherPlace(t *testing.T) {
	h, user := newHome(t)
	mine := filepath.Join(user, "work", "mine")
	save(t, filepath.Join(mine, "README.md"), "hello")
	if err := h.Create("mine", "~/work/mine"); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("mine")
	if err != nil || a.Dir != mine {
		t.Fatal(a, err)
	}
	for _, f := range []string{"README.md", project.HostsFile, config.File, "tasks", files.Private + "/" + files.Database} {
		if _, err := os.Stat(filepath.Join(mine, f)); err != nil {
			t.Error(err)
		}
	}
	// One that came from somewhere else is not touched.
	git := filepath.Join(user, "git")
	save(t, filepath.Join(git, project.HostsFile), "hosts: {a: }")
	if err := h.Create("git", git); err != nil {
		t.Fatal(err)
	}
	if all, _ := os.ReadDir(git); len(all) != 1 {
		t.Errorf("something was written: %v", all)
	}

	open, link, strange := filepath.Join(user, "open"), filepath.Join(user, "link"), filepath.Join(user, "strange")
	save(t, filepath.Join(strange, config.File), "theme: dark")
	if err := errors.Join(os.Mkdir(open, 0o755), os.Chmod(open, 0o777), os.Symlink(user, link)); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]string{
		"work":                           "whole path",
		"/":                              "much more than a project",
		user:                             "much more than a project",
		"~/":                             "much more than a project",
		filepath.Dir(user):               "much more than a project",
		link:                             "much more than a project",
		h.Dir:                            "",
		h.Dir + "/projects/x":            "keeps its data",
		link + "/.local/share/capiops/a": "keeps its data",
		mine:                             `already the project "mine"`,
		open:                             "chmod o-w",
		strange:                          "not of a project",
		git + "/" + project.HostsFile:    "not a directory",
	} {
		var invalid InvalidError
		if err := h.Create("new", dir); !errors.As(err, &invalid) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", dir, err)
		}
	}
	other := filepath.Join(user, "other")
	if err := h.Create("mine", other); !errors.Is(err, ErrProjectTaken) {
		t.Error(err)
	}
	if _, err := os.Stat(other); err == nil {
		t.Error("a directory was left behind")
	}
	if all, err := h.Projects(); err != nil || strings.Join(all, " ") != "git mine" {
		t.Error(all, err)
	}
}

// One that was moved away is still in the list, and says it.
func TestProjectThatIsGone(t *testing.T) {
	h, user := newHome(t)
	mine := filepath.Join(user, "mine")
	if err := errors.Join(h.Create("mine", mine), os.Rename(mine, mine+"2")); err != nil {
		t.Fatal(err)
	}
	_, err := h.Project("mine")
	if all, _ := h.Projects(); len(all) != 1 || err == nil || !strings.Contains(err.Error(), "cops project delete mine") {
		t.Error(all, err)
	}
	// Another project does not take its name, and what it had.
	save(t, filepath.Join(user, "new", project.HostsFile), "")
	if err := h.Create("mine", filepath.Join(user, "new")); err == nil || !strings.Contains(err.Error(), "not in "+mine+" anymore") {
		t.Error(err)
	}
	if err := h.Create("mine", filepath.Join(user, "newer")); err == nil {
		t.Error("another place took the name")
	}
	if _, err := os.Stat(filepath.Join(user, "newer")); err == nil {
		t.Error("a directory was left behind")
	}
	// A backup without it would be a surprise on the day that it is needed.
	if _, err := h.Backup(t.Context(), "a long password", ""); err == nil {
		t.Error("a backup without a project")
	}
	if dir, err := h.DeleteProject(t.Context(), "mine"); dir != "" || err != nil {
		t.Error(dir, err)
	}
	if all, _ := h.Projects(); len(all) != 0 {
		t.Error(all)
	}
}

// One whose directory was deleted can be made again in the same place, also when
// the directory is there and empty.
func TestProjectMadeAgain(t *testing.T) {
	h, user := newHome(t)
	mine := filepath.Join(user, "mine")
	for _, again := range []func() error{
		func() error { return os.RemoveAll(mine) },
		func() error { return errors.Join(os.RemoveAll(mine), os.Mkdir(mine, 0o755)) },
	} {
		if err := errors.Join(h.Create("mine", mine), again(), h.Create("mine", mine)); err != nil {
			t.Fatal(err)
		}
		if dir, err := h.Where("mine"); dir != mine || err != nil {
			t.Error(dir, err)
		}
		if err := os.RemoveAll(mine); err != nil {
			t.Fatal(err)
		}
	}
}

// Only the link goes away. What capiops keeps itself has no other copy.
func TestDeleteProject(t *testing.T) {
	h, user := newHome(t)
	mine := filepath.Join(user, "mine")
	if err := errors.Join(h.Create("mine", mine), h.Create("kept", "")); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Project("mine"); err != nil {
		t.Fatal(err)
	}
	if dir, err := h.DeleteProject(t.Context(), "mine"); dir != mine || err != nil {
		t.Error(dir, err)
	}
	if _, err := os.Stat(filepath.Join(mine, files.Private, files.Database)); err != nil {
		t.Error(err)
	}
	for _, name := range []string{"mine", "../mine", "kept"} {
		if _, err := h.DeleteProject(t.Context(), name); err == nil {
			t.Errorf("%s was deleted", name)
		}
	}
	if err := h.Create("mine", mine); err != nil {
		t.Error(err)
	}
	if all, _ := h.Projects(); strings.Join(all, " ") != "kept mine" {
		t.Error(all)
	}
}

// Who already has a project with that name is told what can be done with it, and
// it is something that works.
func TestRestoreOverAnother(t *testing.T) {
	backup.Cost = 10
	ctx := t.Context()
	const password = "a long password"
	h, user := newHome(t)
	if err := errors.Join(h.Create("mine", filepath.Join(user, "mine")), h.Create("kept", ""), h.Vault.Create(ctx, password)); err != nil {
		t.Fatal(err)
	}
	restore := func(only string) error {
		b, err := h.Backup(ctx, password, only)
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		_, err = h.Restore(ctx, b, password, only)
		return err
	}
	take := "ake it out of the list with `cops project delete mine`, which deletes no file"
	rename := "ename the directory kept in " + filepath.Join(h.Dir, "projects")
	for only, want := range map[string][]string{"mine": {take}, "kept": {rename}, "": {take, rename}} {
		err := restore(only)
		if !errors.Is(err, ErrProjectTaken) {
			t.Fatal(only, err)
		}
		for _, text := range []string{take, rename} {
			if strings.Contains(err.Error(), text) != slices.Contains(want, text) {
				t.Errorf("%q: %v", only, err)
			}
		}
	}
	b, err := h.Backup(ctx, password, "mine")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if _, err := h.DeleteProject(ctx, "mine"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Restore(ctx, b, password, "mine"); err != nil {
		t.Error(err)
	}
}

// What is in another place, and the settings, go in the backup too. They come
// back to the usual places.
func TestBackupOfAnotherPlace(t *testing.T) {
	backup.Cost = 10
	ctx := t.Context()
	const password = "a long password"
	h, user := newHome(t)
	mine := filepath.Join(user, "mine")
	if err := errors.Join(h.Create("mine", mine), h.Create("usual", ""), h.Vault.Create(ctx, password), h.SetSetting(ctx, config.LogLevel, "warn")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(h.Dir, config.File)); err == nil {
		t.Error("the settings are with the data")
	}
	save(t, filepath.Join(mine, "files", "x"), "of mine")
	// Some people keep their settings in another place, with a link.
	conf := filepath.Join(h.Conf, config.File)
	if err := errors.Join(os.Rename(conf, filepath.Join(user, "dotfile")), os.Symlink(filepath.Join(user, "dotfile"), conf)); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("mine")
	if err == nil {
		err = a.Vault.Set(ctx, "s", "secret", "")
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, only := range []string{"", "mine"} {
		b, err := h.Backup(ctx, password, only)
		if err != nil {
			t.Fatal(err)
		}
		to, _ := newHome(t)
		out, err := to.Restore(ctx, b, password, "")
		if err != nil || b.Close() != nil {
			t.Fatal(err)
		}
		if want := map[string]int{"": 2, "mine": 1}[only]; len(out.Projects) != want {
			t.Error(out)
		}
		if err := to.Vault.Open(ctx, password); err != nil {
			t.Fatal(err)
		}
		a, err := to.Project("mine")
		if err != nil || a.Dir != to.at("mine") {
			t.Fatal(a, err)
		}
		if text, err := os.ReadFile(filepath.Join(a.Dir, "files", "x")); string(text) != "of mine" {
			t.Error(err)
		}
		if v, err := a.Vault.Get(ctx, "s"); v != "secret" {
			t.Error(v, err)
		}
		if s, err := to.Settings(); err != nil || only == "" && !slices.ContainsFunc(s, func(x config.Setting) bool { return x.Name == config.LogLevel && x.Value == "warn" }) {
			t.Error(s, err)
		}
	}
}
