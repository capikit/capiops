package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The address is put together here so that this file passes the check itself.
const at = "@"

func TestCheckPrivate(t *testing.T) {
	script, err := filepath.Abs("check-private.sh")
	if err != nil {
		t.Fatal(err)
	}
	support := "support" + at + "github.com"
	for _, c := range []struct {
		name, file, message string
		ok                  bool // for the last commit alone
	}{
		{"nothing private", "hello", "docs: hello", true},
		{"example data", "ana" + at + "example.com 203.0.113.10 /home/user postgres://capiops:password" + at + "db.example.com", "docs: hello", true},
		{"a file named with an at sign", at + "AGENTS.md", "docs: hello", true},
		{"a host that only looks like the example", "ana" + at + "myexample.com", "docs: hello", false},
		{"Dependabot's signature", "hello", "ci: bump\n\nSigned-off-by: dependabot[bot] <" + support + ">", true},
		{"the same address elsewhere in a message", "hello", "ci: ask " + support, false},
		{"the same address signed by another", "hello", "ci: bump\n\nSigned-off-by: Ana <" + support + ">", false},
		{"the same address in a file", "Signed-off-by: dependabot[bot] <" + support + ">", "docs: hello", false},
		{"an address after an escaped null", `printf '\060\000'` + "\nana" + at + "shop.io", "docs: hello", false},
		{"another address beside the signature", "hello", "ci: ana" + at + "shop.io\n\nSigned-off-by: dependabot[bot] <" + support + ">", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newRepository(t)
			r.commit("start", "start")
			r.commit(c.file, c.message)
			out, err := r.run("sh", script, "HEAD~1", "HEAD")
			if (err == nil) != c.ok || (!c.ok && !strings.Contains(out, "E-mail addresses")) {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}

// The first push of a repository shows every commit, and what a later one
// took out is still in them.
func TestCheckPrivateBeforeTheFirstPush(t *testing.T) {
	script, err := filepath.Abs("check-private.sh")
	if err != nil {
		t.Fatal(err)
	}
	r := newRepository(t)
	r.commit("start", "start")
	r.commit("hello", "docs: hello")
	if out, err := r.run("sh", script, "all", "HEAD"); err != nil {
		t.Errorf("nothing private: %v\n%s", err, out)
	}
	r.commit("ana"+at+"shop.io", "docs: hello")
	r.commit("hello", "docs: take the address out")
	if out, err := r.run("sh", script, "HEAD~2", "HEAD"); err != nil {
		t.Errorf("the change as a whole adds nothing private: %v\n%s", err, out)
	}
	if out, err := r.run("sh", script, "all", "HEAD"); err == nil || !strings.Contains(out, "ana"+at+"shop.io") {
		t.Errorf("an address in an old commit: %v\n%s", err, out)
	}
	if out, err := r.run("sh", script, "nowhere", "HEAD"); err == nil || !strings.Contains(out, "unknown revision") {
		t.Errorf("a base there is not: %v\n%s", err, out)
	}
}

// repository is a Git repository with one file.
type repository struct {
	t   *testing.T
	dir string
}

func newRepository(t *testing.T) repository {
	t.Helper()
	r := repository{t, t.TempDir()}
	if out, err := r.run("git", "init", "-q"); err != nil {
		t.Fatal(out, err)
	}
	return r
}

func (r repository) run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (r repository) commit(text, message string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte(text+"\n"), 0o644); err != nil {
		r.t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t" + at + "example.com", "commit", "-q", "-m", message}} {
		if out, err := r.run("git", args...); err != nil {
			r.t.Fatal(out, err)
		}
	}
}
