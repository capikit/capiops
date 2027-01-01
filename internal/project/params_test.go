package project

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

const libYAML = `module: lib
description: Looks after two things
params:
  at: { default: here }
parts:
  disk:
    description: A disk
    params:
      size: { type: size, required: true, description: How big }
      state: { values: [present, absent], default: present }
    returns: { path: Where it is }
  net: { description: A network }
run: go
`

func TestParts(t *testing.T) {
	files := map[string]string{HostsFile: "hosts: {a: }", "modules/lib/module.yaml": libYAML, "modules/lib/go": "#!/bin/sh\n",
		// A directory that already had a dot goes on being only a directory.
		"modules/old.one/module.yaml": "module: old.one\nrun: go\n", "modules/old.one/go": "#!/bin/sh\n"}
	b, err := build(t, "steps:\n  - module.lib.disk: {size: 4GB, at: there}\n  - module.lib.net:\n  - module.old.one:\n", files)
	if err != nil {
		t.Fatal(err)
	}
	disk, net, old := b.Plan.Steps[0].Exec, b.Plan.Steps[1].Exec, b.Plan.Steps[2].Exec
	if disk.Part != "disk" || disk.Params["size"] != "4GB" || disk.Params["at"] != "there" || disk.Params["state"] != "present" {
		t.Errorf("%+v", disk)
	}
	if _, has := net.Params["size"]; has || net.Part != "net" || net.Params["at"] != "here" || old.Part != "" {
		t.Errorf("%+v %+v", net, old)
	}
	for step, want := range map[string]string{
		"module.lib:":                               "module.lib has parts: write module.lib.disk or module.lib.net",
		"module.lib.x:":                             `module.lib has no part "x" (known: module.lib.disk, module.lib.net)`,
		"module.lib.disk.x:":                        `unknown module "module.lib.disk.x": there is no modules/lib.disk.x/module.yaml`,
		"module.old.one.x:":                         "module.old.one has no parts",
		"module.lib.disk:":                          `missing option "size"`,
		"module.lib.net: {size: 4GB}":               `the module has no option "size"`,
		"module.lib.disk: {size: big}":              `size has to be a size with its unit, like 512MB or 4GB, and not "big"`,
		"module.lib.disk: {size: 1GB, state: gone}": `state has to be one of these: present, absent, and not "gone"`,
	} {
		if _, err := build(t, "steps:\n  - "+step+"\n", files); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", step, err)
		}
	}
	files["tasks/t.yaml"] = "hosts: a\nsteps:\n  - module.lib.disk: {size: 1GB}\n"
	p, err := Load(write(t, files))
	if err != nil {
		t.Fatal(err)
	}
	if used := p.UsedBy(); !slices.Equal(used["lib"], []string{"t"}) || len(used["old.one"]) != 0 {
		t.Error(used)
	}
	var names []string
	for _, f := range p.ModuleFields() {
		if f.Dir != "" {
			names = append(names, f.Name)
		}
	}
	if !slices.Equal(names, []string{"module.lib.disk", "module.lib.net", "module.old.one"}) {
		t.Error(names)
	}
}

func TestOfficialParts(t *testing.T) {
	KnowOfficial(func(name string) bool { return name == "wall" })
	defer official.Store(nil)
	if err := UnknownModule("module.wall.gate", nil); err == nil || !strings.HasSuffix(err.Error(), "To install it: cops module install wall") {
		t.Error(err)
	}
}

func TestModuleFileIsChecked(t *testing.T) {
	for text, want := range map[string]string{
		"parts: {a.b: }":                                      "the part \"a.b\"",
		"returns: {x: y}\nparts: {a: }":                       "goes in each one of the parts",
		"params: {x: }\nparts: {a: {params: {x: }}}":          "in only one place",
		"params: {x: {type: colour}}":                         `the type of x is "colour"`,
		"params: {x: {type: number, default: a}}":             "the default is wrong",
		"parts: {a: {params: {x: {type: bool, default: 1}}}}": "true or false",
		"params: {x: {type: size, default: 4GB}}":             "",
	} {
		_, err := ReadModule([]byte("module: m\nrun: go\n" + text + "\n"))
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v", text, err)
		}
	}
}

// What the error asks for is what is taken, as docs/en/tasks/module-spec.md says.
func TestNameOfModuleFile(t *testing.T) {
	read := func(name string) error { _, err := ReadModule([]byte("module: " + name + "\nrun: go\n")); return err }
	for _, name := range []string{"m", "My-Module", "7zip", "a_b.c", strings.Repeat("a", 64)} {
		if err := read(name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, name := range []string{"_a", "a/b", ".a", "\"a b\"", "caf\u00e9", strings.Repeat("a", 65)} {
		if err := read(name); err == nil || !strings.Contains(err.Error(), "use letters, numbers, -, _ and ., with a letter or a number first, and up to 64") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestParamTypes(t *testing.T) {
	for _, x := range []struct {
		param Param
		good  []string
		bad   []string
	}{
		{Param{}, []string{"", "x", "[1]"}, nil},
		{Param{Type: "number"}, []string{"", "4", "-1.5"}, []string{"a", "4GB"}},
		{Param{Type: "bool"}, []string{"true", "false"}, []string{"yes", "True"}},
		{Param{Type: "list"}, []string{"80", "a, b", "[80,443]"}, []string{`{"a":1}`}},
		{Param{Type: "list", Values: []string{"a", "1"}}, []string{`["a",1]`, "a"}, []string{`["a","c"]`}},
		{Param{Type: "map"}, []string{`{"a":1}`}, []string{"a", "[1]", `{"a":1} x`, `{"a":1`}},
	} {
		for _, v := range x.good {
			if err := x.param.fits("x", v, false); err != nil {
				t.Error(x.param.Type, err)
			}
		}
		for _, v := range x.bad {
			if x.param.fits("x", v, false) == nil {
				t.Error(x.param.Type, v)
			}
			if err := x.param.fits("x", v, true); err == nil || strings.Contains(err.Error(), "not "+v) {
				t.Error(err)
			}
		}
	}
	// The same sizes as pkg/sdk.
	text, err := os.ReadFile("../../pkg/sdk/testdata/sizes.json")
	var sizes struct {
		Good map[string]int64
		Bad  []string
	}
	if err != nil || json.Unmarshal(text, &sizes) != nil {
		t.Fatal(err)
	}
	size := Param{Type: "size"}
	for v := range sizes.Good {
		if err := size.fits("x", v, false); err != nil {
			t.Error(err)
		}
	}
	for _, v := range sizes.Bad {
		if size.fits("x", v, false) == nil {
			t.Error(v)
		}
	}
}
