package core

import (
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
)

const giver = `
---
name: inner
vars: {who: , port: 80}
returns:
  version: ${{ saved.version }}
  tag: v${{ saved.all.tag }}-${{ who }}
  port: ${{ port }}
  all: ${{ saved.all }}
  list: [1, "${{ saved.version }}"]
steps:
  - {name: v, run: {script: "echo '1.2 \"x\"'", read_only: true}, save_as: version}
  - {name: j, run: {script: "echo '{\"tag\": 7}'", read_only: true}, save_as: all}
`

func TestReturns(t *testing.T) {
	d := t.TempDir()
	task := `
vars: {name: ana, port: 1}
steps:
  - task: {name: inner, vars: {who: "${{ name }}"}}
    save_as: got
  - name: use
    run: test "${{ saved.got.version }}|${{ saved.got.tag }}|${{ saved.got.port }}|${{ saved.got.all.tag }}|${{ saved.got.list.1 }}|${{ port }}" = '1.2 "x"|v7-ana|80|7|1.2 "x"|1'
  - {name: file, file: {content: "${{ saved.got.version }} ${{ saved.got.list }}", path: ` + d + `/f, state: present}}
  - {name: each, for: i in saved.got.list, if: "test ${{ i }} != 1", run: id}
  - {name: off, if: "false", task: {name: inner, vars: {who: x}}, save_as: none}
  - {name: empty, if: 'test -n "${{ saved.none.version }}"', run: id}
` + giver
	want := []string{"ok inner › v", "ok inner › j", "ran use", "changed file", "ran each", "skipped each", "skipped off", "skipped empty"}
	flow(t, false, task, want...)
	is(t, d+"/f", `1.2 "x" [1,"1.2 \"x\""]`)
	want[2], want[3], want[4] = "unknown use", "ok file", "unknown each"
	flow(t, true, task, want...)

	// Known before the run, through two tasks, and by a task that waits.
	flow(t, false, `
steps:
  - {run: echo z, save_as: z}
  - {task: {name: outer, vars: {a: "a${{ saved.z }}"}}, save_as: got}
  - {name: use, run: "test ${{ saved.got.deep }} = az"}
---
name: outer
vars: {a: }
returns: {deep: "${{ saved.in.b }}"}
steps:
  - {task: {name: inner, vars: {b: "${{ a }}"}}, save_as: in}
---
name: inner
vars: {b: }
returns: {b: "${{ b }}"}
steps: [{name: id, run: id}]
`, "ran echo z", "ran outer › inner › id", "ran use")

	// In --check, what cannot be known does not become an empty value.
	flow(t, true, `
steps:
  - {task: inner, save_as: got}
  - {name: use, file: {content: "${{ saved.got.v }}", path: `+d+`/g, state: present}}
---
name: inner
returns: {v: "${{ saved.v }}"}
steps: [{name: v, run: echo 1, save_as: v}]
`, "unknown inner › v", "unknown use (needs saved.got")

	// A field that is not there stops the host, and says where.
	flow(t, false, `
steps:
  - {task: inner, save_as: got}
  - {name: after, run: id}
---
name: inner
returns: {v: "${{ saved.v.nope }}"}
steps: [{name: v, run: "echo '{\"yes\": 1}'", save_as: v}]
`, "ran inner › v", `failed inner (line 8 (returns): v: ${{ saved.v.nope }}: there is no "nope"`)
}

func TestIsolated(t *testing.T) {
	inner := func(top string) string {
		return "\n---\nname: in\n" + top + "\nsteps:\n  - {run: 'echo ${{ x }}'}\n"
	}
	for text, want := range map[string]string{
		"vars: {x: 1}\nsteps: [{task: in}]" + inner(""):                                                                                          "the one of the task that called this has to be given",
		"steps: [{for: 'x in [1]', task: in}]" + inner(""):                                                                                       "the one of the task that called this has to be given",
		"steps: [{run: id, save_as: x}, {task: in}]" + inner(""):                                                                                 "the one of the task that called this has to be given",
		"steps: [{task: in}]" + inner("vars: {x: }"):                                                                                             "missing variable x: the task in needs it",
		"steps: [{task: {name: in, vars: {x: }}}]" + inner("vars: {x: }"):                                                                        "missing variable x: the task in needs it",
		"steps: [{task: {name: in, vars: {x: 1, y: 2}}}]" + inner("vars: {x: }"):                                                                 `unknown variable "y": the task in takes x`,
		"steps: [{task: {name: in, vars: {x: 1}}}]" + inner(""):                                                                                  "so it takes none",
		"steps: [{task: in, save_as: g}]" + inner("vars: {x: 1}"):                                                                                "gives nothing back",
		"steps: [{task: in}]" + inner("vars: {x: 1}\nreturns: {a: '${{ nope }}'}"):                                                               "unknown variable ${{ nope }}",
		"steps: [{task: in}]" + inner("vars: {x: 1}\nreturns: {a: '${{ vault.k }}'}"):                                                            "a password is not given back",
		"vars: {x: 1, y: '${{ x }}/a'}\nsteps: [{run: id}]":                                                                                      "the value of y cannot use ${{ x }}",
		"vars: {y: [{a: 'on ${{ host.name }}'}]}\nsteps: [{run: id}]":                                                                            "the value of y cannot use ${{ host.name }}",
		"vars: {x: }\nsteps: [{run: id}]":                                                                                                        "missing variable x: the task needs it, as in --var x=value",
		"returns: {a: '${{ nope }}'}\nsteps: [{run: id}]":                                                                                        "unknown variable ${{ nope }}",
		"steps: [{task: {name: in, vars: {x: 1}}, save_as: g}, {run: 'echo ${{ saved.g.b }}'}]" + inner("vars: {x: }\nreturns: {a: '${{ x }}'}"): `there is no "b"`,
	} {
		if got := attempt(t, text); !strings.Contains(got, want) {
			t.Errorf("%s:\n%s", text, got)
		}
	}
}

// What is of the host is seen by every task, and --var changes it for all.
func TestHostVariables(t *testing.T) {
	d := t.TempDir()
	files := map[string]string{"tasks/t.yaml": `
hosts: a
vars: {mine: 1}
steps:
  - {task: in}
  - {name: own, file: {content: "${{ mine }}", path: ` + d + `/own, state: present}}
---
name: in
vars: {mine: 5}
steps:
  - {name: f, file: {content: "${{ host.name }} ${{ dir }} ${{ mine }}", path: ` + d + `/f, state: present}}
`, project.HostsFile: "vars: {dir: /srv}\nhosts: {a: }"}
	runWith(t, t.Context(), Request{}, files)
	is(t, d+"/f", "a /srv 5")
	runWith(t, t.Context(), Request{Vars: project.Vars{"dir": "/new", "mine": "2"}}, files)
	is(t, d+"/f", "a /new 5")
	is(t, d+"/own", "2")
}
