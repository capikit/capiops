package project

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/data"
	"github.com/capikit/capiops/internal/proto"
	"mvdan.cc/sh/v3/syntax"
)

// In a script, ${{ name }} is of capiops and $name is of the shell. The value
// is never written in the script, where a piece of it could become a command:
// it goes in a variable of the shell, with the quotes that each place needs.

// shellText is a script ready for the shell.
type shellText struct {
	text   string
	env    Vars
	fields []proto.Field // the ones that only the host knows
}

var (
	placeMark   = regexp.MustCompile(`__capiops_(\d+)__`)
	wholeNumber = regexp.MustCompile(`^-?\d+$`)
)

const escapedMark = "__capiops_escaped__"

// script prepares a text whose variables get names with this prefix, because
// the test and the commands of a step share the same environment.
func (sc scope) script(text, prefix string) (shellText, error) {
	out := shellText{text: text, env: Vars{}}
	if m := shellVault.FindStringSubmatch(text); m != nil {
		return out, wrongBraces("vault." + m[1])
	}
	for _, name := range shellNames(text) {
		if k := sc.meant(name); k != "" {
			return out, fmt.Errorf("$%s is of the shell: for the variable of capiops, write ${{ %s }}", name, k)
		}
	}
	if !strings.Contains(text, "${{") {
		return out, nil
	}

	var refs, whole []string // the name of each place, and how it was written
	read := map[string]ref{}
	var bad error
	marked := reference.ReplaceAllStringFunc(text, func(m string) string {
		if m == "$${{" {
			return escapedMark
		}
		in := reference.FindStringSubmatch(m)[1]
		r, err := parseRef(in)
		if err != nil {
			bad = cmp.Or(bad, err)
			return ""
		}
		refs, whole, read[in] = append(refs, in), append(whole, m), r
		return fmt.Sprintf("__capiops_%d__", len(refs)-1)
	})
	if bad != nil {
		return out, bad
	}
	places, err := placesOf(marked, len(refs))
	if err != nil {
		return out, err
	}

	names := map[string]string{} // of the shell, by ours
	number := map[string]bool{}
	for i, ref := range refs {
		if places[i].how == inComment {
			continue
		}
		if names[ref] == "" {
			names[ref] = prefix + strconv.Itoa(len(names)+1)
		}
		number[ref] = number[ref] || places[i].number
	}
	for ref, name := range names {
		if err := sc.fillIn(&out, read[ref], name, number[ref]); err != nil {
			return out, err
		}
	}
	slices.SortFunc(out.fields, func(a, b proto.Field) int { return strings.Compare(a.Name, b.Name) })
	out.text = placeMark.ReplaceAllStringFunc(marked, func(m string) string {
		i, _ := strconv.Atoi(placeMark.FindStringSubmatch(m)[1])
		value := "${" + names[refs[i]] + "}"
		switch places[i].how {
		case inComment:
			return whole[i]
		case loose:
			return `"` + value + `"`
		case inSingle:
			return `'"` + value + `"'`
		case inDollarSingle:
			return `'"` + value + `"$'`
		}
		return value
	})
	out.text = strings.ReplaceAll(out.text, escapedMark, "${{")
	return out, nil
}

// fillIn finds the value now, or says where the host has it.
func (sc scope) fillIn(out *shellText, r ref, name string, number bool) error {
	if base, path := sc.base(r.name); sc.saved[base] != "" {
		if err := sc.declared(r); err != nil {
			return err
		}
		out.fields = append(out.fields, proto.Field{Name: name, From: base, Place: sc.saved[base], Path: path, Calls: r.calls, Number: number})
		return nil
	}
	v, err := sc.open(r, false)
	if err != nil {
		return err
	}
	if len(v) > data.MaxInShell {
		return data.TooBig(r.name, v)
	}
	if number && !wholeNumber.MatchString(v) {
		return data.NotNumber(r.name)
	}
	out.env[name] = v
	return nil
}

// meant is our variable that someone probably wanted with $name.
func (sc scope) meant(name string) string {
	switch {
	case sc.has(name):
		return name
	case sc.has(ofSaved + name):
		return ofSaved + name
	case name == "host":
		return ofHost + "name"
	}
	for _, all := range []map[string]string{sc.vars, sc.saved} {
		for k := range all {
			if strings.Contains(k, ".") && data.ShellName(k) == name {
				return k
			}
		}
	}
	return ""
}

type how int

const (
	nowhere how = iota
	loose
	inDouble
	inSingle
	inDollarSingle
	inComment
)

type placeInScript struct {
	how    how
	number bool // the shell calculates with it, and there even a name can run a command
}

// placesOf reads the script to know what is around each mark.
func placesOf(marked string, n int) ([]placeInScript, error) {
	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash), syntax.KeepComments(true)).Parse(strings.NewReader(marked), "")
	if err != nil {
		var said syntax.ParseError
		if errors.As(err, &said) {
			return nil, fmt.Errorf("the script has a mistake in its line %d: %s", said.Pos.Line(), said.Text)
		}
		return nil, fmt.Errorf("the script has a mistake: %w", err)
	}
	places := make([]placeInScript, n)
	set := func(node syntax.Node, p placeInScript) {
		from, to := int(node.Pos().Offset()), int(node.End().Offset())
		for _, m := range placeMark.FindAllStringSubmatch(marked[min(from, len(marked)):min(to, len(marked))], -1) {
			if i, _ := strconv.Atoi(m[1]); i < n && places[i].how == nowhere {
				places[i] = p
			}
		}
	}
	heredoc := map[syntax.Node]bool{} // true when its mark has quotes
	var around []syntax.Node
	var wrong error
	syntax.Walk(file, func(node syntax.Node) bool {
		if node == nil {
			around = around[:len(around)-1]
			return true
		}
		switch node := node.(type) {
		case *syntax.Comment:
			set(node, placeInScript{how: inComment})
		case *syntax.Redirect:
			if node.Hdoc != nil {
				heredoc[node.Hdoc] = strings.ContainsAny(marked[node.Word.Pos().Offset():node.Word.End().Offset()], `'"\`)
			}
		case *syntax.SglQuoted:
			p := context(around, heredoc)
			switch {
			case p.how == inDouble: // stays unknown
			case node.Dollar:
				set(node, placeInScript{how: inDollarSingle, number: p.number})
			default:
				set(node, placeInScript{how: inSingle, number: p.number})
			}
		case *syntax.Lit:
			switch around[len(around)-1].(type) {
			case *syntax.Word, *syntax.DblQuoted:
				p := context(around, heredoc)
				if p.how == nowhere && placeMark.MatchString(node.Value) {
					wrong = errors.New("the text of << has quotes in its mark, like <<'EOF', so the shell replaces nothing in it: take out the quotes, or use the module copy")
				}
				set(node, p)
			}
		}
		around = append(around, node)
		return true
	})
	if wrong != nil {
		return nil, wrong
	}
	for _, p := range places {
		if p.how == nowhere {
			return nil, errors.New("in a script, ${{ }} is a value: it cannot be the name of something of the shell")
		}
	}
	return places, nil
}

// context is what is around a piece of text, from the inside out.
func context(around []syntax.Node, heredoc map[syntax.Node]bool) placeInScript {
	p := placeInScript{how: loose}
	decided := false
	decide := func(h how) {
		if !decided {
			p.how, decided = h, true
		}
	}
	for i, node := range slices.Backward(around) {
		if i+1 < len(around) && position(node, around[i+1]) {
			decide(inDouble)
			p.number = true
		}
		if quoted, ok := heredoc[node]; ok {
			if quoted {
				return placeInScript{}
			}
			decide(inDouble)
			return p
		}
		switch node := node.(type) {
		case *syntax.DblQuoted:
			decide(inDouble)
		case *syntax.ArithmExp, *syntax.ArithmCmd, *syntax.BinaryArithm, *syntax.UnaryArithm, *syntax.ParenArithm, *syntax.LetClause, *syntax.CStyleLoop:
			decide(inDouble) // quotes are not of the calculation
			p.number = true
		case *syntax.BinaryTest:
			switch node.Op {
			case syntax.TsEql, syntax.TsNeq, syntax.TsLeq, syntax.TsGeq, syntax.TsLss, syntax.TsGtr:
				p.number = true
			}
		case *syntax.CmdSubst, *syntax.ProcSubst, *syntax.Stmt:
			return p
		}
	}
	return p
}

// position says whether something is the place in a list, like the 1 of ${a[1]}.
func position(node, inside syntax.Node) bool {
	switch node := node.(type) {
	case *syntax.ParamExp:
		return node.Index == inside || node.Slice != nil && (node.Slice.Offset == inside || node.Slice.Length == inside)
	case *syntax.Assign:
		return node.Index == inside
	case *syntax.ArrayElem:
		return node.Index == inside
	}
	return false
}
