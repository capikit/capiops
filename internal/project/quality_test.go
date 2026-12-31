package project

import (
	"fmt"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project/tasktest"
	"github.com/capikit/capiops/internal/secret"
)

func TestRules(t *testing.T) {
	files := map[string]string{
		HostsFile:       "hosts: {a: {vars: {key: '${{ vault.s }}', port: 80}}}",
		"files/plain":   "x",
		"files/secrets": "k=${{ key }}",
	}
	dir := write(t, files)
	for text, want := range map[string]string{ // the rule and the line
		"steps:\n  - run: |\n      if true; then\n        echo ${{ port }}\n":                                        " 4",
		"steps:\n  - run: \"if true; then echo\"\n":                                                                  "script 3",
		"steps:\n  - run: |\n      id\n      pg_dump app | gzip > /x\n":                                              "pipe 5",
		"steps:\n  - run:\n      script: |\n        sudo pg_dump app | gzip > /x\n":                                  "pipe 5",
		"steps:\n  - run: if true; then curl a | sh; fi\n":                                                           "pipe 3",
		"steps:\n  - run: |\n      set -o pipefail\n      curl a | sh\n":                                             "",
		"steps:\n  - run: echo ${{ port }} | tee /x\n":                                                               "",
		"steps:\n  - run: ps aux | grep x | wc -l\n":                                                                 "",
		"steps:\n  - run: if docker ps | grep -q x; then id; fi\n":                                                   "",
		"steps:\n  - run: {script: docker ps | cat, read_only: true}\n":                                              "",
		"steps:\n  - run: docker ps | cat\n    save_as: v\n":                                                         "",
		"vars: {f: plain, x: 1}\nsteps:\n  - copy: {from: '${{ f }}', to: /x, vars: true}\n":                         "",
		"steps:\n  - run: v=$(docker ps | wc -l)\n":                                                                  "",
		"steps:\n  - run: docker ps | grep x || id\n":                                                                "",
		"steps:\n  - run: '[[ a =~ ^a$ ]] && x=(1 2) && cat <(id) <<< ${{ port }}'\n":                                "",
		"steps:\n  - run: |\n      cat > /x <<EOF\n      ${{ port }} $(id)\n      EOF\n":                             "",
		"steps:\n  - file: {path: /x, content: '${{ vault.s }}', state: present}\n":                                  "secret-file 3",
		"steps:\n  - file:\n      path: /x\n      content: ${{ key }}\n      state: present\n      mode: \"0644\"\n": "secret-file 7",
		"steps:\n  - copy: {from: secrets, to: /x, vars: true}\n":                                                    "secret-file 3",
		"steps:\n  - copy: {from: secrets, to: /x, vars: true, mode: '0640'}\n":                                      "",
		"steps:\n  - copy: {from: secrets, to: /x}\n":                                                                "",
		"steps:\n  - copy: {from: plain, to: /x}\n":                                                                  "",
		"steps:\n  - directory: {path: /x/y, state: present, mode: '0777'}\n":                                        "writable 3",
		"steps:\n  - directory: {path: /x/y, state: absent}\n":                                                       "",
		"vars:\n  one: 1\n  two: 2\nsteps:\n  - run: echo ${{ one }}\n":                                              "unused 4",
		"vars: {one: [1]}\nsteps:\n  - {run: 'echo ${{ x }}', for: x in one}\n":                                      "",
		"vars: {one: 1}\nsteps:\n  - run: id\n    if: test ${{ one }} = 1\n":                                         "",
		"vars: {key: 1}\nsteps:\n  - copy: {from: secrets, to: /x, vars: true}\n":                                    "",
		"vars: {one: 1}\nreturns: {a: '${{ one }}'}\nsteps:\n  - run: id\n":                                          "",
	} {
		text = "hosts: a\n" + text
		got := Problems(dir, "tasks/t.yaml", tasktest.List("tasks/t.yaml", text), []secret.About{{Name: "s", Kind: secret.Text, Has: []string{"value"}}})
		var is []string
		for _, p := range got {
			is = append(is, p.Rule+" "+string(rune('0'+p.Line)))
			if p.Warning == (p.Rule == "script" || p.Rule == "") {
				t.Errorf("only a script with a mistake is an error: %+v", p)
			}
		}
		if strings.Join(is, ",") != want {
			t.Errorf("%s: %+v, and not %q", text, got, want)
		}
	}
	files["config.yaml"] = "lint_ignore: [pipe, writable]\n"
	dir = write(t, files)
	text := "hosts: a\nvars: {x: 1}\nsteps:\n  - run: curl a | sh\n  - directory: {path: /x/y, state: present, mode: '0777'}\n"
	if got := Problems(dir, "tasks/t.yaml", tasktest.List("tasks/t.yaml", text), nil); len(got) != 1 || got[0].Rule != "unused" {
		t.Errorf("%+v", got)
	}
	if got := Problems(dir, "config.yaml", "lint_ignore: [pipe, nope]\n", nil); len(got) != 1 || !strings.Contains(got[0].Message, `"nope" is not a rule`) {
		t.Errorf("%+v", got)
	}
}

// The line is the one of the option, and not only of the step.
func TestPlaceOfAProblem(t *testing.T) {
	dir := write(t, map[string]string{HostsFile: "hosts: {a: }", "files/plain": "x"})
	for text, want := range map[string]string{
		"  - copy:\n      from: nope\n      to: /x\n":                        "4 file nope not found in files/",
		"  - copy:\n      from: plain\n      to: /x\n      mode: \"0999\"\n": `6 invalid mode "0999": use something like 0644`,
		"  - copy:\n      from: plain\n      from: plain\n      to: /x\n":    `4 "from" appears twice`,
		"  - run:\n      script: id\n      read_only: ban\n":                 `5 "ban": use true or false`,
		"  - git:\n      to: /x/y\n":                                         "3 missing `repo`: the address of the repository",
		"  - run: id\n  - copy:\n      frum: plain\n      to: /x\n":          `5 unknown option "frum"`,
	} {
		text = "hosts: a\nsteps:\n" + text
		got := Problems(dir, "tasks/t.yaml", tasktest.List("tasks/t.yaml", text), nil)
		if len(got) != 1 || !strings.HasPrefix(fmt.Sprint(got[0].Line, " ", got[0].Message), want) {
			t.Errorf("%s: %+v, and not %s", text, got, want)
		}
	}
}
