package project

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/secret"
	"go.yaml.in/yaml/v3"
)

// Use is a place of the project that needs a secret.
type Use struct {
	Secret string `json:"-"`
	// Kind is what it is there: host, group, defaults, vars, task, module, file or
	// schedule,
	// and Name which one, when there can be some.
	Kind string `json:"kind"`
	Name string `json:"name,omitempty"`
	File string `json:"file,omitempty"` // a schedule has none
	Line int    `json:"line,omitempty"`
	As   string `json:"as"` // access, or value
}

const (
	AsAccess = "access"
	AsValue  = "value"
)

func (u Use) String() string {
	if u.File == "" { // of the database, as a schedule
		return u.Kind + " " + u.Name
	}
	if u.Name == "" || u.Kind == "file" {
		return u.Kind + " (" + u.File + ")"
	}
	return u.Kind + " " + u.Name + " (" + u.File + ")"
}

// maxSent is the largest file of files/ that is looked at. A text with variables
// is much smaller.
const maxSent = 1 << 20

// SecretUses are all the places, read now. A file that is written wrong counts
// too: what it says can be of somebody that is in the middle of a change.
func (p *Project) SecretUses() (out []Use) {
	for _, name := range p.Files() {
		if text, err := os.ReadFile(Path(p.Dir, name)); err == nil {
			out = append(out, usesIn(name, IsHosts(p.Dir, name), string(text))...)
		}
	}
	seen := map[string]bool{}
	dirs := []string{p.Dir}
	for _, d := range TaskDirs(p.Dir)[1:] {
		dirs = append(dirs, filepath.Dir(d))
	}
	for _, m := range p.Modules() {
		dirs = append(dirs, filepath.Dir(Path(p.Dir, p.ModulePath(m)+"/module.yaml")))
	}
	for _, d := range dirs {
		root := filepath.Join(d, "files")
		_ = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
			if err != nil || !e.Type().IsRegular() || seen[path] {
				return nil
			}
			seen[path] = true
			if info, err := e.Info(); err != nil || info.Size() > maxSent {
				return nil
			}
			text, err := os.ReadFile(path)
			if err != nil || !bytes.Contains(text, []byte("vault.")) {
				return nil
			}
			name := path
			if rel, err := filepath.Rel(p.Dir, path); err == nil && filepath.IsLocal(rel) {
				name = filepath.ToSlash(rel)
			}
			out = append(out, valuesIn(string(text), 1, Use{Kind: "file", Name: name, File: name})...)
			return nil
		})
	}
	return out
}

// valuesIn finds ${{ vault.name }} in a text that starts in a line.
func valuesIn(text string, line int, like Use) (out []Use) {
	for i, l := range strings.Split(text, "\n") {
		for _, m := range reference.FindAllStringSubmatch(l, -1) {
			for _, name := range uses(m[0]) {
				if ref, ok := strings.CutPrefix(name, "vault."); ok {
					like.Secret, _ = secret.Split(ref)
					like.Line, like.As = line+i, AsValue
					out = append(out, like)
				}
			}
		}
	}
	return out
}

// SecretsIn are the names of the secrets that a text uses.
func SecretsIn(text string) (out []string) {
	for _, u := range valuesIn(text, 1, Use{}) {
		out = append(out, u.Secret)
	}
	return out
}

var accessLine = regexp.MustCompile(`^[\s{,]*(?:.*[{,]\s*)?["']?access["']?\s*:\s*["']?([a-z_][a-z0-9_]*)`)

// usesIn are the ones of a file of hosts, of tasks or of a module.
func usesIn(name string, hosts bool, text string) []Use {
	if hosts {
		return hostUses(name, text)
	}
	if filepath.Base(name) == "module.yaml" {
		return valuesIn(text, 1, Use{Kind: "module", Name: filepath.Base(filepath.Dir(name)), File: name})
	}
	tasks := tasksIn([]byte(text))
	var out []Use
	for _, u := range append(valuesIn(text, 1, Use{Kind: "task", File: name}), stepAccess(name, text)...) {
		for _, t := range tasks { // the last one that begins before
			if t.Line <= u.Line {
				u.Name = t.Name
			}
		}
		out = append(out, u)
	}
	return out
}

// stepAccess are the credentials that the step `host` links.
func stepAccess(file, text string) (out []Use) {
	var doc yaml.Node
	if yaml.Unmarshal([]byte(text), &doc) != nil {
		return nil
	}
	var walk func(n *yaml.Node)
	walk = func(n *yaml.Node) {
		for i, c := range n.Content {
			if n.Kind == yaml.MappingNode && i%2 == 1 && c.Kind == yaml.MappingNode && ModuleName(n.Content[i-1].Value) == "host" {
				if v := under(*c, "access"); varName.MatchString(v.Value) {
					out = append(out, Use{Secret: v.Value, Kind: "task", File: file, Line: v.Line, As: AsAccess})
				}
			}
			walk(c)
		}
	}
	walk(&doc)
	return out
}

func hostUses(file, text string) (out []Use) {
	var doc yaml.Node
	if yaml.Unmarshal([]byte(text), &doc) != nil || doc.Kind == 0 || doc.Content[0].Kind != yaml.MappingNode {
		like := Use{Kind: "hosts", File: file}
		out = valuesIn(text, 1, like)
		for i, l := range strings.Split(text, "\n") {
			if m := accessLine.FindStringSubmatch(l); m != nil {
				like.Secret, like.Line, like.As = m[1], i+1, AsAccess
				out = append(out, like)
			}
		}
		return out
	}
	var values func(n *yaml.Node, like Use)
	values = func(n *yaml.Node, like Use) {
		if n.Kind == yaml.ScalarNode {
			line := n.Line
			if n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
				line++
			}
			out = append(out, valuesIn(n.Value, line, like)...)
		}
		for _, c := range n.Content {
			values(c, like)
		}
	}
	level := func(n *yaml.Node, like Use) {
		if n.Kind == yaml.AliasNode {
			n = n.Alias
		}
		if v := under(*n, "access"); n.Kind == yaml.MappingNode && v.Kind == yaml.ScalarNode && v.Value != "" {
			one := like
			one.Secret, one.Line, one.As = v.Value, v.Line, AsAccess
			out = append(out, one)
		}
		values(n, like)
	}
	root := doc.Content[0]
	for i := 1; i < len(root.Content); i += 2 {
		k, v := root.Content[i-1].Value, root.Content[i]
		switch k {
		case "defaults":
			level(v, Use{Kind: k, File: file})
		case "vars":
			values(v, Use{Kind: k, File: file})
		case "hosts", "groups":
			for j := 1; j < len(v.Content); j += 2 {
				level(v.Content[j], Use{Kind: strings.TrimSuffix(k, "s"), Name: v.Content[j-1].Value, File: file})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Use) int { return a.Line - b.Line })
	return out
}
