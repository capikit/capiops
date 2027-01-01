package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// most is how many archives go in one release: GitHub takes 1000 files in each.
const most = 900

// runner runs another program and gives what it printed. The tests have their
// own gh.
type runner func(ctx context.Context, args ...string) (string, error)

func command(ctx context.Context, args ...string) (string, error) {
	c := exec.CommandContext(ctx, args[0], args[1:]...)
	var out, wrong bytes.Buffer
	c.Stdout, c.Stderr = &out, &wrong
	if err := c.Run(); err != nil {
		return "", fmt.Errorf("%s: %w\n%s", strings.Join(args[:min(len(args), 3)], " "), err, strings.TrimSpace(wrong.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// place is where an archive is in GitHub.
type place struct{ release, file string }

var numbered = regexp.MustCompile(`^modules-([0-9]+)$`)

// places are the archives that GitHub has. The releases with them are called
// modules-1, modules-2 and so on.
func places(ctx context.Context, gh runner) (all []place, err error) {
	said, err := gh(ctx, "gh", "api", "repos/{owner}/{repo}/releases", "--paginate",
		"--jq", `.[] | .tag_name as $r | .assets[] | "\($r) \(.name)"`)
	if err != nil {
		return nil, err
	}
	for line := range strings.Lines(said) {
		if release, file, ok := strings.Cut(strings.TrimSpace(line), " "); ok && numbered.MatchString(release) {
			all = append(all, place{release, file})
		}
	}
	return all, nil
}

// publish sends the archives of a folder that GitHub does not have. Nobody
// installs one before the list that has it is signed (make sign-modules).
//
// An archive is never replaced. No release made here is a version of capiops: all
// are pre-releases, so the latest version goes on being the one of the program.
func publish(ctx context.Context, gh runner, folder string) error {
	archives, err := filepath.Glob(filepath.Join(folder, "*.tar.gz"))
	if err != nil {
		return err
	}
	if len(archives) == 0 {
		return fmt.Errorf("there are no archives in %s: make them with `make modules`", folder)
	}
	there, err := places(ctx, gh)
	if err != nil {
		return err
	}
	for _, path := range archives {
		name := filepath.Base(path)
		if slices.ContainsFunc(there, func(p place) bool { return p.file == name }) {
			fmt.Println(name + " is already there")
			continue
		}
		release := room(there)
		if err := made(ctx, gh, release); err != nil {
			return err
		}
		// Without --clobber: it fails if it is there.
		if _, err := gh(ctx, "gh", "release", "upload", release, path); err != nil {
			return err
		}
		there = append(there, place{release, name})
		fmt.Println(name + " sent to " + release)
	}
	return nil
}

// room is the release where the next archive goes: the last one, or another when
// it is full.
func room(there []place) string {
	last, files := 1, 0
	for _, p := range there {
		n, err := strconv.Atoi(numbered.FindStringSubmatch(p.release)[1])
		switch {
		case err != nil || n < last:
		case n > last:
			last, files = n, 1
		default:
			files++
		}
	}
	if files >= most {
		last++
	}
	return "modules-" + strconv.Itoa(last)
}

// made makes the release when there is none.
func made(ctx context.Context, gh runner, release string) error {
	_, err := gh(ctx, "gh", "release", "view", release)
	if err == nil {
		return nil
	}
	if !strings.Contains(err.Error(), "release not found") {
		return err
	}
	commit, err := command(ctx, "git", "rev-parse", "HEAD")
	if err != nil {
		return errors.Join(err, errors.New("this has to run inside the repository"))
	}
	_, err = gh(ctx, "gh", "release", "create", release, "--prerelease", "--latest=false", "--target", commit,
		"--title", "Official modules, files "+strings.TrimPrefix(release, "modules-"),
		"--notes", "The files that `cops module install` downloads. This is not a version of capiops.")
	return err
}
