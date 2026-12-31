package project

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/proto"

	"github.com/capikit/capiops/internal/project/tasktest"
)

func write(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(tasktest.List(name, text)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func fakeVault(name string) (string, error) {
	if name != "senha" {
		return "", errors.New("não está no cofre")
	}
	return "s3nh4 ${{ cor }}", nil
}

func TestSecrets(t *testing.T) {
	b, err := build(t, `
vars: {pass: "${{ vault.senha }}"}
steps:
  - run: echo "${{ pass }}"
  - file: {content: "p=${{ vault.senha }} ${{ pass }}", path: /x, state: present}
  - run: echo passou
`, nil)
	if err != nil {
		t.Fatal(err)
	}
	// A secret is a value, not a template: what it holds is not replaced.
	if b.Plan.Steps[0].Env["_capiops_1"] != "s3nh4 ${{ cor }}" || string(b.Files[b.Plan.Steps[1].Copy.SHA256].content) != "p=s3nh4 ${{ cor }} s3nh4 ${{ cor }}" {
		t.Errorf("%v %q", b.Plan.Steps[0].Env, b.Files[b.Plan.Steps[1].Copy.SHA256].content)
	}
	if len(b.Plan.Steps[2].Env) != 0 {
		t.Error("a script that does not use the secret received it")
	}
	b, err = build(t, "vars: {pass: '${{ vault.senha }}'}\nsteps: [{task: {name: m, vars: {com: '${{ pass }}'}}}]", map[string]string{
		"tasks/m.yaml": "vars: {com: }\nsteps: [{run: 'echo \"${{ com }}\"'}]\n",
	})
	if err != nil || b.Plan.Steps[0].Group[0].Env["_capiops_1"] != "s3nh4 ${{ cor }}" {
		t.Errorf("%+v, %v", b, err)
	}
	for _, task := range []string{"steps: [{run: 'echo ${vault.senha}'}]", "steps: [{file: {content: '${{ vault.outra }}', path: /x, state: present}}]"} {
		if _, err := build(t, task, nil); err == nil {
			t.Errorf("%s: should be refused", task)
		}
	}

	p, err := Load(write(t, map[string]string{HostsFile: `
defaults: {user: root, sudo_password: "${{ vault.geral }}"}
groups: {web: {port: 2222, user: web}}
hosts:
  a: {groups: [web], sudo_password: "${{ vault.do_a }}"}
  b:
`}))
	if err != nil {
		t.Fatal(err)
	}
	if a := p.Hosts["a"]; a.User != "web" || a.Port != 2222 || a.SudoPassword != "do_a" {
		t.Errorf("a: %+v", a.Access)
	}
	if b := p.Hosts["b"]; b.User != "root" || b.SudoPassword != "geral" {
		t.Errorf("b: %+v", b.Access)
	}
}

const inventory = `
vars: {porta: 80, cor: azul}
groups:
  web: {vars: {porta: 8080}}
hosts:
  vps:
  a: {address: 10.0.0.1, groups: [web], vars: {cor: verde}}
  b: {address: 10.0.0.2, groups: [web, db]}
`

func build(t *testing.T, task string, extra map[string]string) (*Built, error) {
	t.Helper()
	files := map[string]string{HostsFile: inventory, "tasks/t.yaml": task}
	for k, v := range extra {
		files[k] = v
	}
	p, err := Load(write(t, files))
	if err != nil {
		t.Fatal(err)
	}
	tk, err := p.Task("t")
	if err != nil {
		return nil, err
	}
	return p.Build(tk, p.Hosts["a"], nil, fakeVault, false)
}

func TestInventory(t *testing.T) {
	p, err := Load(write(t, map[string]string{HostsFile: inventory}))
	if err != nil {
		t.Fatal(err)
	}
	if p.Hosts["vps"].Address != "vps" {
		t.Error("a name alone should be its own address")
	}
	v := p.VarsFor(p.Hosts["a"], Vars{"porta": "9"})
	if v["porta"] != "9" || v["cor"] != "verde" || v["host.name"] != "a" {
		t.Errorf("wrong variables: %v", v)
	}
	if v := p.VarsFor(p.Hosts["b"]); v["porta"] != "8080" || v["cor"] != "azul" {
		t.Errorf("wrong variables: %v", v)
	}
	for target, want := range map[string]int{"all": 3, "web": 2, "db": 1, "vps": 1} {
		if got, err := p.Select([]string{target}); err != nil || len(got) != want {
			t.Errorf("%s: %d servers, %v", target, len(got), err)
		}
	}
	if _, err := p.Select([]string{"nada"}); err == nil {
		t.Error("an unknown target should be refused")
	}
}

func TestSelectBoth(t *testing.T) {
	p, err := Load(write(t, map[string]string{HostsFile: "groups: {a+b: }\nhosts:\n  w1: {groups: [web, production]}\n  w2: {groups: [web, test]}\n  d1: {groups: [db, production]}\n  old: {groups: [a+b]}\n"}))
	if err != nil {
		t.Fatal(err)
	}
	for on, want := range map[string]string{
		"web+production":      "w1",
		"production+web":      "w1",
		"web + production":    "w1",
		"web+test,db":         "w2 d1",
		"production+all":      "d1 w1",
		"web+w2":              "w2",
		"a+b":                 "old", // a group with this name, from before
		"web+production+test": "error: no hosts in web+production+test",
		"web+db":              "error: no hosts in web+db",
		"web+nothing":         `error: unknown host or group "nothing"`,
		"web+":                `error: "web+" needs a name on each side`,
		"+":                   `error: "+" needs a name on each side`,
	} {
		hosts, err := p.Select(strings.Split(on, ","))
		var names []string
		for _, h := range hosts {
			names = append(names, h.Name)
		}
		got := strings.Join(names, " ")
		if err != nil {
			got = "error: " + err.Error()
		}
		if got != want && (err == nil || !strings.HasPrefix(got, want)) {
			t.Errorf("%s: %q, and not %q", on, got, want)
		}
	}
}

func TestBadInventory(t *testing.T) {
	for name, text := range map[string]string{
		"typo":             "hosts: {a: {adress: x}}",
		"upper case":       "vars: {PATH: /tmp}\nhosts: {a: }",
		"option as host":   "hosts: {a: {address: -oProxyCommand=x}}",
		"plain password":   "hosts: {a: {password: 123456}}",
		"group and server": "hosts: {a: {groups: [b]}, b: }",
	} {
		if _, err := Load(write(t, map[string]string{HostsFile: text})); err == nil {
			t.Errorf("%s: should be refused", name)
		}
	}
}

func TestExpand(t *testing.T) {
	got, err := scope{vars: Vars{"a": "x"}}.expand("${{ a }}${{a}} $b ${a} ${A:-x} $${{ a }} $1")
	if err != nil || got != "xx $b ${a} ${A:-x} ${{ a }} $1" {
		t.Errorf("%q, %v", got, err)
	}
	for _, wrong := range []string{"${{ nada }}", "${{ a || b }}", "${{ a }", "${{ }}", "${vault.a}"} {
		if _, err := (scope{vars: Vars{"a": "x"}}).expand(wrong); err == nil {
			t.Errorf("%s should be an error", wrong)
		}
	}
}

func TestSteps(t *testing.T) {
	b, err := build(t, `
steps:
  - run: echo ${qualquer:-coisa}
  - file: {content: "${{ cor }}", path: "/x/${{ porta }}", mode: 0640, state: present}
  - package: {name: [a, b], state: installed}
  - service: {name: nginx, state: running, at_boot: true}
  - service: {name: x, state: stopped, at_boot: false}
`, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := b.Plan.Steps
	if s[0].Run.Script != "echo ${qualquer:-coisa}" {
		t.Error("a script must reach the shell as written")
	}
	if s[1].Copy.To != "/x/8080" || s[1].Copy.Mode != 0o640 || string(b.Files[s[1].Copy.SHA256].content) != "verde" {
		t.Errorf("copy: %+v", s[1].Copy)
	}
	if len(s[2].Package.Names) != 2 {
		t.Errorf("package: %+v", s[2].Package)
	}
	if *s[3].Service != (proto.Service{Name: "nginx", State: "running", Boot: "enable"}) {
		t.Errorf("service: %+v", s[3].Service)
	}
	if *s[4].Service != (proto.Service{Name: "x", State: "stopped", Boot: "disable"}) {
		t.Errorf("service: %+v", s[4].Service)
	}
}

func TestModule(t *testing.T) {
	mod := map[string]string{
		"modules/site/module.yaml":   "module: site\nparams: {titulo: {required: true}, pasta: {default: /srv}}\nrun: go\n",
		"modules/site/go":            "#!/bin/sh\n",
		"tasks/volta.yaml":           "steps: [{task: ida}]\n",
		"tasks/ida.yaml":             "steps: [{task: volta}]\n",
		"modules/errado/module.yaml": "module: outro\nrun: go\n",
	}
	b, err := build(t, "steps: [{module.site: {titulo: 'oi ${{ host.name }}'}}]", mod)
	if err != nil {
		t.Fatal(err)
	}
	if in := b.Plan.Steps[0].Exec; in.Params["titulo"] != "oi a" || in.Params["pasta"] != "/srv" {
		t.Errorf("%+v", in)
	}
	for task, want := range map[string]string{
		"steps: [{module.site: }]":                               "missing option",
		"steps: [{module.site: {titulo: a, x: b}}]":              "has no option",
		"steps: [{task: volta}]":                                 "calls itself",
		"steps: [{module.errado: }]":                             "must be the same",
		"steps: [{nginx: }]":                                     "unknown module",
		"steps: [{'../x': }]":                                    "unknown module",
		"steps: [{run: ls, copy: {}}]":                           "a single module",
		"steps: [{file: {path: x, content: a, state: present}}]": "full path",
		"steps: [{copy: {to: /x, frm: a}}]":                      "frm",
		"steps: [{package: {name: --oi, state: installed}}]":     "invalid",
		"steps: []": "no steps",
	} {
		if _, err := build(t, task, mod); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", task, err, want)
		}
	}
}

func TestFind(t *testing.T) {
	root := t.TempDir()
	if _, err := Find(root); !errors.Is(err, ErrNoProject) {
		t.Errorf("%v", err)
	}
	inside := filepath.Join(root, "a", "b")
	for _, d := range []string{inside, filepath.Join(root, ".capiops")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// The folder alone is of the home, with all projects.
	if _, err := Find(inside); !errors.Is(err, ErrNoProject) {
		t.Errorf("%v", err)
	}
	if err := os.WriteFile(filepath.Join(root, ".capiops", "project.db"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := Find(inside); err != nil || got != root {
		t.Errorf("%s %v", got, err)
	}
	if p, err := Load(root); err != nil || len(p.Hosts) != 0 {
		t.Errorf("a project without servers yet: %+v %v", p, err)
	}
}
