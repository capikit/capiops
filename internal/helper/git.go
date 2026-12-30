package helper

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"github.com/capikit/capiops/internal/proto"
)

var commit = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

func (s *session) git(g proto.Git) (changed bool, detail, output string, err error) {
	at, err := placeOf(g.To, true)
	if err != nil {
		return false, "", "", err
	}
	defer at.done(&err)
	inside, err := os.ReadDir(at.path)
	fresh, missing := len(inside) == 0, err
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, "", "", err
	}
	if _, err := os.Lstat(at.path + "/.git"); err != nil && !fresh {
		return false, "", "", fmt.Errorf("%s already has other files", g.To)
	}
	if _, err := exec.LookPath("git"); err != nil {
		if s.check { // an earlier step may install it
			return true, "would clone it", "", nil
		}
		return false, "", "", errors.New("this host does not have git: install it with the module package")
	}
	// It never stops to ask for a password, and the owner of the directory can be another.
	env := map[string]string{"GIT_TERMINAL_PROMPT": "0", "LC_ALL": "C"}
	if os.Getenv("GIT_SSH_COMMAND") == "" {
		env["GIT_SSH_COMMAND"] = "ssh -o BatchMode=yes"
	}
	ctx := s.ctx
	git := func(args ...string) (string, error) {
		return command(ctx, env, "git", append([]string{"-c", "safe.directory=" + at.real}, args...)...)
	}
	// A repository has settings that run programs, so who can write them is who
	// runs git, and never root in their name.
	enter := func() error {
		who, err := gitOwner(at.path)
		if err != nil {
			return err
		}
		ctx = context.WithValue(ctx, inDir{}, at.path)
		if who != nil {
			ctx, env["HOME"] = context.WithValue(ctx, asUser{}, who.id), who.home
		}
		return nil
	}

	want := g.Version
	if !commit.MatchString(want) {
		// Only what matters: a big repository has thousands of them.
		names := []string{"HEAD"}
		if g.Version != "" {
			names = []string{"refs/heads/" + g.Version, "refs/tags/" + g.Version + "^{}", "refs/tags/" + g.Version}
		}
		refs, err := git(append([]string{"ls-remote", "--", g.Repo}, names...)...)
		if err != nil {
			return false, "", refs, errors.New("the repository did not answer")
		}
		if want = find(refs, names); want == "" {
			return false, "", "", fmt.Errorf("the repository has no branch nor tag %q", g.Version)
		}
	}
	short := want[:7]
	if fresh {
		detail = s.did("cloned at ", "clone at ") + short
		if s.check {
			return true, detail, "", nil
		}
		if errors.Is(missing, os.ErrNotExist) {
			if err := errors.Join(at.parents(), os.Mkdir(at.path, 0o755)); err != nil {
				return false, "", "", err
			}
		}
		if err := enter(); err != nil {
			return false, "", "", err
		}
		if output, err = git("clone", "-q", "--no-checkout", "--", g.Repo, "."); err != nil {
			if missing != nil {
				_ = os.Remove(at.path)
			}
			return false, "", output, fmt.Errorf("git clone: %w", err)
		}
	} else {
		if err := enter(); err != nil {
			return false, "", "", err
		}
		now, err := git("rev-parse", "HEAD")
		if err == nil && now == want {
			return false, "", "", nil
		}
		if dirty, _ := git("status", "--porcelain", "--untracked-files=no"); dirty != "" {
			return false, "", dirty, errors.New("there are changes made by hand, and they would be lost")
		}
		detail = short
		if len(now) >= 7 {
			detail = now[:7] + " → " + short
		}
		if s.check {
			return true, detail, "", nil
		}
		if output, err = git("remote", "set-url", "origin", g.Repo); err == nil {
			output, err = git("fetch", "-q", "--tags", "--force", "origin")
		}
		if err != nil {
			return false, "", output, fmt.Errorf("git fetch: %w", err)
		}
	}
	if output, err = git("checkout", "-q", "--detach", want); err != nil {
		return false, "", output, fmt.Errorf("git checkout: %w", err)
	}
	return true, detail, "", nil
}

// find gives the commit of the first name that ls-remote found.
func find(refs string, names []string) string {
	for _, name := range names {
		for line := range strings.Lines(refs) {
			if sum, ref, _ := strings.Cut(strings.TrimSpace(line), "\t"); ref == name && commit.MatchString(sum) {
				return sum
			}
		}
	}
	return ""
}

type gitUser struct {
	id   *syscall.Credential
	home string
}

// gitOwner is who owns the repository in dir, when this is root and they are not.
func gitOwner(dir string) (*gitUser, error) {
	if os.Geteuid() != 0 {
		return nil, nil
	}
	for _, path := range []string{dir, dir + "/.git"} {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		uid, gid := ownerOf(info)
		if uid == 0 {
			continue
		}
		who := &gitUser{&syscall.Credential{Uid: uint32(uid), Gid: uint32(gid)}, "/"}
		if u, err := user.LookupId(strconv.Itoa(uid)); err == nil {
			who.home = u.HomeDir
		}
		return who, nil
	}
	return nil, nil
}
