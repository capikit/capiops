package deploy

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"aead.dev/minisign"
)

// The installer takes a release only with its owner's signature for that
// version.
func TestInstallerChecksWhoSigned(t *testing.T) {
	if runtime.GOOS != "linux" || os.Getuid() == 0 {
		t.Skip("installs in a home folder, on Linux")
	}
	if out, _ := exec.Command("openssl", "pkeyutl", "-help").CombinedOutput(); !strings.Contains(string(out), "-rawin") {
		if os.Getenv("CI") != "" {
			t.Fatal("openssl 3 is needed")
		}
		t.Skip("no openssl 3")
	}
	newKey := func() (minisign.PublicKey, minisign.PrivateKey) {
		pub, priv, err := minisign.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return pub, priv
	}
	pub, priv := newKey()
	_, stranger := newKey()
	binary := []byte("#!/bin/sh\necho capiops v1.2.3\n")
	sums := []byte(fmt.Sprintf("%x  capiops_linux_amd64\n%x  capiops_linux_arm64\n%x  THIRD_PARTY_NOTICES.txt\n", sha256.Sum256(binary), sha256.Sum256(binary), sha256.Sum256(nil)))
	sign := func(k minisign.PrivateKey, comment string) []byte {
		return minisign.SignWithComments(k, sums, comment, "")
	}
	good := sign(priv, "capiops v1.2.3")
	for _, c := range []struct {
		name      string
		signature []byte
		sums      []byte
		args      []string
		want      string // "" installs
	}{
		{"signed", good, sums, []string{"--version", "v1.2.3"}, ""},
		{"signed, the latest", good, sums, nil, ""},
		{"not signed", nil, sums, nil, "is not signed"},
		{"not signed, on request", nil, sums, []string{"--skip-signature"}, ""},
		{"another key", sign(stranger, "capiops v1.2.3"), sums, nil, "not from capiops's key"},
		{"another version", sign(priv, "capiops v1.2.2"), sums, []string{"--version", "v1.2.3"}, "another release"},
		{"a list of modules", sign(priv, "capiops modules 2026-05-01T00:00:00Z"), sums, []string{"--version", "v1.2.3"}, "another release"},
		{"a list of modules, as the latest", sign(priv, "capiops modules 2026-05-01T00:00:00Z"), sums, nil, "another release"},
		{"a sister's release", sign(priv, "capibox v1.2.3"), sums, []string{"--version", "v1.2.3"}, "another release"},
		{"a comment that was changed", []byte(strings.Replace(string(good), "v1.2.3", "v1.2.4", 1)), sums, nil, "not from capiops's key"},
		{"other sums", good, append([]byte("\n"), sums...), nil, "not from capiops's key"},
		{"not a signature", []byte("hello\n"), sums, nil, "not from capiops's key"},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var b []byte
				switch file := filepath.Base(r.URL.Path); {
				case file == "SHA256SUMS":
					b = c.sums
				case file == "SHA256SUMS.minisig":
					b = c.signature
				case strings.HasPrefix(file, "capiops_linux_"):
					b = binary
				}
				if b == nil {
					http.NotFound(w, r)
					return
				}
				_, _ = w.Write(b)
			}))
			defer srv.Close()
			home := t.TempDir()
			// From standard input, as "curl | sh" gives it.
			script, err := os.Open("setup.sh")
			if err != nil {
				t.Fatal(err)
			}
			defer script.Close()
			cmd := exec.Command("bash", append([]string{"-s", "--"}, c.args...)...)
			cmd.Dir, cmd.Stdin = home, script
			cmd.Env = append(os.Environ(), "HOME="+home, "TMPDIR="+t.TempDir(), "CAPIOPS_DOWNLOAD_URL="+srv.URL, "CAPIOPS_PUBLIC_KEY="+pub.String())
			out, err := cmd.CombinedOutput()
			_, missing := os.Stat(filepath.Join(home, ".local/bin/cops"))
			if c.want == "" && (err != nil || missing != nil) || c.want != "" && (err == nil || missing == nil || !strings.Contains(string(out), c.want)) {
				t.Errorf("want %q: %v, %v\n%s", c.want, err, missing, out)
			}
		})
	}
}

// Installing puts one file in place, a newer one takes its place, and
// uninstalling leaves the projects.
func TestInstallUpgradeUninstall(t *testing.T) {
	if runtime.GOOS != "linux" || os.Getuid() == 0 {
		t.Skip("installs in a home folder, on Linux")
	}
	builds, home := t.TempDir(), t.TempDir()
	bin, mine := filepath.Join(home, ".local/bin/cops"), filepath.Join(home, ".local/share/capiops/projects/shop")
	if err := os.MkdirAll(mine, 0o700); err != nil {
		t.Fatal(err)
	}
	run := func(path string, args ...string) (string, error) {
		cmd := exec.Command("bash", append([]string{"setup.sh"}, args...)...)
		cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+path+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	for _, c := range []struct{ version, says string }{
		{"v1.2.3", "capiops v1.2.3 installed  ~/.local/bin/cops"},
		{"v1.2.3", "v1.2.3 is already installed"},
		{"v1.2.4", "installed, in the place of v1.2.3"},
	} {
		build := filepath.Join(builds, c.version)
		if err := os.WriteFile(build, []byte("#!/bin/sh\necho capiops "+c.version+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		out, err := run(filepath.Dir(bin)+":", "--binary", build)
		if err != nil || !strings.Contains(out, c.says) || strings.Contains(out, "PATH") || !strings.Contains(out, "  cops init") {
			t.Fatalf("%s: %v\n%s", c.version, err, out)
		}
		if out, err := exec.Command(bin, "version").Output(); err != nil || string(out) != "capiops "+c.version+"\n" {
			t.Fatalf("after installing %s: %q %v", c.version, out, err)
		}
	}
	// Who does not have the folder in the PATH is told how to run it.
	if out, err := run("", "--binary", filepath.Join(builds, "v1.2.4")); err != nil || !strings.Contains(out, "is not on your PATH") || !strings.Contains(out, "  ~/.local/bin/cops init") {
		t.Errorf("%v\n%s", err, out)
	}
	if out, err := run("", "--binary", "/etc/hostname"); err == nil || !strings.Contains(out, "does not run") {
		t.Errorf("%v\n%s", err, out)
	}
	if out, err := run("", "--uninstall"); err != nil || !strings.Contains(out, "Program removed") {
		t.Errorf("%v\n%s", err, out)
	}
	if _, err := os.Lstat(bin); !os.IsNotExist(err) {
		t.Errorf("it is still there: %v", err)
	}
	if _, err := os.Stat(mine); err != nil {
		t.Errorf("the projects went with the program: %v", err)
	}
	if out, err := run("", "--clean"); err == nil || !strings.Contains(out, "there is no option --clean") {
		t.Errorf("an option that does not exist: %v\n%s", err, out)
	}
	if out, err := exec.Command("sh", "setup.sh", "--help").CombinedOutput(); err == nil && !strings.Contains(string(out), "--purge") || err != nil && !strings.Contains(string(out), "needs bash") {
		t.Errorf("with another shell: %v\n%s", err, out)
	}
}

// --purge leaves nothing of capiops, and does not touch what is not of it.
func TestPurge(t *testing.T) {
	if runtime.GOOS != "linux" || os.Getuid() == 0 {
		t.Skip("installs in a home folder, on Linux")
	}
	setup := func(t *testing.T) (home string, run func(env []string, args ...string) (string, error)) {
		home = t.TempDir()
		for path, text := range map[string]string{
			".local/bin/cops":                                 "#!/bin/sh\necho capiops v1.2.3\n",
			".local/bin/other":                                "",
			".local/share/capiops/.capiops/home.db":           "",
			".local/share/capiops/projects/inside/hosts.yaml": "",
			".local/share/other/data":                         "",
			".config/capiops/config.yaml":                     "",
			".config/other/config":                            "",
			"run/capiops/socket":                              "",
			"run/other":                                       "",
			"my shop/hosts.yaml":                              "",
			"my shop/tasks/site.yaml":                         "",
			"my shop/.capiops/project.db":                     "",
			"my shop/.git/HEAD":                               "",
			"not-a-project/.capiops/x":                        "",
		} {
			at := filepath.Join(home, path)
			if err := errors.Join(os.MkdirAll(filepath.Dir(at), 0o700), os.WriteFile(at, []byte(text), 0o700)); err != nil {
				t.Fatal(err)
			}
		}
		for name, to := range map[string]string{"shop": "my shop", "gone": "gone", "other": "not-a-project"} {
			if err := os.Symlink(filepath.Join(home, to), filepath.Join(home, ".local/share/capiops/projects", name)); err != nil {
				t.Fatal(err)
			}
		}
		return home, func(env []string, args ...string) (string, error) {
			cmd := exec.Command("bash", append([]string{"setup.sh"}, args...)...)
			cmd.Env = append(append(os.Environ(), "HOME="+home, "XDG_DATA_HOME=", "XDG_CONFIG_HOME=", "XDG_RUNTIME_DIR="+home+"/run", "CAPIOPS_HOME="), env...)
			// Without a terminal, so that nothing can be asked.
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			out, err := cmd.CombinedOutput()
			return string(out), err
		}
	}
	look := func(t *testing.T, home string, there bool, paths ...string) {
		t.Helper()
		for _, p := range paths {
			if _, err := os.Lstat(filepath.Join(home, p)); (err == nil) != there {
				t.Errorf("%s: want there=%v, %v", p, there, err)
			}
		}
	}
	mine := []string{".local/bin/other", ".local/share/other/data", ".config/other/config", "run/other", "my shop/hosts.yaml", "my shop/tasks/site.yaml", "my shop/.git/HEAD", "not-a-project/.capiops/x"}
	its := []string{".local/bin/cops", ".local/share/capiops", ".config/capiops", "run/capiops", "my shop/.capiops"}

	t.Run("without a question", func(t *testing.T) {
		home, run := setup(t)
		out, err := run(nil, "--purge", "--yes")
		if err != nil || !strings.Contains(out, "All of the project inside") || !strings.Contains(out, "Nothing else of capiops") {
			t.Errorf("%v\n%s", err, out)
		}
		look(t, home, false, its...)
		look(t, home, true, mine...)
		if out, err := run(nil, "--purge", "--yes"); err == nil || !strings.Contains(out, "there is nothing of capiops here") {
			t.Errorf("the second time: %v\n%s", err, out)
		}
	})
	for name, c := range map[string]struct {
		env  []string
		args []string
		want string
	}{
		"nobody to ask":     {nil, []string{"--purge"}, "add --yes"},
		"a home of its own": {[]string{"CAPIOPS_HOME=/srv/mine"}, []string{"--purge", "--yes"}, "/srv/mine"},
		"yes to an install": {nil, []string{"--yes"}, "only for --purge"},
	} {
		t.Run(name, func(t *testing.T) {
			home, run := setup(t)
			if out, err := run(c.env, c.args...); err == nil || !strings.Contains(out, c.want) {
				t.Errorf("%v\n%s", err, out)
			}
			look(t, home, true, its...)
			look(t, home, true, mine...)
		})
	}
}
