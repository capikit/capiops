package project

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/data"
	"github.com/capikit/capiops/internal/proto"
	"go.yaml.in/yaml/v3"
)

// What decides which steps run, how many times and with what: if, if_changed,
// for and save_as.

// Loop is `for: person in people`: the name of each item, and where they come
// from. That is a variable, or a short list right there: `for: dir in [a, b]`.
type Loop struct {
	Name  string
	text  string // as written
	items *yaml.Node
}

func (l *Loop) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.MappingNode && len(n.Content) == 2 { // how it was before
		name := n.Content[0].Value
		return fmt.Errorf("write it as `for: %s in %ss`, with the list in `vars`, or as `for: %[1]s in [a, b]`", name, name)
	}
	m := loop.FindStringSubmatch(strings.TrimSpace(n.Value))
	if n.Kind != yaml.ScalarNode || m == nil {
		return errors.New("write a name and where its items come from, like `for: person in people` or `for: person in [ana, bia]`")
	}
	l.Name, l.text = m[1], strings.TrimSpace(n.Value)
	if err := CheckVar(l.Name); err != nil {
		return err
	}
	switch from := m[2]; {
	case strings.HasPrefix(from, "["):
		var doc yaml.Node
		if err := yaml.Unmarshal([]byte(from), &doc); err != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.SequenceNode {
			return fmt.Errorf("%s is not a list, like [a, b]", from)
		}
		l.items = doc.Content[0]
	case reference.MatchString(from):
		return fmt.Errorf("after `in` goes only the name of the variable: `for: %s in %s`", l.Name, strings.TrimSpace(strings.Trim(from, "${} ")))
	case !source.MatchString(from):
		if _, err := parseRef(from); err == nil || strings.Contains(from, "|") {
			l.items = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "${{ " + from + " }}"}
			return err
		}
		return fmt.Errorf("%q is not the name of a variable. To write the items here, use [ ]: `for: %s in [a, b]`", from, l.Name)
	default:
		l.items = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "${{ " + from + " }}"}
	}
	return nil
}

var (
	loop   = regexp.MustCompile(`(?s)^(\S+)\s+in\s+(.+)$`)
	source = regexp.MustCompile(`^[a-z0-9_]+(\.[A-Za-z0-9_-]+)*$`)
)

// lateError is about a value that a step of this run still has to save. Who
// needs it is built in the middle of the run.
type lateError struct {
	name string
	file bool // made by a step before it, on this computer
}

func (e lateError) Error() string {
	return fmt.Sprintf("${{ %s }} is only known during the run", e.name)
}

func (e lateError) short() string {
	if e.file {
		return e.name
	}
	return "${{ " + e.name + " }}"
}

func isLate(err error) (lateError, bool) {
	var late lateError
	return late, errors.As(err, &late)
}

// first keeps the most useful error: one that waiting would not solve.
func first(a, b error) error {
	if _, late := isLate(a); a == nil || late && b != nil {
		return b
	}
	return a
}

// own is a copy whose names can change without touching the original.
func (sc scope) own() scope {
	sc.vars, sc.final, sc.quiet = maps.Clone(sc.vars), maps.Clone(sc.final), maps.Clone(sc.quiet)
	sc.saved, sc.remote = maps.Clone(sc.saved), maps.Clone(sc.remote)
	return sc
}

// alone is the same place with only these variables, and what is of the host.
func (sc scope) alone(vars ...Vars) scope {
	sc.vars, sc.saved = join(vars...), readings()
	sc.final, sc.quiet, sc.remote = map[string]bool{}, map[string]bool{}, map[string]bool{}
	return sc
}

func (sc scope) forget(name string) {
	for _, m := range []map[string]bool{sc.final, sc.quiet, sc.remote} {
		delete(m, name)
	}
	delete(sc.vars, name)
	delete(sc.saved, name)
}

// free says whether a new name can be used. In a called task it hides the one
// from outside, because its author cannot know the variables of who uses it.
func (sc scope) free(name string) error {
	if err := CheckName(name); err != nil {
		return err
	}
	if len(sc.inside) == 1 && sc.has(name) {
		return fmt.Errorf("there is already a variable named %s: choose another name", name)
	}
	return nil
}

// tracked expands a text and says whether some of it came from the host.
func (sc scope) tracked(text string) (out string, remote bool, err error) {
	*sc.touched = false
	out, err = sc.expand(text)
	return out, *sc.touched, err
}

// local expands the name of a file of this computer. A host cannot choose it:
// it would be able to read what is not for it.
func (sc scope) local(text *string) error {
	v, remote, err := sc.tracked(*text)
	if _, late := isLate(err); late || remote {
		return errors.New("a value saved from a host cannot choose a file of this computer")
	}
	*text = v
	return err
}

// secretive says whether a text has a secret, by itself or by a variable.
func (sc scope) secretive(text string) bool {
	for _, name := range uses(text) {
		if base, _ := sc.base(name); strings.HasPrefix(name, "vault.") || base != "" && sc.hidden(base) {
			return true
		}
	}
	return false
}

// foresee looks at every variable of a step that has to wait, so that what is
// wrong or locked is known before the run.
func (sc scope) foresee(s Step) error {
	text := s.Name + "\n" + textsOf(&s.Args)
	for _, m := range reference.FindAllStringSubmatch(text, -1) {
		if word, _, _ := strings.Cut(m[1], " "); m[1] != "" && !slices.Contains(blockWords, word) {
			r, err := parseRef(m[1])
			if err == nil {
				err = sc.declared(r)
			}
			if err != nil {
				return err
			}
		}
	}
	for _, name := range uses(text) {
		if s.For != nil && root(name) == s.For.Name {
			continue
		}
		if _, err := sc.expand("${{ " + name + " }}"); err != nil && !data.Lacks(err) {
			var field fieldError // seen above, with its functions
			if _, late := isLate(err); !late && !errors.As(err, &field) {
				return err
			}
		}
	}
	return nil
}

func root(name string) string { name, _, _ = strings.Cut(name, "."); return name }

// items of a loop, each with its variables.
func (sc scope) items(l *Loop) ([]item, error) {
	n := l.items
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	switch n.Kind {
	case yaml.ScalarNode: // a text, with one item in each line
		if n.Tag == "!!null" {
			return nil, nil
		}
		text, remote, err := sc.tracked(n.Value)
		if err != nil {
			return nil, err
		}
		if all, ok := data.Parse(text); ok {
			return itemsOf(l.Name, all, sc.secretive(n.Value), remote)
		}
		var out []item
		for line := range strings.Lines(text) {
			if line = strings.TrimSpace(line); line != "" {
				out = append(out, item{{l.Name, line, sc.secretive(n.Value), remote}})
			}
		}
		return out, nil
	case yaml.SequenceNode:
	default:
		return nil, fmt.Errorf("`for` needs a list, like `for: %s in [a, b]`", l.Name)
	}
	out := make([]item, 0, len(n.Content))
	for _, c := range n.Content {
		if c.Kind == yaml.AliasNode {
			c = c.Alias
		}
		if (c.Kind == yaml.MappingNode) != (len(out) > 0 && strings.Contains(out[0][0].name, ".")) && len(out) > 0 {
			return nil, errors.New("the items of `for` must be all simple values or all with fields")
		}
		var it item
		add := func(name string, v *yaml.Node) error {
			if v.Kind == yaml.AliasNode {
				v = v.Alias
			}
			text, remote := "", false
			if v.Kind != yaml.ScalarNode {
				*sc.touched = false
				all, err := tree(v, sc.whole)
				if err != nil {
					return err
				}
				it = append(it, field{name, data.Text(all), sc.secretive(textsOf(v)), *sc.touched})
				return nil
			}
			if v.Tag != "!!null" {
				var err error
				if text, remote, err = sc.tracked(v.Value); err != nil {
					return err
				}
			}
			it = append(it, field{name, text, sc.secretive(v.Value), remote})
			return nil
		}
		if c.Kind != yaml.MappingNode {
			if err := add(l.Name, c); err != nil {
				return nil, err
			}
		}
		for i := 0; c.Kind == yaml.MappingNode && i < len(c.Content); i += 2 {
			if err := CheckVar(c.Content[i].Value); err != nil {
				return nil, err
			}
			if err := add(l.Name+"."+c.Content[i].Value, c.Content[i+1]); err != nil {
				return nil, err
			}
		}
		if len(it) == 0 {
			return nil, errors.New("an item of `for` is empty")
		}
		out = append(out, it)
	}
	return out, nil
}

// item has one field, with the name of the loop, or some, like person.key.
type item []field

type field struct {
	name, value    string
	secret, remote bool
}

// with has the variables of one item, too.
func (sc scope) with(l *Loop, it item) scope {
	in := sc.own()
	in.forget(l.Name)
	for _, f := range it {
		in.vars[f.name], in.final[f.name] = f.value, true
		in.quiet[f.name], in.remote[f.name] = f.secret, f.remote
	}
	return in
}

// turns makes one step for each item. if is asked again in each one.
func (b *builder) turns(s Step, sc scope) (proto.Step, error) {
	out := proto.Step{Name: cmp.Or(s.Name, s.For.Name), Module: s.Module}
	if err := sc.free(s.For.Name); err != nil {
		return out, err
	}
	items, err := sc.items(s.For)
	if err != nil {
		return out, err
	}
	out.Empty = len(items) == 0
	for i, it := range items {
		in := sc.with(s.For, it)
		in.label = labelOf(it, i+1)
		one := s
		one.For, one.IfChanged, one.item = nil, nil, true
		built, err := b.step(one, in)
		if err != nil {
			return out, err
		}
		built.Always = s.Always // one that fails does not stop the others
		out.Group = append(out.Group, built)
	}
	return out, nil
}

// chain joins the steps of a list by what if_changed says.
type chain struct {
	b     *builder
	path  string
	steps []Step
	at    []int // in the plan; -1 has a problem
	key   map[int]string
	last  map[int]int
}

func (c *chain) link(s Step, sc scope, out []proto.Step, next *proto.Step) error {
	for _, want := range s.IfChanged {
		found := false
		for i, before := range c.steps {
			if before.Name != want {
				continue
			}
			found = true
			at := c.at[i]
			if at < 0 {
				continue
			}
			if c.b.fixed[out[at].ID] {
				return fmt.Errorf("the step %q only looks (read_only), so it never changes anything", want)
			}
			next.IfChanged = append(next.IfChanged, out[at].ID)
			if c.key[at] == "" {
				key := sc.path + want
				if c.b.keys[key]++; c.b.keys[key] > 1 {
					key = fmt.Sprintf("%s#%d", key, c.b.keys[key])
				}
				c.key[at], out[at].Owes, out[at].Owed = key, key, c.b.owed[key]
			}
			c.last[at] = len(out)
		}
		if !found {
			return fmt.Errorf("if_changed: there is no step before this one with `name: %s`", want)
		}
	}
	next.Follows = strings.Join(s.IfChanged, " or ")
	return nil
}

// settle tells each last follower that nobody else waits for its step.
func (c *chain) settle(out []proto.Step) {
	for _, at := range slices.Sorted(maps.Keys(c.last)) {
		last := &out[c.last[at]]
		last.Settles = append(last.Settles, c.key[at])
	}
}

// Late builds a step that was waiting for a value, now that it is known. The
// answer may still have Waits, when --check could not know it.
func (b *Built) Late(id int, saved map[string]string) (proto.Step, error) {
	build, ok := b.builder.late[id]
	if !ok {
		return proto.Step{}, errors.New("that step is not waiting for anything")
	}
	maps.Copy(b.builder.values, saved)
	b.builder.turn = true
	out, err := build()
	if late, ok := isLate(err); ok {
		return proto.Step{Waits: late.name}, nil
	}
	if len(out.Group) > 0 {
		b.builder.grown = append(b.builder.grown, out)
	}
	return out, err
}

// Remember marks the steps that changed something in an earlier run that
// stopped before what depends on them.
func (b *Built) Remember(owed []string) {
	for _, key := range owed {
		b.builder.owed[key] = true
	}
	var mark func([]proto.Step)
	mark = func(steps []proto.Step) {
		for i := range steps {
			steps[i].Owed = b.builder.owed[steps[i].Owes]
			mark(steps[i].Group)
		}
	}
	mark(b.Plan.Steps)
}

var (
	quoted     = regexp.MustCompile(`'[^']*'`)
	shellUse   = regexp.MustCompile(`\$(?:([a-z_][A-Za-z0-9_]*)|\{([a-z_][A-Za-z0-9_]*)\})`)
	shellGiven = regexp.MustCompile(`(?:^|[^$\w])([a-z_][a-z0-9_]*)=|\b(?:for|read|local)(?:\s+-\w+)*((?:\s+[a-z_][a-z0-9_]*)+)`)
)

// shellNames are the variables of the shell that a script reads and does not
// create. Those in capitals are of the system.
func shellNames(script string) (out []string) {
	script = quoted.ReplaceAllString(script, "")
	given := shellGives(script)
	for _, m := range shellUse.FindAllStringSubmatch(script, -1) {
		if name := m[1] + m[2]; !given[name] && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// shellGives are the names that the script itself creates.
func shellGives(script string) map[string]bool {
	given := map[string]bool{"_": true}
	for _, m := range shellGiven.FindAllStringSubmatch(script, -1) {
		for _, name := range append(strings.Fields(m[2]), m[1]) {
			given[name] = true
		}
	}
	return given
}

// given is an option of a module of the project, which can be a list or a group.
func (sc scope) given(args yaml.Node, name, text string) (string, bool, error) {
	for i := 0; i+1 < len(args.Content); i += 2 {
		n := args.Content[i+1]
		if n.Kind == yaml.AliasNode {
			n = n.Alias
		}
		if args.Content[i].Value == name && n.Kind != yaml.ScalarNode {
			*sc.touched = false
			v, err := tree(n, sc.whole)
			return data.Text(v), *sc.touched, err
		}
	}
	return sc.tracked(text)
}
