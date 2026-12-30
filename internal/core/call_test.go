package core

import (
	"os"
	"strings"
	"testing"
)

func TestCall(t *testing.T) {
	d := t.TempDir()
	files := map[string]string{
		"tasks/lib.yaml": "hosts: nobody\nvars: {port: 80, dir: , who: x, v: none}\nsteps:\n  - task: {name: inner, vars: {dir: '${{ dir }}', port: '${{ port }}', who: '${{ who }}', v: '${{ v }}'}}\n---\nname: inner\nvars: {dir: , port: , who: , v: }\nsteps:\n  - {name: w, file: {path: '${{ dir }}/${{ who }}', content: '${{ port }} ${{ v }}', state: present}}\n",
		"tasks/t.yaml": `
hosts: a
vars: {dir: ` + d + `, who: x, key: "${{ vault.k }}"}
steps:
  - {run: echo 7, save_as: v}
  - {name: first, task: {name: lib, vars: {dir: "${{ dir }}", v: "${{ saved.v }}"}}}
  - {for: 'who in [y, z]', task: {name: lib, vars: {dir: "${{ dir }}", who: "${{ who }}2", port: "${{ saved.v }}", v: "${{ saved.v }}"}}}
  - {if: "false", task: here one}
  - {name: say, if_changed: first, run: id}
  - task: {name: here one, vars: {list: [1, "${{ key }}"]}}
---
name: here one
vars: {list: [0, 0]}
steps:
  - {run: echo in, save_as: own}
  - {here: true, run: 'echo "${{ saved.own }} ${{ list.1 }}"; env | grep -c "^k[e]y=" || true'}
  - {for: n in list, run: 'echo "${{ n }}"'}
`}
	files["tasks/t.yaml"] = strings.Replace(files["tasks/t.yaml"], "{for: 'who in [y, z]'", "{for: 'one in [y, z]'", 1)
	files["tasks/t.yaml"] = strings.Replace(files["tasks/t.yaml"], `who: "${{ who }}2"`, `who: "${{ one }}2"`, 1)
	_, got := runWith(t, t.Context(), Request{}, files)
	same(t, got, "ran", "changed first › inner › w", "changed lib [y] › inner › w", "changed lib [z] › inner › w", "skipped here one", "ran say",
		"ran here one › ", "ran here one › ", "ran here one › ", "ran here one › ")
	is(t, d+"/x", "80 7")
	is(t, d+"/y2", "7 7")
	if len(got) > 7 && got[7].Output != "in ***\n0" {
		t.Errorf("%q", got[7].Output)
	}
	if os.Geteuid() != 0 {
		files = map[string]string{"tasks/r.yaml": "sudo: true\nsteps: [{run: id}]", "tasks/t.yaml": "hosts: a\nsteps: [{task: r}]"}
		_, got = runWith(t, t.Context(), Request{}, files)
		same(t, got, "failed r (the task r needs root: write `sudo: true`")
	}
	for step, want := range map[string]string{
		`{task: "${{ saved.v }}"}`: "cannot choose a task", "{task: in}\n  - {run: 'echo ${{ saved.own }}'}\n---\nname: in\nsteps:\n  - {run: id, save_as: own}": "unknown variable ${{ saved.own }}", `{task: t}`: "calls itself", `{task: }`: "say which task", `{here: true, task: x}`: "here is only for",
	} {
		if text := attempt(t, "steps:\n  - {run: echo x, save_as: v}\n  - "+step); !strings.Contains(text, want) {
			t.Errorf("%s: %s", step, text)
		}
	}
}
