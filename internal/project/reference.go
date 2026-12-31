package project

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/data"
	"go.yaml.in/yaml/v3"
)

// What goes inside ${{ }}: the name of a variable and, after a |, functions that
// change its value. It is a short closed list, and not a language: what is more
// than that is for the shell.

const inQuotes = `"(?:[^"\\\n]|\\.)*"|'(?:[^'\\\n]|\\.)*'`

// A variable is written ${{ name }}, which no shell uses, so that a script or a
// file with its own ${name} goes as it is. $${{ writes a plain ${{.
var (
	reference     = regexp.MustCompile(`\$\$\{\{|\$\{\{\s*((?:` + inQuotes + `|[^{}"'])*?)\s*\}\}|\$\{\{`)
	referenceName = regexp.MustCompile(`^[a-z_][a-z0-9_]*(\.[^\s{}.|]+)*$`)
	token         = regexp.MustCompile(`^(?:` + inQuotes + `|==|!=|<=|>=|[<>|(),]|(?:[^\s"'|(),=!<>])+)`)
)

var errReference = errors.New("inside ${{ }} goes the name of a variable, and maybe functions after it, like ${{ ports | join(\", \") }}; for a plain ${{ write $${{")

// ref is a variable and what is done with it.
type ref struct {
	name  string
	calls []data.Call
}

// tokens divides what is inside ${{ }}.
func tokens(in string) (out []string, err error) {
	for in = strings.TrimSpace(in); in != ""; in = strings.TrimSpace(in) {
		t := token.FindString(in)
		if t == "" {
			return nil, fmt.Errorf("%q cannot be here", in[:1])
		}
		out, in = append(out, t), in[len(t):]
	}
	return out, nil
}

func isText(t string) bool { return t != "" && (t[0] == '"' || t[0] == '\'') }

var escapes = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\t`, "\t", `\"`, `"`, `\'`, `'`)

// parseRef reads name | function("a", 1) | other.
func parseRef(in string) (ref, error) {
	if referenceName.MatchString(in) {
		return ref{name: in}, nil
	}
	if word, _, _ := strings.Cut(in, " "); slices.Contains(blockWords, word) {
		return ref{}, fmt.Errorf("${{ %s }} is only for the text of a file: `content` of file, or a file of copy with `vars: true`. In a step, use `%s:`, and in a script, the %[2]s of the shell", in, map[bool]string{true: "for", false: "if"}[word == "for"])
	}
	all, err := tokens(in)
	if err != nil {
		return ref{}, fmt.Errorf("${{ %s }}: %w", in, err)
	}
	r, rest, err := takeRef(all)
	if err != nil {
		return ref{}, err
	}
	if len(rest) > 0 {
		return ref{}, errReference
	}
	return r, nil
}

// takeRef reads one from the start, and gives what comes after it.
func takeRef(all []string) (r ref, rest []string, err error) {
	if len(all) == 0 || !referenceName.MatchString(all[0]) {
		return r, nil, errReference
	}
	r.name, all = all[0], all[1:]
	for len(all) > 0 && all[0] == "|" {
		if len(all) == 1 {
			return r, nil, errors.New("after | goes the name of a function, like ${{ ports | join(\", \") }}")
		}
		c := data.Call{Name: all[1]}
		all = all[2:]
		if len(all) > 0 && all[0] == "(" {
			end := slices.Index(all, ")")
			if end < 0 {
				return r, nil, fmt.Errorf("%s( has no ) at its end", c.Name)
			}
			for i, a := range all[1:end] {
				if i%2 == 1 {
					if a != "," {
						return r, nil, fmt.Errorf("what is given to %s goes with a comma in the middle", c.Name)
					}
					continue
				}
				if _, number := data.Number(a); !number && !isText(a) {
					return r, nil, fmt.Errorf("what is given to %s goes in quotes, like %[1]s(\"%[2]s\")", c.Name, a)
				}
				if isText(a) {
					a = escapes.Replace(a[1 : len(a)-1])
				}
				c.Args = append(c.Args, a)
			}
			all = all[end+1:]
		}
		if err := c.Check(); err != nil {
			return r, nil, err
		}
		r.calls = append(r.calls, c)
	}
	return r, all, nil
}

func (r ref) secret() (string, bool) { return strings.CutPrefix(r.name, "vault.") }

// open gives the value of a reference. With gaps, what a group does not have is
// empty, and not a mistake.
func (sc scope) open(r ref, gaps bool) (string, error) {
	if err := sc.canCall(r); err != nil {
		return "", err
	}
	if s, ok := r.secret(); ok {
		return sc.secret.Get(s)
	}
	v, err := sc.value(r.name)
	if _, late := isLate(err); late && !gaps {
		err = cmp.Or(sc.declared(r), err)
	}
	if data.Lacks(err) && (gaps || len(r.calls) > 0 && r.calls[0].Name == "default") {
		v, err = "", nil
	}
	if err != nil || len(r.calls) == 0 {
		return v, err
	}
	if v, err = data.Apply(v, r.calls); err != nil {
		return "", fmt.Errorf("${{ %s }}: %w", r.name, err)
	}
	return v, nil
}

// canCall refuses a function on a password: changed, it would not be known as
// one, and could be seen in what a step says.
func (sc scope) canCall(r ref) error {
	if len(r.calls) == 0 {
		return nil
	}
	_, secret := r.secret()
	if base, _ := sc.base(r.name); secret || base != "" && sc.hidden(base) {
		return fmt.Errorf("${{ %s }} has a password, which can only be used as it is, without functions", r.name)
	}
	return nil
}

// uses are the variables that a text reads. The ones that its own loops create
// are not there.
func uses(text string) []string {
	var out []string
	mine := map[string]bool{}
	for _, m := range reference.FindAllStringSubmatch(text, -1) {
		if referenceName.MatchString(m[1]) && !slices.Contains(blockWords, m[1]) {
			out = append(out, m[1])
			continue
		}
		in := m[1]
		if l := loopOf(in); l != nil {
			mine[l.Name] = true
			if l.items.Kind == yaml.ScalarNode {
				out = append(out, uses(l.items.Value)...)
			}
			continue
		}
		all, _ := tokens(in)
		for i, t := range all {
			if i > 0 && all[i-1] == "|" || slices.Contains(words, t) {
				continue
			}
			if referenceName.MatchString(t) {
				out = append(out, t)
			}
		}
	}
	return slices.DeleteFunc(out, func(name string) bool { return mine[root(name)] })
}

// textsOf are all the values of some YAML, as they are, without its quotes.
func textsOf(n *yaml.Node) string {
	if n.Kind == yaml.ScalarNode {
		return n.Value + "\n"
	}
	var out strings.Builder
	for _, c := range n.Content {
		out.WriteString(textsOf(c))
	}
	return out.String()
}
