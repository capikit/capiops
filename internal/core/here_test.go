package core

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/project/tasktest"
	"github.com/capikit/capiops/internal/proto"
	"github.com/capikit/capiops/internal/remote"
)

func web(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var seen []string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "auth=%q x=%q", r.Header.Get("Authorization"), r.Header.Get("X-T"))
	}))
	t.Cleanup(other.Close)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		seen = append(seen, strings.TrimSpace(r.Method+" "+r.URL.String()+" "+r.Header.Get("Content-Type")+" "+r.Header.Get("Authorization")+r.Header.Get("X-T")+" "+string(body)))
		mu.Unlock()
		switch r.URL.Path {
		case "/json":
			_, _ = io.WriteString(w, `{"tag":"v2","n":12345678901234567890,"items":[{"id":7}],"none":null}`)
		case "/away":
			http.Redirect(w, r, other.URL+"/x", http.StatusFound)
		case "/missing":
			w.WriteHeader(404)
			_, _ = io.WriteString(w, "no such thing")
		case "/empty":
			w.WriteHeader(204)
		default:
			_, _ = io.WriteString(w, "ok")
		}
	}))
	t.Cleanup(s.Close)
	return s, &seen
}

func TestHTTP(t *testing.T) {
	s, seen := web(t)
	d := t.TempDir()
	write(t, d+"/secret", "local file")
	vars := "vars: {u: '" + s.URL + "', d: " + d + ", quote: 'a\"b\\c', key: '${{ vault.k }}', port: 80}\nsteps:\n"
	got := flow(t, false, vars+`
  - {name: a, http: "${{ u }}/json", save_as: all}
  - {name: b, http: {url: "${{ u }}/json", headers: {X: "${{ saved.all.tag }}"}}, save_as: again}
  - {name: c, run: "echo ${{ saved.all.n }}"}
  - {name: d, run: "echo ${{ saved.all.items.0.id }}"}
  - {name: e, http: {url: "${{ u }}/p", send_json: {q: "${{ quote }}", n: 1, on: true, z: null, l: ["${{ port }}", 2.5], t: "${{ saved.all.tag }}"}, headers: {Authorization: "Bearer ${{ key }}"}}}
  - {name: f, http: {url: "${{ u }}/p?a=1", query: {b: "x y&z"}, send_form: {k: "1&2"}, method: put}}
  - {name: g, http: {url: "${{ u }}/p", send_text: "@${{ d }}/secret", headers: {X-T: 'say "hi" \n'}}}
  - {name: h, http: {url: "${{ u }}/missing", expect_status: [200, 404]}}
  - {name: i, http: {url: "${{ u }}/empty", method: DELETE, user: me, password: "${{ key }}"}}
  - {name: j, http: {url: "${{ u }}/away", headers: {Authorization: "${{ key }}", X-T: "${{ key }}"}}}
  - {name: k, http: {url: "${{ u }}/away", method: POST, expect_status: 302}}
`, "ok a (200, saved in all)", "ok b (200, saved in again)", "ran c", "ran d", "ran e (200)", "ran f", "ran g", "ok h (404)", "ran i (204)", "ok j", "ran k (302)")
	if len(got) != 11 {
		t.Fatal(got)
	}
	if got[0].Output != "" || got[2].Output != "12345678901234567890" || got[3].Output != "7" || got[9].Output != `auth="" x=""` {
		t.Errorf("%+v", got)
	}
	for i, want := range map[int]string{
		2: `POST /p application/json Bearer s3nh4-longa {"l":["80",2.5],"n":1,"on":true,"q":"a\"b\\c","t":"v2","z":null}`,
		3: "PUT /p?a=1&b=x+y%26z application/x-www-form-urlencoded  k=1%262",
		4: "POST /p  say \"hi\" \\n @" + d + "/secret",
		6: "DELETE /empty  Basic bWU6czNuaDQtbG9uZ2E=",
	} {
		if (*seen)[i] != want {
			t.Errorf("%d: %s\nwant %s", i, (*seen)[i], want)
		}
	}

	*seen = nil
	flow(t, true, vars+`
  - {name: a, http: "${{ u }}/json", save_as: all}
  - {name: b, http: {url: "${{ u }}/p", send_text: x}}
  - {name: c, http: {url: "${{ u }}/p", send_text: x, read_only: true}}
`, "ok a", "unknown b", "ok c")
	if len(*seen) != 2 {
		t.Errorf("--check sent something: %v", *seen)
	}
	for step, want := range map[string]string{
		`{url: "${{ u }}/missing"}`:                            "failed x (the answer was 404)",
		`{url: "http://127.0.0.1:1/"}`:                         "failed x (dial tcp 127.0.0.1:1: ",
		`{url: "${{ u }}/missing", download_to: "${{ d }}/n"}`: "failed x (downloading: the answer was 404)",
	} {
		flow(t, false, vars+"  - {name: x, http: "+step+"}", want)
	}
}

// many runs a task in several hosts, and gives back the plans too.
func many(t *testing.T, check bool, hosts string, files map[string]string) (map[string][]proto.Result, string) {
	t.Helper()
	dir := t.TempDir()
	files[project.HostsFile] = hosts
	for name, text := range files {
		if i := strings.LastIndex(name, "/"); i > 0 {
			if err := exec.Command("mkdir", "-p", dir+"/"+name[:i]).Run(); err != nil {
				t.Fatal(err)
			}
		}
		write(t, dir+"/"+name, tasktest.List(name, text))
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := p.Task("t")
	if err != nil {
		t.Fatal(err)
	}
	job, err := Prepare(p, Request{Task: tk, Check: check, Remote: remote.Options{Command: local}, Secret: func(string) (string, error) { return "s3nh4-longa", nil }})
	if err != nil {
		t.Fatal(err)
	}
	plans := ""
	for _, b := range job.plans {
		text, _ := json.Marshal(b.Plan)
		plans += string(text)
	}
	got := map[string][]proto.Result{}
	job.Run(t.Context(), func(e Event) {
		if e.Result != nil {
			got[e.Host] = append(got[e.Host], *e.Result)
		}
	})
	return got, plans
}

func TestHere(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CAPIOPS_MASTER_PASSWORD", "do not show")
	files := map[string]string{"tasks/t.yaml": `
hosts: all
vars: {d: ` + d + `, key: "${{ vault.k }}"}
steps:
  - {name: where, run: 'pwd; echo "${{ host.name }} ${{ key }} ${CAPIOPS_MASTER_PASSWORD:-hidden}"', here: true}
  - name: build
    here: once
    run: echo x >> "${{ d }}/count"; mkdir -p files; echo "built" > files/app
  - {name: id, here: once, run: 'echo "$$"', save_as: id}
  - copy: {from: app, to: "${{ d }}/${{ host.name }}"}
  - {name: use, if_changed: build, run: 'echo "${{ saved.id }}"'}
  - {name: no, here: true, if: "false", run: id, save_as: none}
  - {name: each, for: 'i in [1, 2]', here: once, run: 'echo "${{ i }}" >> "${{ d }}/each"'}
`}
	got, plans := many(t, true, "hosts: {a: , b: , c: }", files)
	same(t, got["b"], "unknown where (here)", "unknown build", "unknown id", "unknown app (needs app", "unknown use", "skipped no (here, the condition", "unknown each", "unknown each")
	got, plans = many(t, false, "hosts: {a: , b: , c: }", files)
	if strings.Contains(plans, "longa") {
		t.Error("the secret of a step that is done here went to the host")
	}
	same(t, got["b"], "ran where (here)", "ran build (here, ", "ran id (here, ", "changed "+d+"/b", "ran use", "skipped no (here, the condition was not met)", "ran each [1] (here, ", "ran each [2] (here, ")
	if out := got["b"][0].Output; !strings.Contains(out, "\nb *** hidden") {
		t.Error(out)
	}
	if read(t, d+"/count") != "x\n" || read(t, d+"/each") != "1\n2\n" || read(t, d+"/c") != "built\n" {
		t.Errorf("%q %q", read(t, d+"/count"), read(t, d+"/each"))
	}
	if a, b := got["a"][4].Output, got["b"][4].Output; a == "" || a != b {
		t.Errorf("once has the same answer everywhere: %q %q", a, b)
	}

	// One failure is of everybody.
	got, _ = many(t, false, "hosts: {a: , b: }", map[string]string{"tasks/t.yaml": "hosts: all\nsteps:\n  - {name: x, here: once, run: exit 3}\n  - run: id"})
	first, other := "a", "b"
	if strings.Contains(got["a"][0].Detail, "failed with") {
		first, other = "b", "a"
	}
	same(t, got[first], "failed x (here, one time only, exited with code 3)")
	same(t, got[other], "failed x (here, it failed with "+first+": exited with code 3)")
}
