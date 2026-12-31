package core

import (
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/proto"
)

// These run for real on this computer: only things inside a temporary folder.

func flow(t *testing.T, check bool, task string, want ...string) []proto.Result {
	t.Helper()
	_, got := run(t, t.Context(), "hosts: a\n"+task, check)
	same(t, got, want...)
	return got
}

// same compares the beginning of "status name (detail)" of each step.
func same(t *testing.T, got []proto.Result, want ...string) {
	t.Helper()
	for i := range max(len(got), len(want)) {
		text := "nothing"
		if i < len(got) {
			text = string(got[i].Status) + " " + got[i].Name + " (" + got[i].Detail + ")"
		}
		if i >= len(want) || !strings.HasPrefix(text, want[i]) {
			t.Errorf("step %d of %q: %s", i+1, want, text)
		}
	}
}

func TestIf(t *testing.T) {
	flow(t, false, `
vars: {port: 80}
steps:
  - {if: 'test "${{ port }}" = 80', name: a, run: id}
  - {if: "false", name: b, run: id}
  - {if: 'test "x" -gt 3', name: c, run: id}
  - {if: "echo a | grep -q b", name: d, run: id}
  - {if: "yes | head -1", name: e, run: id}
  - {if: "command -v no-such-program", name: f, run: id}
`, "ran a", "skipped b (the condition was not met)", "skipped c (the condition was not met: test: x: ", "skipped d", "ran e", "skipped f")
	// What could not be checked is not a "no".
	for cond, said := range map[string]string{
		"tets -f /etc/passwd": "tets: ", "no-such-program | grep x": "no-such-program",
	} {
		flow(t, false, "vars: {port: 80}\nsteps:\n  - if: "+cond+"\n    name: a\n    run: id\n  - run: id", "failed a (the condition could not be checked: "+said)
	}
}

func TestIfChanged(t *testing.T) {
	d := t.TempDir()
	task := `
vars: {d: ` + d + `}
steps:
  - {name: one, file: {path: "${{ d }}/one", content: a, state: present}}
  - {name: two, file: {path: "${{ d }}/two", content: b, state: present}}
  - {name: maybe, if: 'test -e "${{ d }}/no"', run: id}
  - {name: x, if_changed: one, run: id}
  - {name: y, if_changed: [maybe, two], run: id}
  - {name: z, if_changed: maybe, run: id}
  - {name: after, if_changed: x, run: id}
`
	flow(t, true, task, "changed", "changed", "skipped", "unknown x", "unknown y", "skipped", "unknown after (only if x changes something)")
	flow(t, false, task, "changed", "changed", "skipped", "ran x", "ran y", "skipped z (maybe did not change)", "ran after")
	write(t, d+"/two", "other")
}

// The file changed, the test after it failed, and the service was never
// reloaded. The next run finds the file right, and must reload anyway.
func TestDebts(t *testing.T) {
	d := t.TempDir()
	owed := map[string]bool{}
	files := map[string]string{
		"tasks/m.yaml": "vars: {d: }\nsteps:\n  - {name: in, file: {path: '${{ d }}/in', content: a, state: present}}\n  - run: test -e \"${{ d }}/good\"\n  - {name: reload in, if_changed: in, run: id}",
		"tasks/t.yaml": "hosts: a\nvars: {d: " + d + `}
steps:
  - {name: conf, for: 'f in [a, b]', file: {path: "${{ d }}/${{ f }}", content: x, state: present}}
  - task: {name: m, vars: {d: "${{ d }}"}}
  - {name: reload, if_changed: conf, run: id}
  - {name: again, if_changed: conf, run: id}`,
	}
	do := func(check bool, want ...string) {
		t.Helper()
		_, got := runWith(t, t.Context(), Request{
			Check: check,
			Debts: func(string) (out []string, _ error) {
				for k, on := range owed {
					if on {
						out = append(out, k)
					}
				}
				return out, nil
			},
			OnDebt: func(_ string, d proto.Debt) { owed[d.Name] = d.Owed },
		}, files)
		same(t, got, want...)
	}
	do(false, "changed", "changed", "changed m › in", "failed m › ")
	if !owed["conf"] || !owed["m/in"] {
		t.Fatalf("%v", owed)
	}
	do(false, "ok", "ok", "ok m › in", "failed")
	write(t, d+"/good", "")
	do(true, "ok", "ok", "ok", "unknown", "unknown m › reload in", "unknown reload", "unknown again")
	do(false, "ok", "ok", "ok", "ran", "ran m › reload in (pending from an earlier run)", "ran reload (pending", "ran again (pending")
	do(false, "ok", "ok", "ok", "ran", "skipped", "skipped", "skipped")
}

func TestSaveAs(t *testing.T) {
	d := t.TempDir()
	task := `
vars: {d: ` + d + `}
steps:
  - {name: v, run: "echo 1.2; echo warn >&2", save_as: version}
  - {name: same, if: 'test "${{ saved.version }}" = 1.2', run: 'echo "got ${{ saved.version }}"'}
  - {name: "file ${{ saved.version }}", file: {path: "${{ d }}/v${{ saved.version }}", content: "v=${{ saved.version }}", state: present}}
  - {name: never, if: "false", run: echo x, save_as: none}
  - {name: empty, if: 'test -z "${{ saved.none }}"', run: id}
  - {name: loop, for: n in saved.version, run: 'echo "${{ n }} ${{ saved.version }}"'}
`
	flow(t, true, task, "unknown v", "unknown same (needs saved.version", "unknown file ${{ saved.version }} (needs saved.version", "skipped never", "unknown empty ()", "unknown loop (needs saved.version")
	// What only looks also runs in --check, so the rest is known.
	flow(t, true, strings.Replace(task, `run: "echo 1.2; echo warn >&2"`, `run: {script: "echo 1.2", read_only: true}`, 1),
		"ok v (saved in version)", "unknown same ()", "changed file 1.2", "skipped", "unknown", "unknown loop [1.2] ()")
	got := flow(t, false, task, "ran v (saved in version)", "ran same", "changed file 1.2", "skipped never", "ran empty", "ran loop [1.2]")
	if got[0].Output != "warn" || got[1].Output != "got 1.2" || got[5].Output != "1.2 1.2" || read(t, d+"/v1.2") != "v=1.2" {
		t.Errorf("%+v", got)
	}
	// It needs what another step would install. Without one, it is a failure.
	early := "\n  - {name: a, run: {script: cat " + d + "/new, read_only: true}, save_as: n}\n  - {name: b, if: " + d + "/new, run: id}\n  - {name: c, file: {path: " + d + "/c, content: '${{ saved.n }}', state: present}}"
	flow(t, true, "steps:\n  - file: {path: "+d+"/new, content: x, state: present}"+early, "changed", "unknown a (cannot be known before", "unknown b (cannot be known before", "unknown c (needs saved.n")
	flow(t, true, "steps:"+early, "failed a")
	// A program that is not there yet is not told as a mistake.
	soon := flow(t, true, "steps:\n  - file: {path: "+d+"/new, content: x, state: present}\n  - {name: a, run: {script: no-such-program, read_only: true}}", "changed", "unknown a (cannot be known before")
	if soon[1].Output != "" {
		t.Errorf("%q", soon[1].Output)
	}
	for script, said := range map[string]string{
		"no-such-program 2>&1 | cut -c1-9": "code 127", "head -c 6000000 /dev/zero | tr '\\0' a": "more than 5 MB", `printf '\377'`: "not text",
	} {
		got := flow(t, false, "steps:\n  - name: a\n    save_as: v\n    run: |\n      "+script, "failed a (")
		if !strings.Contains(got[0].Detail, said) {
			t.Errorf("%s: %+v", script, got)
		}
	}
}

// What a host answers is only text: it does not open secrets, choose files of
// this computer or become a command.
func TestSavedIsNotTrusted(t *testing.T) {
	d := t.TempDir()
	flow(t, false, `
steps:
  - {name: a, run: "printf '%s' '$''{{ vault.key }} $(touch `+d+`/x)'", save_as: v}
  - {name: b, file: {path: `+d+`/f, content: "${{ saved.v }}", state: present}}
  - {name: c, for: i in saved.v, run: 'echo "${{ i }}" > `+d+`/g'}
`, "ran", "changed", "ran")
	for _, f := range []string{"/f", "/g"} {
		if got := strings.TrimSpace(read(t, d+f)); got != "${{ vault.key }} $(touch "+d+"/x)" {
			t.Errorf("%s: %q", f, got)
		}
	}
	for _, step := range []string{
		"task: {name: m, vars: {f: '${{ saved.v }}'}}", "task: {name: m, vars: {f: 'a${{ saved.v }}'}}",
		"for: f in saved.v\n    copy: {from: '${{ f }}', to: " + d + "/out}",
	} {
		text := attempt(t, "steps:\n  - {run: echo private, save_as: v}\n  - "+step+"\n---\nname: m\nvars: {f: }\nsteps: [{copy: {from: '${{ f }}', to: "+d+"/out}}]")
		if !strings.Contains(text, "cannot choose a file") {
			t.Errorf("%s: %s", step, text)
		}
	}
}

func TestFor(t *testing.T) {
	d := t.TempDir()
	got := flow(t, false, `
vars: {d: `+d+`, list: "a\n\n b \n", key: "${{ vault.x }}", people: [{name: ana, pass: "${{ vault.x }}"}, {name: bia, pass: x}]}
steps:
  - {name: s, for: 'n in [1, yes, "a b"]', if: 'test "${{ n }}" != yes', run: 'echo "${{ n }}"'}
  - for: person in people
    file: {path: "${{ d }}/${{ person.name }}", content: "${{ person.pass }}", state: present}
  - {for: 'person in [{name: ana, pass: "${{ key }}"}]', run: 'echo "${{ person.name }} ${{ person.pass }}"'}
  - {for: 'person in [{name: ana, pass: "${{ key }}"}]', run: 'env | grep -c "[l]onga" || true'}
  - {name: l, for: l in list, run: 'echo "${{ l }}"'}
  - {name: none, for: 'l in []', run: id}
  - {name: after, if_changed: none, run: id}
`, "ran s [1]", "ran s [a b]", "skipped s (1 of 3 did not", "changed "+d+"/ana", "changed "+d+"/bia", "ran", "ran", "ran l [a]", "ran l [b]", "skipped none (the list is empty)", "skipped after")
	if got[5].Output != "ana ***" || got[6].Output != "0" || read(t, d+"/ana") != "s3nh4-longa" {
		t.Errorf("%+v", got)
	}
	if i := slices.IndexFunc(got, func(r proto.Result) bool { return strings.Contains(r.Name+r.Detail+r.Output, "longa") }); i >= 0 {
		t.Errorf("the secret is there: %+v", got[i])
	}
}
