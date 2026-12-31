package core

import (
	"runtime"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
)

func TestFacts(t *testing.T) {
	d := t.TempDir()
	read := map[string]map[string]string{}
	files := map[string]string{"tasks/t.yaml": `
hosts: a
steps:
  - {name: arch, if: 'test ${{ host.arch }} = ` + runtime.GOARCH + `', run: 'echo "${{ host.name }} ${{ host.address }} ${{ host.groups }} $((${{ host.cpus }} + 0))"'}
  - {name: file, file: {path: ` + d + `/f, content: "${{ host.cpus }} ${{ host.os }}", state: present}}
  - {name: inner, task: in}
  - {name: mine, module.m: {host: "${{ host.name }}!"}}
---
name: in
steps: [{name: i, run: 'test -n "${{ host.kernel }}"'}]
`, project.HostsFile: "hosts: {a: {groups: [web]}}",
		"modules/m/module.yaml": "module: m\nparams: {host: }\nrun: m\n",
		"modules/m/m":           "#!/bin/sh\necho \"$host $host_name $host_arch\"; " + answerOK}
	_, got := runWith(t, t.Context(), Request{OnFacts: func(h string, f map[string]string) { read[h] = f }}, files)
	same(t, got, "ran arch", "changed file", "ran inner › i", "changed mine")
	if got[0].Output == "" || !strings.HasPrefix(got[0].Output, `a a ["web"] `) || got[3].Output != "a! a "+runtime.GOARCH {
		t.Errorf("%+v", got)
	}
	// Everything that is written as a value of the host is read, and only that.
	for _, v := range project.HostValues {
		if x, ok := read["a"][v.Name]; ok != v.Read || v.Read && x == "" {
			t.Errorf("%s: %q", v.Name, x)
		}
	}
	is(t, d+"/f", read["a"]["cpus"]+" "+read["a"]["os"])
	_, got = runWith(t, t.Context(), Request{Check: true}, files) // it is known in --check
	same(t, got, "unknown arch", "ok file", "unknown inner › i", "unknown mine")
}
