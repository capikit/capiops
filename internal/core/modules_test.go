package core

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/proto"
)

// twice runs the same steps in --check, for real and again. The first two must
// say that everything changes, and the last one that nothing does.
func twice(t *testing.T, vars, steps string) []proto.Result {
	t.Helper()
	task := "hosts: a\nvars: {" + vars + "}\nsteps:\n" + steps
	n := strings.Count(steps, "\n  - ") + 1
	if _, got := run(t, t.Context(), task, true); statuses(got) != all("changed", n) {
		t.Errorf("check: %+v", got)
	}
	_, first := run(t, t.Context(), task, false)
	if statuses(first) != all("changed", n) {
		t.Errorf("first: %+v", first)
	}
	if _, got := run(t, t.Context(), task, false); statuses(got) != all("ok", n) {
		t.Errorf("second: %+v", got)
	}
	return first
}

func all(s string, n int) string { return strings.TrimSpace(strings.Repeat(s+" ", n)) }

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Error(err)
	}
	return string(b)
}

func TestFiles(t *testing.T) {
	d := t.TempDir()
	write(t, d+"/conf", "a=1\nb=2\n# end")
	write(t, d+"/old", "x")
	if err := os.MkdirAll(d+"/gone/inside", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/nowhere", d+"/link"); err != nil {
		t.Fatal(err)
	}
	twice(t, "d: "+d, `
  - directory: {path: "${{ d }}/new/deep", state: present, mode: 0750}
  - directory: {path: "${{ d }}/gone", state: absent}
  - file: {path: "${{ d }}/old", state: absent}
  - file: {path: "${{ d }}/empty", state: present, mode: 0600}
  - link: {path: "${{ d }}/link", target: conf, state: present}
  - lines: {path: "${{ d }}/conf", content: "b=3", match: "^b=", state: present}
  - lines: {path: "${{ d }}/link", content: "c=$1", state: present}
  - lines: {path: "${{ d }}/conf", match: "^a=", state: absent}
  - lines: {path: "${{ d }}/conf", name: mine, content: "x\ny\n", state: present}`[1:])
	if got := read(t, d+"/conf"); got != "b=3\n# end\nc=$1\n# BEGIN capiops: mine\nx\ny\n# END capiops: mine\n" {
		t.Errorf("%q", got)
	}
	twice(t, "d: "+d, `
  - lines: {path: "${{ d }}/conf", name: mine, content: z, state: present}`[1:])
	twice(t, "d: "+d, `
  - lines: {path: "${{ d }}/conf", name: mine, state: absent}
  - link: {path: "${{ d }}/link", state: absent}`[1:])
	if got := read(t, d+"/conf"); got != "b=3\n# end\nc=$1\n" {
		t.Errorf("%q", got)
	}
	twice(t, "d: "+d, `
  - lines: {path: "${{ d }}/conf", content: "c=$1\nd=4\ne=5\n", state: present}
  - lines: {path: "${{ d }}/conf", content: "# end\nb=3", state: absent}
  - file: {path: "${{ d }}/whole", content: "a\n", state: present, mode: 0600}`[1:])
	if got := read(t, d+"/conf") + read(t, d+"/whole"); got != "c=$1\nd=4\ne=5\na\n" {
		t.Errorf("%q", got)
	}
	if info, err := os.Stat(d + "/new/deep"); err != nil || info.Mode().Perm() != 0o750 {
		t.Errorf("%v %v", info, err)
	}
	for _, wrong := range []string{
		"directory: {path: " + d + "/conf, state: present}", "directory: {path: " + d + "/conf, state: absent}",
		"file: {path: " + d + "/new, state: absent}", "link: {path: " + d + "/conf, target: x, state: present}",
		"lines: {path: " + d + "/none, content: x, state: present}",
	} {
		if _, got := run(t, t.Context(), "hosts: a\nsteps: [{"+wrong+"}]", false); statuses(got) != "failed" {
			t.Errorf("%s: %+v", wrong, got)
		}
	}
}

func TestArchive(t *testing.T) {
	d := t.TempDir()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	for _, h := range []tar.Header{
		{Name: "app-1/", Typeflag: tar.TypeDir, Mode: 0o555},
		{Name: "app-1/run", Typeflag: tar.TypeReg, Mode: 0o755, Size: 2},
		{Name: "app-1/sub/x", Typeflag: tar.TypeReg, Mode: 0o644, Size: 2},
		{Name: "app-1/now", Typeflag: tar.TypeSymlink, Linkname: "run"},
		{Name: "app-1/same", Typeflag: tar.TypeLink, Linkname: "app-1/run"},
		{Name: "app-1/../../../up", Typeflag: tar.TypeReg, Mode: 0o644, Size: 2},
	} {
		if err := w.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			_, _ = w.Write([]byte("oi"))
		}
	}
	_, _ = w.Close(), z.Close()
	write(t, d+"/a.tar.gz", b.String())
	twice(t, "d: "+d, `
  - archive: {path: "${{ d }}/a.tar.gz", to: "${{ d }}/in/app", strip: 1}`[1:])
	if read(t, d+"/in/app/same") != "oi" || read(t, d+"/in/app/now") != "oi" {
		t.Error("the links are wrong")
	}
	if _, err := os.Stat(d + "/up"); err == nil {
		t.Error("it left the directory")
	}
	write(t, d+"/in/app/sub/x", "ok")
	if _, got := run(t, t.Context(), "hosts: a\nsteps: [{archive: {path: "+d+"/a.tar.gz, to: "+d+"/in/app, strip: 1}}]", false); got[0].Detail != "unpacked 1 item that was missing or different" {
		t.Errorf("%+v", got)
	}

	// A link that leads out, and a file through it.
	b.Reset()
	w = tar.NewWriter(&b)
	_ = w.WriteHeader(&tar.Header{Name: "out", Typeflag: tar.TypeSymlink, Linkname: d})
	_ = w.WriteHeader(&tar.Header{Name: "out/bad", Typeflag: tar.TypeReg, Mode: 0o644, Size: 2})
	_, _ = w.Write([]byte("oi"))
	_ = w.Close()
	write(t, d+"/bad.tar", b.String())
	if _, got := run(t, t.Context(), "hosts: a\nsteps: [{archive: {path: "+d+"/bad.tar, to: "+d+"/bad-in}}]", false); statuses(got) != "failed" {
		t.Errorf("%+v", got)
	}
	if _, err := os.Stat(d + "/bad"); err == nil {
		t.Error("it wrote through the link")
	}

	b.Reset()
	zw := zip.NewWriter(&b)
	f, _ := zw.Create("dir/f")
	_, _ = f.Write([]byte("oi"))
	_ = zw.Close()
	write(t, d+"/a.zip", b.String())
	twice(t, "d: "+d, `
  - archive: {path: "${{ d }}/a.zip", to: "${{ d }}/zip"}`[1:])
}

func TestDownloadAndWait(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/f" {
			w.WriteHeader(404)
			return
		}
		_, _ = w.Write([]byte("oi"))
	}))
	defer s.Close()
	d := t.TempDir()
	write(t, d+"/changed", "old")
	sum := sha256.Sum256([]byte("oi"))
	twice(t, "d: "+d+", u: '"+s.URL+"', s: "+hex.EncodeToString(sum[:]), `
  - http: {url: "${{ u }}/f", download_to: "${{ d }}/x/plain", mode: 0755}
  - http: {url: "${{ u }}/f", download_to: "${{ d }}/changed", sha256: "${{ s }}"}`[1:])
	if read(t, d+"/x/plain") != "oi" || read(t, d+"/changed") != "oi" {
		t.Error("content")
	}
	port := s.URL[strings.LastIndex(s.URL, ":")+1:]
	for step, want := range map[string]string{
		"wait: {port: " + port + "}":                                                                        "ok",
		"wait: {url: '" + s.URL + "/f'}":                                                                    "ok",
		"wait: {path: " + d + "/none, timeout: 1}":                                                          "failed",
		"wait: {url: '" + s.URL + "/none', timeout: 1}":                                                     "failed",
		"http: {url: '" + s.URL + "/none', download_to: " + d + "/n}":                                       "failed",
		"http: {url: '" + s.URL + "/f', download_to: " + d + "/n, sha256: " + strings.Repeat("0", 64) + "}": "failed",
	} {
		if _, got := run(t, t.Context(), "hosts: a\nsteps: [{"+step+"}]", false); statuses(got) != want {
			t.Errorf("%s: %+v", step, got)
		}
	}
	if left, _ := os.ReadDir(d); len(left) != 2 {
		t.Errorf("something was left behind: %v", left)
	}
}

func TestGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	d := t.TempDir()
	repo := filepath.Join(d, "repo")
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=x", "-c", "user.email=x@x", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", args, out)
		}
	}
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	git("init", "-q", "-b", "main")
	write(t, repo+"/f", "1")
	git("add", ".")
	git("commit", "-q", "-m", "1")
	git("tag", "-a", "v1", "-m", "v1")
	step := func(version string) string {
		return "  - git: {repo: \"${{ d }}/repo\", to: \"${{ d }}/copy\", version: \"" + version + "\"}"
	}
	twice(t, "d: "+d, step("v1"))
	write(t, repo+"/f", "2")
	git("commit", "-qam", "2")
	twice(t, "d: "+d, step(""))
	if read(t, d+"/copy/f") != "2" {
		t.Error("it was not updated")
	}
	write(t, d+"/copy/f", "by hand")
	for _, v := range []string{"v1", "none"} {
		if _, got := run(t, t.Context(), "hosts: a\nvars: {d: "+d+"}\nsteps:\n"+step(v), false); statuses(got) != "failed" {
			t.Errorf("%s: %+v", v, got)
		}
	}
	if read(t, d+"/copy/f") != "by hand" {
		t.Error("what was made by hand was lost")
	}
}
