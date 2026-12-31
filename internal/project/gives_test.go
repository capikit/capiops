package project

import (
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project/tasktest"
)

// A field that a step does not give is known before anything changes: in the
// editor, in lint and in the first --check.
func TestFieldNotGiven(t *testing.T) {
	dir := write(t, map[string]string{
		HostsFile:               "hosts: {web1: }",
		"modules/m/module.yaml": "module: m\nparts:\n  a: {returns: {id: its id, net.ip: its address}}\n  b: {params: {p: }, returns: {port: a number}}\nrun: prog",
		"modules/m/prog":        "#!/bin/sh\n",
		"files/page":            "${{ if saved.s.nope }}x${{ end }} ${{ saved.s.nope }}",
		"tasks/lib.yaml":        "returns: {v: 1}\nsteps: [{run: id}]\n",
		"tasks/echo.yaml":       "vars: {x: }\nsteps: [{run: 'echo ${{ x.nope }}'}]\n",
	})
	const from = "  - {module.m.a: , save_as: s}\n"
	for steps, want := range map[string]string{
		from + "  - run: echo ${{ saved.s.id }} ${{ saved.s.net.ip }} ${{ saved.s.id.deep }} ${{ saved.s }}\n": "",
		from + "  - run: echo ${{ saved.s.nope }}\n":                                                           `${{ saved.s.nope }}: there is no "nope": it has id, net.ip`,
		from + "  - run: echo ${{ saved.s.nope | default('x') }}\n":                                            "",
		from + "  - file: {path: /x, content: '${{ saved.s.nope | default(\"x\") }}', state: present}\n":       "",
		from + "  - file: {path: /x, content: '${{ saved.s.id }} ${{ saved.s.nope }}', state: present}\n":      `there is no "nope"`,
		from + "  - file: {path: '/${{ saved.s.id }}', content: '${{ saved.s.nope }}', state: present}\n":      `there is no "nope"`,
		from + "  - copy: {from: page, to: /x, vars: true}\n":                                                  `there is no "nope"`,
		from + "  - {run: id, if: '[ ${{ saved.s.nope }} = 1 ]'}\n":                                            `there is no "nope"`,
		from + "  - {run: 'echo ${{ x }}', for: x in saved.s.nope}\n":                                          `there is no "nope"`,
		from + "  - module.m.b: {p: '${{ saved.s.nope }}'}\n":                                                  `there is no "nope"`,
		from + "  - task: {name: echo, vars: {x: '${{ saved.s }}'}}\n":                                         `${{ x.nope }}: there is no "nope": it has id, net.ip`,
		"  - {task: lib, save_as: s}\n  - run: echo ${{ saved.s.v }}\n":                                        "",
		"  - {task: lib, save_as: s}\n  - run: echo ${{ saved.s.nope }}\n":                                     `there is no "nope": it has v`,
		"  - {run: id, save_as: s}\n  - run: echo ${{ saved.s.any }}\n":                                        "",
		from + "  - {module.m.b: , save_as: s}\n  - run: echo ${{ saved.s.id }} ${{ saved.s.port }}\n":         "",
		from + "  - {module.m.b: , save_as: s}\n  - run: echo ${{ saved.s.nope }}\n":                           `it has id, net.ip, port`,
		from + "  - {run: id, save_as: s}\n  - run: echo ${{ saved.s.any }}\n":                                 "",
		"  - {run: id, save_as: s}\n" + from + "  - run: echo ${{ saved.s.any }}\n":                            "",
	} {
		for _, top := range []string{"hosts: web1\n", ""} { // also one that only others call
			text := top + "steps:\n" + steps
			got := Problems(dir, "tasks/t.yaml", tasktest.List("tasks/t.yaml", text), nil)
			if want == "" && len(got) != 0 || want != "" && (len(got) != 1 || !strings.Contains(got[0].Message, want)) {
				t.Errorf("%s: %+v", text, got)
			}
		}
	}
}
