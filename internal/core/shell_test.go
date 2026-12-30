package core

import (
	"os"
	"strings"
	"testing"
)

// The same value in every place of a script: it arrives as it is, and never
// runs.
func TestScriptValues(t *testing.T) {
	d := t.TempDir()
	evil := `a  b'"$(touch ` + d + `/hacked)` + "`touch " + d + "/hacked`" + `; touch ` + d + `/hacked \ * $HOME`
	write(t, d+"/evil", evil)
	places := map[string]string{
		"loose":       `printf %s ${{ X }}`,
		"double":      `printf %s "${{ X }}"`,
		"single":      `printf %s '${{ X }}'`,
		"dollar":      `printf %s $'${{ X }}'`,
		"middle":      `printf %s pre-${{ X }}-pos | sed 's/^pre-//; s/-pos$//'`,
		"assign":      `x=${{ X }}; printf %s "$x"`,
		"inside":      `printf %s "$(printf %s ${{ X }})"`,
		"inside both": `printf %s "$(printf %s "${{ X }}")"`,
		"old inside":  "printf %s \"`printf %s '${{ X }}'`\"",
		"heredoc":     "cat <<EOF\n        ${{ X }}\n        EOF\n      ",
		"default":     `printf %s "${nothing:-${{ X }}}"`,
		"default 2":   `printf %s ${nothing:-${{ X }}}`,
		"array":       `x=(a ${{ X }}); printf %s "${x[1]}"`,
		"for":         `for x in ${{ X }}; do printf %s "$x"; done`,
		"test":        `[[ ${{ X }} == ${{ X }} && "${{ X }}" = ${{ X }} ]] && printf %s ${{ X }}`,
		"case":        `case ${{ X }} in ${{ X }}) printf %s ${{ X }};; esac`,
		"function":    `f() { printf %s "$1"; }; f ${{ X }}`,
		"comment":     "# it's ${{ X }}\n      printf %s ${{ X }} # \"${{ X }}",
	}
	for name, script := range places {
		if name == "heredoc" {
			script = "cat <<EOF\n${{ X }}\nEOF"
		}
		for _, v := range []string{"mine", "saved.s", "saved.s.in.0"} {
			task := "vars: {mine: " + yamlText(evil) + "}\nsteps:\n  - {run: cat " + d + "/evil, save_as: s}\n"
			if v == "saved.s.in.0" {
				task = "steps:\n  - {run: 'cat " + d + "/json', save_as: s}\n"
				write(t, d+"/json", `{"in":[`+yamlText(evil)+`]}`)
			}
			task += "  - {run: " + yamlText(strings.ReplaceAll(script, "X", v)) + "}\n"
			_, got := run(t, t.Context(), "hosts: a\n"+task, false)
			if last := got[len(got)-1]; strings.TrimSpace(last.Output) != evil {
				t.Errorf("%s, %s: %s %q", name, v, last.Detail, last.Output)
			}
		}
	}
	if _, err := os.Stat(d + "/hacked"); err == nil {
		t.Fatal("a value ran as a command")
	}
}

func yamlText(s string) string { // JSON is YAML
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(s) + `"`
}

func TestScriptNumbers(t *testing.T) {
	d := t.TempDir()
	begin := "vars: {n: 4, bad: 'a[$(touch " + d + "/x)]', f: 'a b'}\nsteps:\n  - {name: s, run: \"echo 'a[$(touch " + d + "/x)]'\", save_as: s}\n  - {name: m, run: echo 3, save_as: m}\n"
	flow(t, false, begin+`
  - {name: a, run: 'test $((${{ n }} * ${{ saved.m }} + 1)) = 13'}
  - {name: b, if: '[[ ${{ saved.m }} -lt ${{ n }} ]]', run: 'x=(a b c d); test "${x[${{ saved.m }}]}" = d'}
  - {name: c, if: 'test ${{ saved.m }} -gt ${{ n }}', run: id}
`, "ran s", "ran m", "ran a", "ran b", "skipped c")
	for script, want := range map[string]string{
		"echo $((${{ bad }}))":             "${{ bad }} is used in a calculation and is not a whole number",
		"echo $((${{ saved.s }}))":         "${{ saved.s }} is used in a calculation",
		"[[ ${{ saved.s }} -eq 1 ]]":       "${{ saved.s }} is used in a calculation",
		"x=(1); echo ${x[${{ saved.s }}]}": "${{ saved.s }} is used in a calculation",
		"((x = ${{ saved.s }})) || true":   "${{ saved.s }} is used in a calculation",
		"echo $n":                          "$n is of the shell: for the variable of capiops, write ${{ n }}",
		"${{ f }}=1":                       "",
		"export ${{ n }}=1":                "it cannot be the name",
		"cat <<'EOF'\n${{ n }}\nEOF":       "has quotes in its mark",
		"echo \"${{ n }}":                  "the script has a mistake in its line 1",
		"echo ${{ nope }}":                 "unknown variable ${{ nope }}",
		"echo ${{ n | shout }}":            "no function",
	} {
		text := attempt(t, begin+"  - {run: "+yamlText(script)+"}")
		if want != "" && !strings.Contains(text, want) {
			t.Errorf("%s: %s", script, text)
		}
	}
	if _, err := os.Stat(d + "/x"); err == nil {
		t.Fatal("a calculation ran a command")
	}
}
