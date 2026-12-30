package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/data"
	"go.yaml.in/yaml/v3"
)

// Variables that have others inside: site.name, release.assets.0.id.

// tree turns YAML into a value, and leaf says what each text is. A number stays
// as it was written: the version 1.10 is not 1.1.
func tree(n *yaml.Node, leaf func(string) (any, error)) (any, error) {
	left := 100_000 // one alias inside another can be endless
	var walk func(n *yaml.Node, deep int) (any, error)
	walk = func(n *yaml.Node, deep int) (any, error) {
		if left--; left < 0 || deep > 100 {
			return nil, fmt.Errorf("line %d: there is too much inside this value", n.Line)
		}
		switch n.Kind {
		case yaml.AliasNode:
			return walk(n.Alias, deep+1)
		case yaml.MappingNode:
			out := map[string]any{}
			for i := 0; i < len(n.Content); i += 2 {
				k := n.Content[i]
				if k.Kind != yaml.ScalarNode || k.Tag == "!!merge" {
					return nil, fmt.Errorf("line %d: a name here must be a simple text", k.Line)
				}
				if _, twice := out[k.Value]; twice {
					return nil, fmt.Errorf("line %d: %q is there twice", k.Line, k.Value)
				}
				v, err := walk(n.Content[i+1], deep+1)
				if err != nil {
					return nil, err
				}
				out[k.Value] = v
			}
			return out, nil
		case yaml.SequenceNode:
			out := make([]any, 0, len(n.Content))
			for _, c := range n.Content {
				v, err := walk(c, deep+1)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			}
			return out, nil
		}
		switch n.Tag {
		case "!!null":
			return nil, nil
		case "!!bool":
			return strings.EqualFold(n.Value, "true"), nil
		case "!!int", "!!float":
			if json.Valid([]byte(n.Value)) {
				return json.Number(n.Value), nil
			}
		}
		return leaf(n.Value)
	}
	return walk(n, 0)
}

func asIs(text string) (any, error) { return text, nil }

// Value is one that can be a list or a group.
type Value string

func (v *Value) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		*v = Value(n.Value)
		return nil
	}
	all, err := tree(n, asIs)
	*v = Value(data.Text(all))
	return err
}

// alone is a text that is only one variable.
var alone = regexp.MustCompile(`^\s*\$\{\{\s*((?:` + inQuotes + `|[^{}"'])*?)\s*\}\}\s*$`)

// whole is expand for a place that takes lists and groups: a variable alone
// goes with everything it has inside.
func (sc scope) whole(text string) (any, error) {
	v, err := sc.expand(text)
	if m := alone.FindStringSubmatch(text); err == nil && m != nil && !strings.HasPrefix(m[1], "vault.") {
		if all, ok := data.Parse(v); ok {
			return all, nil
		}
	}
	return v, err
}

// base is the variable that has this one: release, for release.assets.0.id.
func (sc scope) base(name string) (base, path string) {
	for at := len(name); at > 0; at = strings.LastIndex(name[:at], ".") {
		if sc.has(name[:at]) {
			return name[:at], strings.TrimPrefix(name[at:], ".")
		}
	}
	return "", ""
}

func (sc scope) hidden(base string) bool {
	return sc.quiet[base] || !sc.final[base] && vaultReference.MatchString(sc.vars[base])
}

// value is a variable, or what is inside one, with its secrets open.
func (sc scope) value(name string) (string, error) {
	base, path := sc.base(name)
	if base == "" {
		for _, k := range slices.Sorted(maps.Keys(sc.vars)) {
			if name != "host" && strings.HasPrefix(k, name+".") {
				return "", fmt.Errorf("%s has fields: write one of them, like ${{ %s }}", name, k)
			}
		}
		return "", sc.unknown(name)
	}
	text := sc.vars[base]
	if place, ok := sc.saved[base]; ok {
		v, known := sc.values[place]
		if !known {
			return "", lateError{name: name}
		}
		text = v
		*sc.touched = true
	}
	if sc.remote[base] {
		*sc.touched = true
	}
	open := func(text string) (string, error) {
		if _, saved := sc.saved[base]; saved || sc.final[base] {
			return text, nil
		}
		return expandSecrets(text, sc.secret)
	}
	if path == "" {
		if _, ok := data.Parse(text); ok {
			return sc.inJSON(text, open)
		}
		return open(text)
	}
	all, ok := data.Parse(text)
	if !ok {
		if text == "" {
			return "", fmt.Errorf("${{ %s }}: %w", name, data.Empty(base))
		}
		return "", fmt.Errorf("${{ %s }}: %s", name, data.Has(base, nil))
	}
	v, err := data.Get(all, path)
	if err != nil {
		return "", fmt.Errorf("${{ %s }}: %w", name, err)
	}
	if s, ok := v.(string); ok {
		return open(s)
	}
	return sc.inJSON(data.Text(v), open)
}

// inJSON opens the secrets of a list or a group. One with quotes cannot break
// what is around it.
func (sc scope) inJSON(text string, open func(string) (string, error)) (string, error) {
	var bad error
	out := vaultReference.ReplaceAllStringFunc(text, func(m string) string {
		v, err := open(m)
		if err != nil && bad == nil {
			bad = err
		}
		if v == m {
			return m
		}
		quoted := data.JSON(v)
		return quoted[1 : len(quoted)-1]
	})
	return out, bad
}

// env is what a module of the project receives: its variables, but the ones with
// a secret, and the ones that do not fit.
func (sc scope) env() (Vars, error) {
	out := Vars{}
	for name := range sc.vars {
		if sc.hidden(name) {
			continue
		}
		v, err := sc.value(name)
		if err != nil {
			return nil, fmt.Errorf("variable %s: %w", name, err)
		}
		if len(v) <= data.MaxInShell {
			out[data.ShellName(name)] = v
		}
	}
	return out, nil
}

var errGroup = errors.New("`for` needs a list, and this is a group: write the name of the list inside it")

// itemsOf makes the items of a list that came from a variable.
func itemsOf(name string, all any, secret, remote bool) ([]item, error) {
	list, ok := all.([]any)
	if !ok {
		return nil, errGroup
	}
	out := make([]item, 0, len(list))
	for _, v := range list {
		out = append(out, item{{name, data.Text(v), secret, remote}})
	}
	return out, nil
}

// labelOf is a short name for an item, to tell one from the other.
func labelOf(it item, at int) string {
	v, ok := data.Parse(it[0].value)
	if !ok {
		return it[0].value
	}
	if in, ok := v.(map[string]any); ok {
		for _, key := range []string{"name", "id", "key"} {
			if s := data.Text(in[key]); s != "" && len(s) < 100 {
				return s
			}
		}
	}
	return fmt.Sprintf("item %d", at)
}
