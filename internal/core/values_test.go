package core

import (
	"os"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/project/tasktest"
	"github.com/capikit/capiops/internal/remote"
)

func is(t *testing.T, path, want string) {
	t.Helper()
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("%s = %q\nwant %q", path, got, want)
	}
}

// attempt gives everything that a wrong task says, before or during the run.
func attempt(t *testing.T, task string) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir+"/"+project.HostsFile, "hosts: {a: }")
	if err := os.Mkdir(dir+"/tasks", 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir+"/tasks/t.yaml", tasktest.List("tasks/t.yaml", "hosts: a\n"+task))
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := p.Task("t")
	if err != nil {
		return err.Error()
	}
	job, err := Prepare(p, Request{Task: tk, Remote: remote.Options{Command: local}})
	if err != nil {
		return err.Error()
	}
	text := ""
	job.Run(t.Context(), func(e Event) {
		if e.Result != nil {
			text += e.Result.Detail + " " + e.Result.Output + "\n"
		}
	})
	return text
}

const site = `
vars:
  key: "${{ vault.k }}"
  site:
    name: Capivara
    ports: [80, 8080]
    version: 1.10
    mode: 0644
    owner: {name: ana, pass: "${{ vault.k }}"}
  users:
    - {name: ana, groups: [adm, dev]}
    - {name: bia, groups: []}
steps:
`

func TestValues(t *testing.T) {
	d := t.TempDir()
	flow(t, false, site+`
  - file: {content: "${{ site.name }} ${{ site.ports.1 }} ${{ site.version }} ${{ site.mode }} ${{ site.owner.pass }}", path: `+d+`/a, state: present}
  - file: {content: "${{ site.owner }}", path: `+d+`/b, state: present}
  - {name: shell, run: "test \"${{ site.name }} ${{ site.ports.0 }} ${{ site.version }} ${{ site.owner.pass }}\" = 'Capivara 80 1.10 s3nh4-longa'"}
  - {name: own, run: "site_dir=/x; test $site_dir = /x"}
  - {name: port, for: p in site.ports, run: "echo ${{ p }} >> `+d+`/c"}
  - {name: who, for: user in users, run: "echo ${{ user.name }} ${{ user.groups }} >> `+d+`/c"}
  - {name: yes, if: "test ${{ site.version }} = 1.10", run: "true"}
  - {name: nested, for: 'u in [{n: a, l: [1, "${{ site.name }}"]}]', run: "echo ${{ u.l.1 }} >> `+d+`/c"}
`, "changed", "changed", "ran shell", "ran own", "ran port", "ran port", "ran who", "ran who", "ran yes", "ran nested")
	is(t, d+"/a", "Capivara 8080 1.10 0644 s3nh4-longa")
	is(t, d+"/b", `{"name":"ana","pass":"s3nh4-longa"}`)
	is(t, d+"/c", "80\n8080\nana [\"adm\",\"dev\"]\nbia []\nCapivara\n")
}

func TestSavedValues(t *testing.T) {
	s, seen := web(t)
	d := t.TempDir()
	begin := "vars: {u: '" + s.URL + "', d: " + d + "}\nsteps:\n  - {name: get, http: \"${{ u }}/json\", save_as: r}\n"
	flow(t, false, begin+`
  - file: {content: "${{ saved.r.tag }} ${{ saved.r.items.0.id }}", path: "${{ d }}/a", state: present}
  - {name: if, if: "test ${{ saved.r.tag }} = v2", run: "echo ${{ saved.r.n }}"}
  - {name: not, if: "test ${{ saved.r.tag }} = v3", run: "true"}
  - {name: each, for: i in saved.r.items, run: "echo ${{ i.id }} > ${{ d }}/b"}
  - {name: post, http: {url: "${{ u }}/p", send_json: {all: "${{ saved.r.items }}", text: "is ${{ saved.r.items }}"}}}
  - {name: json, run: "echo '{\"a\": {\"b\": \"$(touch x); c\"}}'", save_as: mine}
  - {name: safe, run: "test \"${{ saved.mine.a.b }}\" = '$(touch x); c'"}
`, "ok get", "changed", "ran if", "skipped not", "ran each", "ran post", "ran json", "ran safe")
	is(t, d+"/a", "v2 7")
	is(t, d+"/b", "7\n")
	if got := (*seen)[1]; !strings.Contains(got, `{"all":[{"id":7}],"text":"is [{\"id\":7}]"}`) {
		t.Error(got)
	}
	for step, want := range map[string]string{
		`file: {content: "${{ saved.r.tga }}", path: /tmp/never, state: present}`: `there is no "tga": it has items, n, none, tag`,
		`run: "echo ${{ saved.r.tga }}"`:                                          "${{ saved.r.tga }}: there is no",
		`if: "test ${{ saved.r.tga }} = 1", run: "true"`:                          "${{ saved.r.tga }}: there is no",
		`for: i in saved.r, run: "true"`:                                          "needs a list, and this is a group",
		`file: {content: "${{ u.x }}", path: /tmp/never, state: present}`:         "u is not JSON",
		`copy: {from: "${{ saved.r.tag }}", to: /tmp/never}`:                      "cannot choose a file of this computer",
	} {
		if text := attempt(t, begin+"  - {name: x, "+step+"}"); !strings.Contains(text, want) {
			t.Errorf("%s: %s", step, text)
		}
	}
	big := `  - {name: big, run: "printf '{\"a\":\"%s\",\"b\":\"x\"}' \"$(head -c 300000 /dev/zero | tr '\\0' z)\"", save_as: big}` + "\n"
	flow(t, false, "steps:\n"+big+`  - {name: part, run: "test ${{ saved.big.b }} = x"}`, "ran big", "ran part")
	flow(t, false, "steps:\n"+big+`  - {name: all, run: "echo ${{ saved.big }}"}`, "ran big", "failed all (${{ saved.big }} has 292 KB, too much")
	flow(t, false, "steps:\n"+`  - {name: e, if: "false", run: "echo", save_as: e}
  - {name: f, if: "test -n \"${{ saved.e.x }}\"", run: "true"}`, "skipped e", "skipped f")
	flow(t, true, begin+`
  - {name: x, http: {url: "${{ u }}/p", send_text: x}, save_as: p}
  - {name: y, if: "test ${{ saved.p.id }} = 1", run: "true"}
  - {name: z, if: "test ${{ saved.r.tag }} = v3", run: "true"}`, "ok get", "unknown x", "unknown y (needs saved.p", "skipped z")
}
