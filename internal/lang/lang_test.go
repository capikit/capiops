package lang

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project/tasktest"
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
	return Open(dir, name, before+after, []string{"senha"}), row, len(before) - strings.LastIndex(before, "\n") - 1
}

func TestComplete(t *testing.T) {
	dir := folder(t)
	for _, x := range []struct{ name, text, want, not string }{
		{"tasks/t.yaml", "‸", "description hosts returns steps sudo vars", "copy"},
		{"tasks/t.yaml", "hosts: web\n‸", "steps", "hosts"},
		{"tasks/t.yaml", "hosts: ‸", "all web web1 banco", "steps"},
		{"tasks/t.yaml", "hosts: [web1, b‸", "banco", ""},
		{"tasks/t.yaml", "hosts:\n  - ‸", "all web1", "run"},
		{"tasks/t.yaml", "sudo: ‸", "true false", ""},
		{"tasks/t.yaml", "steps:\n  - run: id\n    here: ‸", "true once", "false"},
		{"tasks/t.yaml", "steps:\n  - ‸", "copy run package service site name if if_changed", "hosts"},
		{"tasks/t.yaml", "steps:\n  - run: id\n    name: x\n  - ‸", "copy run name", ""},
		{"tasks/t.yaml", "steps:\n  - ‸\n  - run: id\n    name: x", "copy run name", ""},
		{"tasks/t.yaml", "steps:\n- ‸", "copy site", "hosts"},
		{"tasks/t.yaml", "steps:\n  - name: oi\n    ‸", "copy site if", "name"},
		{"tasks/t.yaml", "steps:\n  - copy:\n      to: /x\n    ‸", "name if", "run copy"},
		{"tasks/t.yaml", "steps:\n  - ‸\n    copy: {}\n  - run: x", "name if", "run copy"},
		{"tasks/t.yaml", "steps:\n  - copy:\n      ‸", "from to mode owner", "run name"},
		{"tasks/t.yaml", "steps:\n  - copy:\n      to: /x\n      ‸\n  - run: id", "from mode", "to run"},
		{"tasks/t.yaml", "steps:\n  - copy: { to: /x, ‸", "from mode", "to run"},
		{"tasks/t.yaml", "steps:\n  - copy: { from: ng‸", "nginx/site.conf", "mode"},
		{"tasks/t.yaml", "steps:\n  - service: { name: \"${{ porta }}\", state: ‸ }", "running reloaded", "name"},
		{"tasks/t.yaml", "steps:\n  - service: { name: a${{ porta }}, ‸ }", "state at_boot", "run"},
		{"tasks/t.yaml", "steps:\n  - site:\n      ‸", "titulo", "run"},
		{"tasks/t.yaml", "vars: { cor: azul }\nsteps:\n  - copy:\n      to: /srv/${‸", "${{porta}} ${{dominio}} ${{host.name}} ${{host.os}} ${{cor}} ${{vault.senha}}", "from"},
		{"tasks/t.yaml", "vars:\n  cor: azul\nsteps:\n  - run: |\n      set -e\n      x: y\n      echo ${{ ‸", "${{porta}} ${{cor}} ${{vault.senha}}", "$porta"},
		{"tasks/t.yaml", "steps:\n  - run: |\n      sudo‸", "", "run copy"},
		{"tasks/t.yaml", "# hos‸", "", "hosts"},
		{"hosts.yaml", "hosts:\n  web1:\n    ‸", "address user port groups vars password", "hosts"},
		{"hosts.yaml", "hosts:\n  web1: { groups: [‸", "web", "web1"},
		{"hosts.yaml", "hosts:\n  web1:\n    password: ‸", "${{vault.senha}}", ""},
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
		{"steps:\n  - co‸py: {to: /x}", "Sends a file", "", 0},
		{"steps:\n  - si‸te: {titulo: x}", "Publica", "modules/site/module.yaml", 0},
		{"steps:\n  - site: {tit‸ulo: x}", "O título Required", "", 0},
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
