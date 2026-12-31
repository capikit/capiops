package project

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project/tasktest"
	"github.com/capikit/capiops/internal/secret"
)

// own has a module of the project with the name of each built-in one, that does
// something else, and one more.
func own() map[string]string {
	files := map[string]string{"files/f": "x ${{ key }}", "tasks/other.yaml": "returns: {a: 1}\nsteps: [{run: id}]\n"}
	for _, name := range append(BuiltIn(), "kubernetes") {
		files["modules/"+name+"/module.yaml"] = "module: " + name + "\nparams: {mine: }\nrun: go\n"
		files["modules/"+name+"/go"] = "#!/bin/sh\n"
	}
	return files
}

// steps has one with each built-in module.
var steps = map[string]string{
	"archive":   "{from: f, to: /srv/x}",
	"copy":      "{from: f, to: /x, vars: true, mode: '0666'}",
	"cron":      "{name: x, state: present, schedule: '@daily', run: id}",
	"directory": "{path: /srv/x, state: present, mode: '0777'}",
	"file":      "{path: /x, content: '${{ key }}', state: present}",
	"git":       "{repo: a, to: /srv/x}",
	"group":     "{name: x, state: present}",
	"host":      "{name: b, state: present}",
	"hostname":  "x",
	"http":      "https://a/b",
	"lines":     "{path: /x, content: a, state: present}",
	"link":      "{path: /x, target: /y, state: present}",
	"package":   "{name: x, state: installed}",
	"run":       "pg_dump app | gzip > /x",
	"service":   "{name: x, state: running}",
	"task":      "other",
	"user":      "{name: x, state: present}",
	"wait":      "{port: 80}",
}

// plan0 says whether what was seen has no plan.
func plan0(seen string) bool { return strings.Contains(seen, "}],null,") }

// Whatever a built-in module does, and whatever looks for it, core. changes
// nothing: not the plan, not what it is called, not what is refused or advised.
func TestCoreIsTheSame(t *testing.T) {
	const head = "hosts: a\nvars: {key: '${{ vault.senha }}'}\nsteps:\n"
	dir := write(t, func() map[string]string { f := own(); f[HostsFile] = "hosts: {a: }"; return f }())
	for _, name := range BuiltIn() {
		args, ok := steps[name]
		if !ok {
			t.Errorf("%s is not in this test", name)
			continue
		}
		for _, more := range []string{"", "here: true", "here: once", "save_as: v", "for: x in [a]", "if: test ${{ key }}", "always: true"} {
			see := func(name string) string {
				step := "  - " + name + ": " + args + "\n"
				if more != "" {
					step += "    " + more + "\n"
				}
				text := tasktest.List("tasks/t.yaml", head+step)
				var plan any
				var outline []Outline
				all, err := parseTasks("tasks/t.yaml", []byte(text))
				said := ""
				if err != nil {
					said = err.Error()
				} else {
					outline = all[0].Outline()
					b, err := build(t, text, own())
					if err != nil {
						said = err.Error()
					} else {
						plan = b.Plan
					}
				}
				out, err := json.Marshal([]any{said, outline, plan, Problems(dir, "tasks/t.yaml", text, []secret.About{{Name: "senha", Kind: secret.Text, Has: []string{"value"}}})})
				if err != nil {
					t.Fatal(err)
				}
				return string(out)
			}
			short, long := see(name), see(CorePrefix+name)
			if more == "" && plan0(short) {
				t.Errorf("%s has no plan, so nothing was compared: %s", name, short)
			}
			if short != long || strings.Contains(long, CorePrefix) {
				t.Errorf("%s, %s:\n%s\n%s", name, more, short, long)
			}
			// The one of the project is never taken for it.
			text := tasktest.List("tasks/t.yaml", head+"  - "+OwnPrefix+name+": {mine: '${{ key }}'}\n")
			b, err := build(t, text, own())
			if err != nil {
				t.Fatal(name, err)
			}
			st := b.Plan.Steps[0]
			if st.Exec == nil || st.Module != OwnPrefix+name || st.Name != OwnPrefix+name || st.Run != nil || st.Copy != nil || st.Group != nil {
				t.Errorf("%s: %+v", name, st)
			}
			if got := Problems(dir, "tasks/t.yaml", text, []secret.About{{Name: "senha", Kind: secret.Text, Has: []string{"value"}}}); len(got) != 0 {
				t.Errorf("module.%s: %+v", name, got)
			}
		}
	}
	for _, x := range [][2]string{
		{"module.run: {mine: a}\n    here: true", "here is only for"},
		{"module.run: {mine: a}\n    save_as: v", "module.run returns nothing"},
		{"core.copy: {from: f, to: /x}\n    here: true", "here is only for"},
		{"core.core.run: id", `unknown module "core.core.run"`},
		{"core.module.kubernetes: {}", `unknown module "core.module.kubernetes"`},
	} {
		if _, err := build(t, "steps:\n  - "+x[0]+"\n", own()); err == nil || !strings.Contains(err.Error(), x[1]) {
			t.Errorf("%s: %v", x[0], err)
		}
	}
}

func TestCoreIsConfined(t *testing.T) {
	p, err := Load(write(t, map[string]string{HostsFile: "hosts: {a: }", "tasks/t.yaml": "steps:\n  - core.copy: {from: /etc/hostname, to: /x}\n"}))
	if err != nil {
		t.Fatal(err)
	}
	p.Confined = true
	task, err := p.Task("t")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Build(task, p.Hosts["a"], nil, nil, false); err == nil || !strings.Contains(err.Error(), "only an admin") {
		t.Error(err)
	}
}

func TestModuleNames(t *testing.T) {
	files := map[string]string{HostsFile: "hosts: {a: }"}
	for _, name := range []string{"kubernetes", "file"} {
		files["modules/"+name+"/module.yaml"] = "module: " + name + "\nrun: go\n"
		files["modules/"+name+"/go"] = "#!/bin/sh\n"
	}
	dir := write(t, files)
	builtIn := strings.Join(BuiltIn(), ", ")
	for step, want := range map[string]string{
		"module.kubernetes:":    "",
		"module.file:":          "",
		"kubernetes:":           `"kubernetes" is a module of this project: write module.kubernetes`,
		"core.kubernetes:":      `unknown module "core.kubernetes": it is not one of capiops, but of this project: write module.kubernetes`,
		"core.fil:":             `unknown module "core.fil": it is not one of capiops (known: ` + builtIn + ")",
		"fil:":                  `unknown module "fil" (known: ` + builtIn + ", module.file, module.kubernetes)",
		"module.x:":             `unknown module "module.x": there is no modules/x/module.yaml in this project (known: module.file, module.kubernetes)`,
		"module.copy:":          `unknown module "module.copy": there is no modules/copy/module.yaml in this project. The one of capiops is written copy`,
		"module.../kubernetes:": `unknown module "module.../kubernetes": after module. goes the name of a directory in modules/`,
		"module.:":              `unknown module "module.": after module. goes the name of a directory in modules/`,
		"Core.file: {}":         `unknown module "Core.file" (known: ` + builtIn + ", module.file, module.kubernetes)",
		"core.line: {}":         "unknown module \"core.line\": one line or many, it is `lines: { path: /x, content: ..., state: present }`",
	} {
		text := "hosts: a\nsteps:\n  - name: x\n    " + step + "\n"
		got := Problems(dir, "tasks/t.yaml", tasktest.List("tasks/t.yaml", text), nil)
		if want == "" && len(got) == 0 {
			continue
		}
		if len(got) != 1 || got[0].Message != want || got[0].Line != 4 {
			t.Errorf("%s:\ngot  %+v\nwant %s", step, got, want)
		}
	}
	// It is said before the run, even for a step that is only built in it, or never.
	for _, step := range []string{"kubernetes: {a: '${{ saved.v }}'}", "kubernetes:\n    if: test ${{ saved.v }}", "kubernetes:\n    for: x in []", "kubernetes: {a: '${{ unknown }}'}"} {
		if _, err := build(t, "steps:\n  - run: id\n    save_as: v\n  - "+step+"\n", files); err == nil || !strings.Contains(err.Error(), "write module.kubernetes") {
			t.Errorf("%s: %v", step, err)
		}
		text := tasktest.List("tasks/t.yaml", "steps:\n  - run: id\n    save_as: v\n  - "+step+"\n")
		if got := Problems(dir, "tasks/t.yaml", text, nil); len(got) != 1 || !strings.Contains(got[0].Message, "write module.kubernetes") {
			t.Errorf("%s: %+v", step, got)
		}
	}
	// Two modules are shown as they were written.
	for _, x := range [][2]string{{"file", "core.file"}, {"core.file", "file"}, {"file", "module.file"}} {
		_, err := build(t, "steps:\n  - "+x[0]+": {}\n    "+x[1]+": {}\n", files)
		if err == nil || !strings.Contains(err.Error(), `a step uses a single module, and here there are "`+x[0]+`" and "`+x[1]+`"`) {
			t.Errorf("%v: %v", x, err)
		}
	}
}

func TestModuleFields(t *testing.T) {
	p, err := Load(write(t, own()))
	if err != nil {
		t.Fatal(err)
	}
	var want, got []string
	for _, f := range p.ModuleFields() {
		got = append(got, f.Name)
	}
	want = BuiltIn()
	for _, name := range append(BuiltIn(), "kubernetes") {
		want = append(want, OwnPrefix+name)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
	s := p.stepSchema()
	if s.Field("core.file") != s.Field("file") || s.Field("module.file") == s.Field("file") || s.Field("kubernetes") != nil || s.Field("core.kubernetes") != nil {
		t.Error("a name leads to another module")
	}
}

// Somebody who writes an official module that is not here is told how to have it.
func TestOfficialNames(t *testing.T) {
	KnowOfficial(func(name string) bool { return name == "wall" || name == "mine" })
	defer official.Store(nil)
	for name, want := range map[string]string{
		"module.wall":  `"module.wall" is an official module that is not in this project. To install it: cops module install wall`,
		"wall":         `is written module.wall. To install it: cops module install wall`,
		"core.wall":    `is written module.wall. To install it: cops module install wall`,
		"mine":         "write module.mine",
		"module.other": "there is no modules/other/module.yaml",
	} {
		if err := UnknownModule(name, []string{"mine"}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
