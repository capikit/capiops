package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
)

func writeIn(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, name), text)
}

// textOf is what a file has after a task, with this `content`.
func textOf(t *testing.T, vars, content string) (string, error) {
	t.Helper()
	d := t.TempDir()
	files := map[string]string{
		"hosts.yaml":   "hosts: {a: }",
		"tasks/t.yaml": "- name: t\n  hosts: a\n  vars:\n" + indent(vars, 4) + "  steps:\n    - file:\n        path: " + d + "/f\n        state: present\n        content: |\n" + indent(content, 10),
	}
	dir := t.TempDir()
	for name, text := range files {
		writeIn(t, dir, name, text)
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := p.Task("t")
	if err != nil {
		return "", err
	}
	job, err := Prepare(p, Request{Task: tk, Remote: remote.Options{Command: local}, Secret: func(string) (string, error) { return "s3cret", nil }})
	if err != nil {
		return "", err
	}
	if sum := job.Run(t.Context(), func(Event) {}); sum.Failed() > 0 {
		t.Fatal(sum.Hosts[0].Error)
	}
	return read(t, d+"/f"), nil
}

func indent(s string, n int) string {
	var out strings.Builder
	for l := range strings.Lines(s) {
		out.WriteString(strings.Repeat(" ", n) + l)
	}
	return out.String() + "\n"
}

const things = `servers:
  - {name: b, address: 10.0.0.2, port: 80, on: true}
  - {name: a, address: 10.0.0.1, port: 8080, on: false, tags: [x, y]}
ports: [443, 80]
env: production
domains: a.com,b.com
empty: ""
none: []`

func TestTextOfFile(t *testing.T) {
	for _, x := range []struct{ content, want string }{
		{"up {\n${{ for s in servers }}\n  server ${{ s.address }}:${{ s.port }};\n${{ end }}\n}", "up {\n  server 10.0.0.2:80;\n  server 10.0.0.1:8080;\n}\n"},
		{"up {\n  ${{ for s in servers }}\n    ${{ if s.on }}\n    ${{ s.name }}\n    ${{ else }}\n    # ${{ s.name }}\n    ${{ end }}\n  ${{ end }}\n}", "up {\n    b\n    # a\n}\n"},
		{"listen ${{ ports | sort | join(\", \") }}; ${{ env | upper }}", "listen 80, 443; PRODUCTION\n"},
		{"${{ for d in domains | split(\",\") }}[${{ d }}]${{ end }}", "[a.com][b.com]\n"},
		{"${{ for n in [1, 2] }}\n${{ for p in ports }}\n${{ n }}-${{ p }}\n${{ end }}\n${{ end }}", "1-443\n1-80\n2-443\n2-80\n"},
		{"${{ if env == \"test\" }}\nt\n${{ else if env == 'production' }}\np\n${{ else }}\no\n${{ end }}", "p\n"},
		{"a ${{ if env != \"production\" or 443 in ports and not empty }}yes${{ else }}no${{ end }}", "a yes\n"},
		{"${{ if ports | count >= 2 }}many${{ end }}", "many\n"},
		{"${{ if none }}x${{ end }}${{ if \"duct\" in env }}y${{ end }}", "y\n"},
		{"${{ for s in servers }}\n${{ if s.tags }}${{ s.tags | join(\" \") }}${{ end }}${{ s.tags.0 | default(\"-\") }}\n${{ end }}", "-\nx yx\n"},
		{"${{ for s in none }}\nx\n${{ end }}\nlast", "last\n"},
		{"$${{ if x }} ${HOME} $${{ end }}", "${{ if x }} ${HOME} ${{ end }}\n"},
	} {
		got, err := textOf(t, things, x.content)
		// The | of YAML ends with one line break, and a block may leave none.
		if err != nil || got != x.want {
			t.Errorf("%s\n got %q %v\nwant %q", x.content, got, err, x.want)
		}
	}
	for content, said := range map[string]string{
		"a\n${{ for s in servers }}\nb": "line 2 of the text: this for has no ${{ end }}",
		"${{ if env }}":                 "this if has no",
		"${{ end }}":                    "without a for or an if",
		"${{ for s in servers }}x${{ else }}y${{ end }}":   "cannot have ${{ else }}",
		"${{ if env }}a${{ else }}b${{ else }}c${{ end }}": "cannot have ${{ else }}",
		"${{ if env == test }}a${{ end }}":                 `put quotes around it: "test"`,
		"${{ if env > 3 }}a${{ end }}":                     "one of the two is not a number",
		"${{ if (env) }}a${{ end }}":                       "no parentheses",
		"${{ if env = \"a\" }}a${{ end }}":                 `"=" cannot be here`,
		"${{ if env and }}a${{ end }}":                     "something is missing",
		"${{ if env == }}a${{ end }}":                      "something is missing at the end",
		"${{ if }}a${{ end }}":                             "needs a condition",
		"${{ if empty }}${{ typo }}${{ end }}":             "typo",
		"${{ for s in servers }}${{ s.adress }}${{ end }}": `there is no "adress"`,
		"${{ for s in severs }}${{ s }}${{ end }}":         "severs",
		"${{ for env in ports }}${{ env }}${{ end }}":      "already a variable named env",
		"${{ env | title }}":                               `no function "title"`,
		"${{ env | replace(a, b) }}":                       `goes in quotes`,
		"${{ ports | upper }}":                             "upper: it is for a text",
	} {
		if _, err := textOf(t, things, content); err == nil || !strings.Contains(err.Error(), said) {
			t.Errorf("%s: %v, want %q", content, err, said)
		}
	}
}

// A password that was changed would not be hidden in what a step says.
func TestTextWithSecret(t *testing.T) {
	vars := "key: ${{ vault.k }}\nusers:\n  - {name: ana, password: \"${{ vault.k }}\"}"
	got, err := textOf(t, vars, "${{ for u in users }}${{ u.name }}=${{ u.password }}${{ end }} ${{ key }}")
	if err != nil || got != "ana=s3cret s3cret\n" {
		t.Errorf("%q %v", got, err)
	}
	for _, content := range []string{"${{ key | upper }}", "${{ vault.k | upper }}", "${{ for u in users }}${{ u.password | upper }}${{ end }}"} {
		if _, err := textOf(t, vars, content); err == nil || !strings.Contains(err.Error(), "without functions") {
			t.Errorf("%s: %v", content, err)
		}
	}
	if _, err := textOf(t, "key: ${{ vault.k | upper }}", "a"); err == nil || !strings.Contains(err.Error(), "without functions") {
		t.Error(err)
	}
}

// One loop inside another cannot keep the program busy forever.
func TestTextTooBig(t *testing.T) {
	list := "n: [" + strings.Repeat("1, ", 999) + "1]"
	start := time.Now()
	_, err := textOf(t, list, "${{ for a in n }}${{ for b in n }}${{ for c in n }}${{ end }}${{ end }}${{ end }}")
	if err == nil || !strings.Contains(err.Error(), "too big") || time.Since(start) > 20*time.Second {
		t.Error(err, time.Since(start))
	}
}

// Functions work in every place, also on what only the host knows.
func TestFunctionsInSteps(t *testing.T) {
	d := t.TempDir()
	got := flow(t, false, "vars: {d: "+d+`, name: Capi}
steps:
  - {name: s, run: "echo b,a", save_as: list}
  - {name: shell, if: 'test "${{ saved.list | upper }}" = B,A', run: 'echo "${{ saved.list | split(",") | sort | join("-") }} ${{ name | lower }}"'}
  - {name: loop, for: 'x in saved.list | split(",")', run: 'echo "${{ x }}"'}
  - {name: text, file: {path: "${{ d }}/f", state: present, content: "${{ for x in saved.list | split(',') }}<${{ x }}>${{ end }}"}}
  - {name: never, if: "false", run: id, save_as: none}
  - {name: instead, run: 'echo ${{ saved.none | default("x y") }}'}
`, "ran s", "ran shell", "ran loop [b]", "ran loop [a]", "changed text", "skipped", "ran instead")
	if got[1].Output != "a-b capi" || got[6].Output != "x y" || read(t, d+"/f") != "<b><a>" {
		t.Errorf("%+v", got)
	}
	for content, said := range map[string]string{
		"${{ for x in name }}a${{ end }}": "for of the shell", "${{ if name }}a${{ end }}": "the if of the shell",
	} {
		dir := t.TempDir()
		writeIn(t, dir, "hosts.yaml", "hosts: {a: }")
		writeIn(t, dir, "tasks/t.yaml", "- name: t\n  hosts: a\n  vars: {name: x}\n  steps:\n    - run: echo '"+content+"'\n")
		p, _ := project.Load(dir)
		tk, err := p.Task("t")
		if err == nil {
			_, err = Prepare(p, Request{Task: tk, Remote: remote.Options{Command: local}})
		}
		if err == nil || !strings.Contains(err.Error(), said) {
			t.Errorf("%s: %v", content, err)
		}
	}
}
