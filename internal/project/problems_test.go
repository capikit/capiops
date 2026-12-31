package project

import (
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project/tasktest"
	"github.com/capikit/capiops/internal/secret"
)

func TestProblems(t *testing.T) {
	dir := write(t, map[string]string{
		HostsFile:               "hosts: {web1: {groups: [web], vars: {porta: 80}}, web2: {groups: [web]}}",
		"files/a":               "x",
		"modules/m/files/b":     "x",
		"modules/m/module.yaml": "module: m\nparams: {p: {required: true}}\nrun: prog",
		"modules/m/prog":        "#!/bin/sh\n",
		"tasks/lib.yaml":        "vars: {where: }\nsteps:\n  - file: {path: '/${{ where }}', content: x, state: present}\n",
		"tasks/bad.yaml":        "steps:\n  - copy: {de: a}\n",
	})
	for _, x := range []struct {
		name, text string
		line       int
		want       string // empty: no problem
	}{
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - copy: {from: a, to: /x}\n  - module.m: {p: 1}\n", 0, ""},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - run: id\n  - copy: {de: a, to: /x}\n", 4, `unknown option "de"`},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - run: id\n  - copy: {from: z, to: /x}\n", 4, "file z not found"},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - copy: {from: a, to: \"/${{ porta }}\"}\n", 3, "unknown variable ${{ porta }}"},
		{"tasks/t.yaml", "sudo: true\nhosts: wbe\nsteps:\n  - run: id\n", 2, `"wbe"`},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - nada: 1\n", 3, "unknown module"},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - module.m:\n", 3, `missing option "p"`},
		{"tasks/t.yaml", "hots: web\n", 1, `"hots"`},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - file: {content: \"${{ vault.s }}\", path: /x, state: present, mode: \"0600\"}\n", 0, ""},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - file: {content: \"${{ vault.z }}\", path: /x, state: present, mode: \"0600\"}\n", 3, "is not in the vault"},
		{"tasks/t.yaml", "steps:\n  - copy: {from: a, to: \"/${{ onde }}\"}\n", 2, "unknown variable ${{ onde }}"},
		{"tasks/t.yaml", "vars: {onde: }\nsteps:\n  - copy: {from: a, to: \"/${{ onde }}\"}\n", 0, ""},
		{"tasks/t.yaml", "hosts: web1\nsteps:\n  - copy: {from: a, to: \"/${porta}\"}\n", 3, "write ${{ porta }}, with two braces"},
		{"tasks/t.yaml", "hosts: web1\nsteps:\n  - file: {content: \"${porta} ${HOME:-x}\", path: /x, state: present}\n", 0, ""},
		{"tasks/t.yaml", "hosts: web1\nsteps:\n  - run: echo $porta\n", 3, "$porta is of the shell"},
		{"tasks/t.yaml", "hosts: web1\nvars: {s: \"${vault.s}\"}\nsteps:\n  - run: echo ${{ s }}\n", 4, "write ${{ vault.s }}, with two braces"},
		{HostsFile, "hosts:\n  a:\n    password: ${{ vault.z }}\n", 3, "is not in the vault"},
		{HostsFile, "hosts:\n  a:\n    password: abc\n", 3, "do not write the password here"},
		{HostsFile, "hosts:\n  b: {groups: [a]}\n  a:\n", 3, "both a group and a host"},
		{"config.yaml", "\nforks: x\n", 2, "greater than zero"},
		{"modules/m/module.yaml", "module: m\nparams: {p: {required: true}}\nrun: prog\n", 0, ""},
		{"modules/m/module.yaml", "module: m\nsteps:\n  - run: id\n", 2, `"steps"`},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - task: lib\n", 3, "missing variable where: the task lib needs it"},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - task: {name: lib, vars: {where: a}}\n", 0, ""},
		{"tasks/t.yaml", "steps:\n  - task: lib\n", 2, "missing variable where"},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - task: {name: lib, vars: {where: a, wher: b}}\n", 3, `unknown variable "wher": the task lib takes where`},
		{"tasks/t.yaml", "hosts: web\nvars: {p: , q: 1}\nsteps:\n  - file: {path: \"/${{ p }}\", content: \"${{ q }}\", state: present}\n", 0, ""},
		{"tasks/t.yaml", "hosts: web\nvars: {p: }\nsteps:\n  - file: {path: \"/${{ nope }}\", content: \"${{ p }}\", state: present}\n", 4, "unknown variable ${{ nope }}"},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - task: {name: in, vars: {p: 1}}\n    save_as: g\n---\nname: in\nvars: {p: }\nreturns:\n  a: 1\n  b: ${{ q }}\nsteps:\n  - run: echo ${{ p }}\n", 10, "returns: unknown variable ${{ q }}"},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - run: id\n---\nname: alone\nvars: {p: }\nsteps:\n  - run: echo ${{ p }} ${{ z }}\n", 8, "unknown variable ${{ z }}"},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - task: bad\n", 3, `unknown option "de"`},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - task: lbi\n", 3, `unknown task "lbi" (known: bad, lib, t)`},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - task: go in\n---\nname: go in\nsteps:\n  - run: id\n  - copy: {de: a}\n", 8, `unknown option "de"`},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - run: id\n---\nname: alone\nsteps:\n  - copy: {to: \"/${{ x }}\", contnt: a}\n", 7, `"contnt"`},
		{"tasks/t.yaml", "hosts: web\nsteps:\n  - run: id\n---\nsteps: [{run: id}]\n", 5, "needs a name"},
		{"tasks/t.yaml", "- name: lib\n  steps: [{run: id}]\n", 1, "more than one task with the name"},
		{"tasks/t.yaml", "- name: a\n  steps: [{run: id}]\n---\nname: x\n", 3, "take out the `---`"},
		{"config.yaml", "forks: 1\ntask_dirs: [tasks, nope]\n", 2, "there is no directory nope"},
		{"tasks/t.yaml", "steps: [{run: id}]\n---\nname: a\nsteps: [{run: id}]\n---\nname: a\nsteps: [{run: id}]\n", 6, "two tasks with the name"},
		{"modules/m/module.yaml", "module: outro\nrun: prog\n", 1, "must be the same"},
	} {
		got := Problems(dir, x.name, tasktest.List(x.name, x.text), []secret.About{{Name: "s", Kind: secret.Text, Has: []string{"value"}}})
		switch {
		case x.want == "" && len(got) == 0:
		case x.want != "" && len(got) == 1 && got[0].Line == x.line && strings.Contains(got[0].Message, x.want) &&
			!strings.HasPrefix(got[0].Message, "line") && got[0].Warning == strings.Contains(x.want, "not in the vault"):
		default:
			t.Errorf("%s %q: %+v", x.name, x.text, got)
		}
	}
	two := Problems(dir, "tasks/t.yaml", tasktest.List("tasks/t.yaml", "hosts: web\nsteps:\n  - nada: 1\n  - run: id\n  - outro: 1\n"), nil)
	if len(two) != 2 || two[1].Line != 5 {
		t.Errorf("each step says its own problem: %+v", two)
	}
}

// Every option that the files accept is explained in the editor.
func TestSchemaIsExplained(t *testing.T) {
	var look func(path string, s *Schema)
	look = func(path string, s *Schema) {
		if s == nil {
			return
		}
		for _, f := range s.Fields {
			if f.Help == "" {
				t.Errorf("%s.%s has no help", path, f.Name)
			}
			look(path+"."+f.Name, f.Schema)
		}
		look(path+".*", s.Each)
		look(path+".-", s.Item)
	}
	for _, name := range []string{HostsFile, "tasks/x.yaml", "modules/x/module.yaml"} {
		look(name, SchemaOf(nil, name))
	}
}

func TestFlowProblems(t *testing.T) {
	dir := write(t, map[string]string{
		HostsFile:      "hosts: {a: {vars: {port: 80}}}",
		"tasks/m.yaml": "vars: {p: }\nsteps: [{run: id, save_as: port}, {file: {path: '/${{ saved.port }}', content: x, state: present}}]",
	})
	for steps, want := range map[string]string{
		"{name: c, run: id}, {if_changed: c, run: id}":                                                   "",
		"{if_changed: c, run: id}, {name: c, run: id}":                                                   "no step before this one with `name: c`",
		"{name: c, run: id}, {if_changed: true, run: id}":                                                "say which step",
		"{name: c, run: {script: id, read_only: true}}, {if_changed: c, run: id}":                        "never changes anything",
		"{run: id, save_as: v}, {file: {path: '/${{ saved.v }}', content: x, state: present}}":           "",
		"{file: {path: '/${{ saved.v }}', content: x, state: present}}, {run: id, save_as: v}":           "unknown variable ${{ saved.v }}",
		"{run: id, for: 'host in [1]'}":                                                                  "a variable cannot have the name \"host\"",
		"{run: id, time_limit: 1h30m}, {run: id, time_limit: 45s}":                                       "",
		"{run: id, time_limit: 600}":                                                                     "write a time with its unit, like 30s",
		"{run: id, time_limit: }":                                                                        "write a time with its unit",
		"{run: id, time_limit: [10m]}":                                                                   "write a time with its unit",
		"{run: id, time_limit: -5m}":                                                                     "write a time with its unit",
		"{run: id, time_limit: 0s}":                                                                      "no time at all",
		"{run: id, time_limit: 99999999999h}":                                                            "is too long",
		"{run: id, time_limit: '${{ port }}m'}":                                                          "cannot come from a variable",
		"{run: 'echo ${{ host }}'}":                                                                      "the name of the host is ${{ host.name }}",
		"{run: 'echo ${{ host.oss }}'}":                                                                  "a host has address, arch, cpus",
		"{run: 'echo ${{ host.os }} ${{ host.name }}'}":                                                  "",
		"{run: 'echo ${{ saved.x }}'}":                                                                   "no step before this one has `save_as: x`",
		"{run: id, save_as: x}, {run: 'echo ${{ x }}'}":                                                  "what a step saved is ${{ saved.x }}",
		"{run: id, save_as: x}, {run: 'echo $x'}":                                                        "write ${{ saved.x }}",
		"{copy: {from: '${{ host.os }}', to: /x}}":                                                       "cannot choose a file",
		"{run: id, save_as: port}":                                                                       "",
		"{run: id, save_as: V}":                                                                          "lowercase",
		"{if: a, run: id, save_as: v}, {if: b, run: id, save_as: v}":                                     "",
		"{wait: {port: 80}, save_as: v}":                                                                 "only for run",
		"{run: id, for: 'a in [1]', save_as: v}":                                                         "cannot be together",
		"{run: {script: id, creates: /x}, save_as: v}":                                                   "cannot be together",
		"{run: id, save_as: v}, {copy: {from: '${{ saved.v }}', to: /x}}":                                "cannot choose a file",
		"{run: id, save_as: v}, {file: {path: '/${{ saved.v }}', content: '${{ no }}', state: present}}": "unknown variable ${{ no }}",
		"{run: id, save_as: v}, {file: {path: '/${{ saved.v }}', content: '${{ vault.z }}', state: present, mode: '0600'}}": "not in the vault",
		"{run: id, save_as: v}, {run: 'echo ${{ saved.v }}'}":                                                               "",
		"{run: id, for: 'port in [1]'}":                                                               "already a variable named port",
		"{run: id, if: 'test \"$prot\" = 1'}":                                                         "$prot is of the shell",
		"{run: id, if: 'x=1; for y in $x; do test \"${{ port }}$y$HOME${z:-}\" ; done'}":              "",
		"{run: id, if: 'test ${{ p.k }}', for: 'p in [{k: 1}]'}":                                      "",
		"{http: https://a/b, save_as: v}, {if: 'test ${{ saved.v }}', run: id}":                       "",
		"{name: g, http: https://a/b}, {if_changed: g, run: id}":                                      "never changes anything",
		"{name: g, http: {url: https://a/b, method: post}}, {if_changed: g, run: id}":                 "",
		"{http: 'https://u:p@a/b'}":                                                                   "do not write the password",
		"{http: {url: https://a, send_json: {a: 1}, send_text: x}}":                                   "only one of",
		"{http: {url: https://a, headers: {'A b': x}}}":                                               "invalid header",
		"{http: {url: https://a, headers: {A: \"x\\r\\ny: z\"}}}":                                     "invalid header",
		"{http: {url: https://a, expect_status: 2xx}}":                                                "not a status code",
		"{http: {url: https://a, mode: '0644'}}":                                                      "use them with `download_to`",
		"{http: {url: https://a, download_to: /x, method: POST}}":                                     "cannot be used",
		"{http: {url: https://a, download_to: /x}, save_as: v}":                                       "cannot be together",
		"{run: make, here: once}, {copy: {from: not/made/yet, to: /x}}":                               "",
		"{copy: {from: not/made/yet, to: /x}}, {run: make, here: once}":                               "not found",
		"{run: id, once: true}":                                                                       "write it as `here: once`",
		"{run: id, here: twice}":                                                                      "for each host, or once",
		"{package: {name: a, state: installed}, here: true}":                                          "here is only for host, run, http, wait",
		"{run: id, save_as: v}, {http: {url: https://a, download_to: '/${{ saved.v }}'}, here: true}": "cannot choose a file",
		"{run: id, for: [1]}":                                                                         "write a name and where its items come from",
		"{run: id, for: {a: [1]}}":                                                                    "write it as `for: a in as`",
		"{run: id, for: people}":                                                                      "write a name and where its items come from",
		"{run: id, for: 'a in ${{ list }}'}":                                                          "`for: a in list`",
		"{run: id, for: a in some words}":                                                             "not the name of a variable",
		"{run: id, for: 'a in [1'}":                                                                   "is not a list",
		"{run: id, for: a in nope}":                                                                   "unknown variable ${{ nope }}",
		"{run: id, for: A in port}":                                                                   "lowercase",
		"{run: id, for: a in saved.x}":                                                                "no step before this one has `save_as: x`",
		"{run: 'echo ${{ a }}', for: a in port}":                                                      "",
		"{run: id, for: 'a in [1, {b: 2}]'}":                                                          "all simple values or all with fields",
		"{run: 'echo ${{ p.k }}', for: 'p in [{k: 1}]'}":                                              "",
		"{file: {path: '/${{ p }}', content: x, state: present}, for: 'p in [{k: 1}]'}":               "p has fields",
		"{file: {path: '/${{ p.k }}', content: x, state: present}, for: 'p in [{k: 1}, {z: 1}]'}":     "unknown variable ${{ p.k }}",
		"{file: {path: '/${{ p.k }}', content: x, state: present}, for: 'p in [{k: 1}]'}, {task: {name: m, vars: {p: 1}}}": "",
	} {
		for _, hosts := range []string{"hosts: a\n", ""} {
			if hosts == "" && strings.Contains(want, "variable") {
				continue // it depends on the host
			}
			got := Problems(dir, "tasks/t.yaml", tasktest.List("tasks/t.yaml", hosts+"steps: ["+steps+"]"), nil)
			if want == "" && len(got) != 0 || want != "" && (len(got) != 1 || !strings.Contains(got[0].Message, want)) {
				t.Errorf("%s%s: %+v", hosts, steps, got)
			}
		}
	}
}

// The rules about a value are the same when it only comes in the middle of the
// run. Nothing runs here.
func TestLateRules(t *testing.T) {
	b, err := build(t, "steps:\n  - {run: id, save_as: v}\n  - directory: {path: '${{ saved.v }}', state: absent}\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	st := b.Plan.Steps[1]
	if !st.Late || st.Path != nil {
		t.Fatalf("%+v", st)
	}
	if got, err := b.Late(st.ID, nil); err != nil || got.Waits != "saved.v" {
		t.Errorf("%+v %v", got, err)
	}
	for _, path := range []string{"/", "/etc", "", "x"} {
		if _, err := b.Late(st.ID, map[string]string{b.Plan.Steps[0].Save: path}); err == nil {
			t.Errorf("%q should be refused", path)
		}
	}
	if got, err := b.Late(st.ID, map[string]string{b.Plan.Steps[0].Save: "/srv/x"}); err != nil || got.Path.Path != "/srv/x" || got.ID != st.ID {
		t.Errorf("%+v %v", got, err)
	}
	if _, err := b.Late(99, nil); err == nil {
		t.Error("a host can only ask for what is waiting")
	}
}
