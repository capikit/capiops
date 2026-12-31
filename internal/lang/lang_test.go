package lang

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/project/tasktest"
	"github.com/capikit/capiops/internal/secret"
)

func folder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"hosts.yaml":               "vars: {dominio: x.com}\nhosts:\n  web1:\n    address: 1.1.1.1\n    groups: [web, so]\n  banco:\ngroups:\n  web:\n    vars: {porta: 80}\n",
		"files/nginx/site.conf":    "x",
		"modules/site/module.yaml": "module: site\ndescription: Publica\nparams:\n  titulo: {required: true, description: O título}\nrun: go\n",
		"tasks/lib.yaml":           "returns: {two: 2}\nsteps: [{run: id}]\n",
	} {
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

// at opens a text whose cursor is the ‸.
func at(dir, name, text string) (f *File, row, col int) {
	before, after, _ := strings.Cut(tasktest.List(name, text), "‸")
	row = strings.Count(before, "\n")
	return Open(dir, name, before+after, []secret.About{
		{Name: "senha", Kind: secret.Text, Has: []string{"value"}},
		{Name: "site", Kind: secret.Login, Public: map[string]string{"user": "robot"}, Has: []string{"password"}},
		{Name: "chave", Kind: secret.SSHKey, Public: map[string]string{"public_key": "ssh-ed25519 AAAA", "fingerprint": "SHA256:x"}, Has: []string{"private_key"}},
	}), row, len(before) - strings.LastIndex(before, "\n") - 1
}

func TestComplete(t *testing.T) {
	dir := folder(t)
	for _, x := range []struct{ name, text, want, not string }{
		{"tasks/t.yaml", "‸", "description hosts returns steps sudo vars", "copy"},
		{"tasks/t.yaml", "hosts: web\n‸", "steps", "hosts"},
		{"tasks/t.yaml", "hosts: ‸", "all here web web1 banco", "steps"},
		{"tasks/t.yaml", "hosts: [web1, b‸", "banco", ""},
		{"tasks/t.yaml", "hosts:\n  - ‸", "all web1", "run"},
		{"tasks/t.yaml", "sudo: ‸", "true false", ""},
		{"tasks/t.yaml", "steps:\n  - run: id\n    here: ‸", "true once", "false"},
		{"tasks/t.yaml", "steps:\n  - run: id\n    ‸", "time_limit", "timeout"},
		{"tasks/t.yaml", "steps:\n  - run: id\n    time_limit: ‸", "30s 10m 2h", "true"},
		{"tasks/t.yaml", "steps:\n  - ‸", "copy run package service module.site name if if_changed", "hosts"},
		{"tasks/t.yaml", "steps:\n  - run: id\n    name: x\n  - ‸", "copy run name", ""},
		{"tasks/t.yaml", "steps:\n  - ‸\n  - run: id\n    name: x", "copy run name", ""},
		{"tasks/t.yaml", "steps:\n- ‸", "copy module.site", "hosts"},
		{"tasks/t.yaml", "steps:\n  - name: oi\n    ‸", "copy module.site if", "name"},
		{"tasks/t.yaml", "steps:\n  - copy:\n      to: /x\n    ‸", "name if", "run copy"},
		{"tasks/t.yaml", "steps:\n  - ‸\n    copy: {}\n  - run: x", "name if", "run copy"},
		{"tasks/t.yaml", "steps:\n  - copy:\n      ‸", "from to mode owner", "run name"},
		{"tasks/t.yaml", "steps:\n  - copy:\n      to: /x\n      ‸\n  - run: id", "from mode", "to run"},
		{"tasks/t.yaml", "steps:\n  - copy: { to: /x, ‸", "from mode", "to run"},
		{"tasks/t.yaml", "steps:\n  - copy: { from: ng‸", "nginx/site.conf", "mode"},
		{"tasks/t.yaml", "steps:\n  - service: { name: \"${{ porta }}\", state: ‸ }", "running reloaded", "name"},
		{"tasks/t.yaml", "steps:\n  - service: { name: a${{ porta }}, ‸ }", "state at_boot", "run"},
		{"tasks/t.yaml", "steps:\n  - module.site:\n      ‸", "titulo", "run"},
		{"tasks/t.yaml", "steps:\n  - core.copy: { to: /x, ‸", "from mode", "to run"},
		{"tasks/t.yaml", "steps:\n  - core.copy: { from: ng‸", "nginx/site.conf", "mode"},
		{"tasks/t.yaml", "vars: { cor: azul }\nsteps:\n  - copy:\n      to: /srv/${‸", "${{porta}} ${{dominio}} ${{host.name}} ${{host.os}} ${{cor}} ${{vault.senha}}", "from"},
		{"tasks/t.yaml", "vars:\n  cor: azul\nsteps:\n  - run: |\n      set -e\n      x: y\n      echo ${{ ‸", "${{porta}} ${{cor}} ${{vault.senha}}", "$porta"},
		{"tasks/t.yaml", "steps:\n  - run: |\n      sudo‸", "", "run copy"},
		{"tasks/t.yaml", "# hos‸", "", "hosts"},
		{"hosts.yaml", "hosts:\n  web1:\n    ‸", "address user port groups vars password", "hosts"},
		{"hosts.yaml", "hosts:\n  web1: { groups: [‸", "web", "web1"},
		{"hosts.yaml", "hosts:\n  web1:\n    password: ‸", "${{vault.senha}}", ""},
		{"hosts.yaml", "defaults:\n  access: ‸\nhosts:\n  web1:", "site chave", "senha"},
		{"hosts.yaml", "hosts:\n  web1:\n    ‸", "access", ""},
		{"hosts.yaml", "hosts:\n  web1:\n    sudo_password: ‸", "${{vault.senha}} ${{vault.site.password}}", "${{vault.site.user}} ${{vault.chave.private_key}}"},
		{"tasks/t.yaml", "steps:\n  - run: echo ${{ ‸", "${{vault.site.user}} ${{vault.site.password}} ${{vault.chave.public_key}}", "${{vault.site}} ${{vault.chave.private_key}} ${{vault.chave}}"},
		{"tasks/t.yaml", "steps:\n  - host:\n      name: a\n      access: ‸", "site chave", "senha"},
		{"config.yaml", "‸", "forks ssh_config", "listen"},
		{"config.yaml", "forks: ‸", "50", ""},
		{"modules/x/module.yaml", "params:\n  a:\n    ‸", "required default", "steps"},
		{"tasks/t.yaml", "steps:\n  - name: far\n    task: ‸\n---\nname: go in\nsteps:\n  - name: near\n    run: id", "goin lib", "t"},
		{"tasks/t.yaml", "hosts: web1\nsteps:\n  - run: id\n---\nname: x\n‸", "steps vars hosts", "name"},
		{"tasks/t.yaml", "steps:\n  - name: far\n    run: id\n---\nname: x\nsteps:\n  - name: near\n    run: id\n  - if_changed: ‸", "near", "far"},
		{"files/x.yaml", "‸", "", "hosts"},
		{"tasks/t.yaml", "steps:\n  - name: conf\n    run: id\n  - { name: b, run: id }\n  - if_changed: ‸\n    run: id\n  - name: later", "conf b", "later"},
		{"tasks/t.yaml", "steps:\n  - name: conf\n    user: { name: ana }\n  - if_changed: [‸", "conf", "ana"},
		{"tasks/t.yaml", "steps:\n  - save_as: a\n    task:\n      name: in it\n  - {task: lib, save_as: b}\n  - run: echo ${{ saved.‸\n---\nname: in it\nreturns:\n  one: 1\nsteps: [{run: id}]", "${{saved.a}} ${{saved.a.one}} ${{saved.b.two}}", "${{saved.b.one}}"},
		{"tasks/t.yaml", "steps:\n  - save_as: a\n    core.task:\n      name: in it\n  - {core.task: lib, save_as: b}\n  - save_as: c\n    module.task: lib\n  - run: echo ${{ saved.‸\n---\nname: in it\nreturns:\n  one: 1\nsteps: [{run: id}]", "${{saved.a.one}} ${{saved.b.two}}", "${{saved.c.two}}"},
		{"tasks/t.yaml", "vars: {far: 1}\nsteps:\n  - run: id\n    save_as: gone\n---\nname: x\nvars: {near: 1}\nreturns:\n  a: ${{ ‸\nsteps:\n  - run: id\n    save_as: v", "${{near}} ${{saved.v}} ${{host.name}} ${{host.os}}", "${{far}} ${{saved.gone}}"},
		{"tasks/t.yaml", "vars:\n  all: [{ name: ana }]\nsteps:\n  - file:\n      content: |\n        ${{ for p in all | sort }}\n        ${{ ‸", "${{p.name}} ${{porta}}", "upper"},
		{"tasks/t.yaml", "vars:\n  all: [{ name: ana }]\nsteps:\n  - file:\n      content: |\n        ${{ for p in all }}\n        ${{ if p.name }}x${{ end }}\n        ${{ end }}\n        ${{ ‸", "${{porta}}", "${{p.name}}"},
		{"tasks/t.yaml", "vars: {cor: azul}\nsteps:\n  - file:\n      content: |\n        ${{ if cor == ‸", "porta cor", "${{porta}} upper"},
		{"tasks/t.yaml", "steps:\n  - run: echo ${{ porta | up‸", "upper join", "porta"},
		{"tasks/t.yaml", "vars: {dirs: [a]}\nsteps:\n  - for: q in dirs | ‸\n    run: id", "sort split", "dirs"},
		{"tasks/t.yaml", "steps:\n  - run: id\n    save_as: v\n  - if: test ${{ ‸", "${{saved.v}}", "${{v}}"},
		{"tasks/t.yaml", "vars:\n  all: [{ name: ana, key: x }]\nsteps:\n  - for: p in all\n    user: { name: \"${{ ‸", "${{p.name}} ${{p.key}}", "${{p}}"},
		{"tasks/t.yaml", "steps:\n  - for: q in [a, b]\n    user: { name: \"${{ ‸", "${{q}}", "${{q.a}}"},
		{"tasks/t.yaml", "steps:\n  - for: 'q in [{n: a}]'\n    user: { name: \"${{ ‸", "${{q.n}}", "${{q}}"},
		{"tasks/t.yaml", "vars: {dirs: [a]}\nsteps:\n  - run: id\n    save_as: v\n  - for: q in ‸\n    run: id", "dirs porta saved.v host.name", "q vault.senha ${{dirs}}"},
		{"tasks/t.yaml", "vars: {dirs: [a]}\nsteps:\n  - for: ‸", "", "dirs"},
		{"tasks/t.yaml", "vars:\n  all:\n    - name: ana\n      key: x\nsteps:\n  - for: p in all\n    run: echo ${{ ‸", "${{p.name}} ${{p.key}}", "$p_name"},
	} {
		f, row, col := at(dir, x.name, x.text)
		got := map[string]bool{}
		for _, i := range f.Complete(row, col) {
			got[strings.ReplaceAll(i.Label, " ", "")] = true
		}
		for _, w := range strings.Fields(x.want) {
			if !got[w] {
				t.Errorf("%q: missing %s in %v", x.text, w, got)
			}
		}
		for _, w := range strings.Fields(x.not) {
			if got[w] {
				t.Errorf("%q: %s should not be there", x.text, w)
			}
		}
	}
}

// Each part of a module is offered by its whole name, with its own options.
func TestCompleteParts(t *testing.T) {
	dir := folder(t)
	path := filepath.Join(dir, "modules/lib/module.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	text := "module: lib\ndescription: Two things\nparts:\n  disk:\n    description: A disk\n    params:\n      size: {type: size, description: How big}\n      state: {values: [present, absent]}\n    returns: {path: Where it is}\n  net: {description: A network}\nrun: go\n"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{
		"steps:\n  - name: x\n    module.lib.‸":        "module.lib.disk module.lib.net module.site",
		"steps:\n  - module.lib.disk:\n      ‸":        "size state",
		"steps:\n  - module.lib.disk:\n      state: ‸": "present absent",
	} {
		f, row, col := at(dir, "tasks/t.yaml", text)
		var got []string
		for _, i := range f.Complete(row, col) {
			got = append(got, i.Label)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%q: %v", text, got)
		}
	}
	f, row, col := at(dir, "tasks/t.yaml", "steps:\n  - module.lib.disk: {size: 1GB}\n    save_as: d\n  - run: echo ${{ saved.‸")
	if !slices.ContainsFunc(f.Complete(row, col), func(i Item) bool { return strings.ReplaceAll(i.Label, " ", "") == "${{saved.d.path}}" }) {
		t.Error("what the module returns is not offered")
	}
	f, row, col = at(dir, "tasks/t.yaml", "steps:\n  - module.lib.di‸sk: {size: 1GB}")
	if got, _, _ := f.Hover(row, col); !strings.Contains(got, "A disk") || !strings.Contains(got, "- `path`: Where it is") {
		t.Error(got)
	}
	if file, _, ok := f.Definition(row, col); !ok || file != path {
		t.Error(file, ok)
	}
}

// For an editor a dot ends a word, so a suggestion takes the place of all that
// was typed: the prefix is never written twice.
func TestModulePrefixes(t *testing.T) {
	dir := folder(t)
	path := filepath.Join(dir, "modules/file/module.yaml") // the name of a built-in one
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("module: file\ndescription: Minha\nparams: {meu: }\nrun: go\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ready := len(project.BuiltIn())
	for _, x := range []struct {
		text           string
		builtIn, own   int
		label, becomes string
	}{
		{"steps:\n  - ‸", ready, 2, "copy", "- name: $0\n  copy:\n    "},
		{"steps:\n  - ‸", ready, 2, "module.site", "- name: $0\n  module.site:\n    "},
		{"steps:\n  - name: x\n    core.‸", ready, 0, "core.copy", "core.copy:\n  $0"},
		{"steps:\n  - name: x\n    core.co‸", ready, 0, "core.run", "core.run: |\n  $0"},
		{"steps:\n  - core.‸", ready, 0, "core.run", "- name: $0\n  core.run: |\n    "},
		{"steps:\n  - name: x\n    module.‸", 0, 2, "module.site", "module.site:\n  $0"},
		{"steps:\n  - name: x\n    module.si‸", 0, 2, "module.file", "module.file:\n  $0"},
		{"steps:\n  - {name: x, module.si‸", 0, 2, "module.site", "- {name: x, module.site: $0"},
		{"steps:\n  - {name: x, core.‸", ready, 0, "core.file", "- {name: x, core.file: $0"},
		{"steps:\n  - core.copy: {}\n    ‸", 0, 0, "if", "if: $0"},
		{"steps:\n  - module.site: {}\n    module.‸", 0, 0, "", ""},
	} {
		f, row, col := at(dir, "tasks/t.yaml", x.text)
		builtIn, own, found := 0, 0, false
		for _, i := range f.Complete(row, col) {
			switch i.Source {
			case "built in":
				builtIn++
			case "of this project":
				own++
			}
			if (i.Kind == Module) != (i.Source != "") {
				t.Errorf("%q: %+v", x.text, i)
			}
			if i.Label == x.label {
				found = true
				line := f.Lines[row]
				if got := strings.TrimLeft(line[:col-i.Replace], " ") + i.Insert; got != x.becomes {
					t.Errorf("%q: %q becomes %q, and not %q", x.text, x.label, got, x.becomes)
				}
			}
		}
		if builtIn != x.builtIn || own != x.own || !found && x.label != "" {
			t.Errorf("%q: %d built in, %d of the project, %v", x.text, builtIn, own, found)
		}
	}
	for _, x := range [][3]string{ // the text, the hover and the definition
		{"steps:\n  - core.co‸py: {to: /x}", "**copy**\n\nSends a file", ""},
		{"steps:\n  - co‸re.copy: {to: /x}", "**copy**\n\nSends a file", ""},
		{"steps:\n  - core.copy: {t‸o: /x}", "Full path", ""},
		{"steps:\n  - fi‸le: {path: /x}", "**file**\n\nWrites a whole file", ""},
		{"steps:\n  - core.fi‸le: {path: /x}", "**file**\n\nWrites a whole file", ""},
		{"steps:\n  - module.fi‸le: {meu: x}", "**module.file**\n\nMinha", "modules/file/module.yaml"},
		{"steps:\n  - si‸te: {titulo: x}", "", ""},
		{"steps:\n  - core.si‸te: {titulo: x}", "", ""},
		{"steps:\n  - core.task: li‸b", "", "tasks/lib.yaml"},
	} {
		f, row, col := at(dir, "tasks/t.yaml", x[0])
		if got, _, _ := f.Hover(row, col); !strings.Contains(got, x[1]) || x[1] == "" && got != "" {
			t.Errorf("%q: hover %q", x[0], got)
		}
		if file, _, ok := f.Definition(row, col); ok != (x[2] != "") || ok && file != filepath.Join(dir, x[2]) {
			t.Errorf("%q: definition %s", x[0], file)
		}
	}
}

func TestInsert(t *testing.T) {
	dir := folder(t)
	for _, x := range [][3]string{
		{"steps:\n  - co‸", "copy", "name: $0\n  copy:\n    "},
		{"steps:\n  - r‸", "run", "name: $0\n  run: |\n    "},
		{"steps:\n  - name: x\n    co‸", "copy", "copy:\n  $0"},
		{"st‸", "steps", "steps:\n    - $0"},
		{"steps:\n  - copy: {to: /${{ po‸", "${{ porta }}", `porta \}\}`},
		{"steps:\n  - copy: {to: /${po‸", "${{ porta }}", `\${{ porta \}\}`},
		{"steps:\n  - copy: {to: \"/${{po‸ }}\"}", "${{ porta }}", ` porta \}\}`},
		{"steps:\n  - copy:\n      to: ${{ ‸}}", "${{ porta }}", `porta \}\}`},
		{"steps:\n  - run: echo ${po‸}", "${{ porta }}", `\${{ porta \}\}`},
	} {
		f, row, col := at(dir, "tasks/t.yaml", x[0])
		for _, i := range f.Complete(row, col) {
			if i.After > 0 != (strings.Contains(x[0], "‸}") || strings.Contains(x[0], "‸ }")) {
				t.Errorf("%q: %+v", x[0], i)
			}
			if i.Label == x[1] && i.Insert != x[2] {
				t.Errorf("%q: %q", x[0], i.Insert)
			}
		}
	}
}

func TestHoverAndDefinition(t *testing.T) {
	dir := folder(t)
	for _, x := range []struct {
		text, hover, file string
		line              int
	}{
		{"steps:\n  - run: id\n    time_li‸mit: 10m", "How long the step can take", "", 0},
		{"steps:\n  - co‸py: {to: /x}", "Sends a file", "", 0},
		{"steps:\n  - module.si‸te: {titulo: x}", "Publica", "modules/site/module.yaml", 0},
		{"steps:\n  - module.site: {tit‸ulo: x}", "O título. Required", "", 0},
		{"steps:\n  - task: li‸b", "", "tasks/lib.yaml", 0},
		{"steps:\n  - task: go i‸n\n---\nname: go in\nsteps: [{run: id}]", "", "tasks/t.yaml", 3},
		{"hosts: we‸b1", "1.1.1.1", "hosts.yaml", 2},
		{"hosts: s‸o", "web1", "hosts.yaml", 4},
		{"hosts: [banco, we‸b]", "web1", "hosts.yaml", 7},
		{"steps:\n  - copy: {from: nginx/si‸te.conf}", "", "files/nginx/site.conf", 0},
		{"steps:\n  - run: echo ${{ por‸ta }}", "80", "", 0},
		{"steps:\n  - run: echo $por‸ta", "", "", 0},
		{"steps:\n  - run: echo ${{ porta | up‸per }}", "capital letters", "", 0},
		{"steps:\n  - run: echo ${{ host.o‸s }}", "like ubuntu", "", 0},
		{"steps:\n  - {http: https://a, save_as: r}\n  - run: echo ${{ saved.r.tag‸.x }}", "**saved.r**: Saved by a step", "", 0},
		{"steps:\n  - copy: {to: \"/${por‸ta}\"}", "", "", 0},
		{"vars:\n  cor: azul\nsteps:\n  - copy: {to: \"/${{ co‸r }}\"}", "azul", "tasks/t.yaml", 1},
		{"steps:\n  - copy: {to: \"/${{vault.se‸nha}}\"}", "Secret from the vault", "", 0},
		{"steps:\n  - run: echo ${{ vault.site.us‸er }}", "robot", "", 0},
		{"steps:\n  - run: echo ${{ vault.site.pass‸word }}", "The value is not shown", "", 0},
		{"steps:\n  - run: echo ${{ vault.si‸te }}", "say which one", "", 0},
		{"steps:\n  - run: echo ${{ vault.site.to‸ken }}", "has no field", "", 0},
		{"steps:\n  - run: echo ${{ vault.chave.private_‸key }}", "not for tasks", "", 0},
	} {
		f, row, col := at(dir, "tasks/t.yaml", x.text)
		if got, _, _ := f.Hover(row, col); !strings.Contains(got, x.hover) || x.hover == "" && got != "" {
			t.Errorf("%q: hover %q", x.text, got)
		}
		file, line, ok := f.Definition(row, col)
		if ok != (x.file != "") || ok && (file != filepath.Join(dir, x.file) || line != x.line) {
			t.Errorf("%q: definition %s:%d %v", x.text, file, line, ok)
		}
	}
}

// Whatever is being typed, no place of a text may break the program.
func FuzzPlaces(f *testing.F) {
	f.Add("hosts: {a: [b, \"${{ x }}\"], c\nsteps:\n- - run: |\n   x\n # é\n  - copy: {")
	f.Fuzz(func(t *testing.T, text string) {
		file := Open(t.TempDir(), "tasks/t.yaml", text, nil)
		for row, l := range file.Lines {
			for col := range len(l) + 1 {
				file.Complete(row, col)
				file.Hover(row, col)
				file.Definition(row, col)
			}
		}
	})
}

// The editor says that a module is disabled, and what is wrong in modules.yaml.
func TestDisabledModule(t *testing.T) {
	dir := folder(t)
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, project.ModulesFile), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("modules:\n  site: {disabled: true}\n")
	f, row, col := at(dir, "tasks/t.yaml", "steps:\n  - name: x\n    module.‸")
	all := f.Complete(row, col)
	if len(all) != 1 || all[0].Label != "module.site" || all[0].Source != "disabled" {
		t.Errorf("%+v", all)
	}
	f, row, col = at(dir, "tasks/t.yaml", "steps:\n  - module.si‸te: {titulo: x}")
	if got, _, _ := f.Hover(row, col); !strings.Contains(got, "cops module enable site") {
		t.Error(got)
	}
	f, row, col = at(dir, project.ModulesFile, "modules:\n  site:\n    ‸")
	if all := f.Complete(row, col); len(all) != 4 {
		t.Errorf("%+v", all)
	}
	for text, want := range map[string]string{
		"- name: t\n  hosts: all\n  steps:\n    - name: x\n      module.site: { titulo: x }\n": "is disabled in this project",
	} {
		if got := project.Problems(dir, "tasks/t.yaml", text, nil); len(got) == 0 || !strings.Contains(got[0].Message, want) || got[0].Line != 5 && got[0].Line != 4 {
			t.Errorf("%+v", got)
		}
	}
	if got := project.Problems(dir, project.ModulesFile, "modules:\n  site: { off: true }\n", nil); len(got) != 1 || got[0].Line != 2 {
		t.Errorf("%+v", got)
	}
}
