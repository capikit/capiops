package project

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/data"
	"go.yaml.in/yaml/v3"
)

// The text of a file can repeat and choose a part of it:
//
//	${{ for s in servers }} … ${{ end }}
//	${{ if s.port > 80 and s.on }} … ${{ else }} … ${{ end }}
//
// It is made here, before it is sent.

var (
	blockWords = []string{"for", "if", "else", "end"}
	compares   = []string{"==", "!=", "<", ">", "<=", ">=", "in"}
	words      = append([]string{"and", "or", "not", "in", "true", "false"}, blockWords...)
)

// piece is some plain text, a value, a loop or a choice.
type piece struct {
	line  int
	plain string
	ref   *ref
	loop  *Loop
	ways  []way
	body  []piece // of the loop
}

// way is one side of a choice. The one of else has no test.
type way struct {
	test test
	body []piece
}

type test func(sc scope) (bool, error)

func loopOf(in string) *Loop {
	from, ok := strings.CutPrefix(in, "for ")
	if !ok {
		return nil
	}
	l := &Loop{}
	if l.UnmarshalYAML(&yaml.Node{Kind: yaml.ScalarNode, Value: from}) != nil {
		return nil
	}
	return l
}

type textParser struct {
	text  string
	marks [][]int
	next  int // the mark
	at    int // in the text
}

// line is 0 when there is only one.
func (p *textParser) line(at int) int {
	if !strings.Contains(strings.TrimSuffix(p.text, "\n"), "\n") {
		return 0
	}
	return strings.Count(p.text[:at], "\n") + 1
}

func atLine(line int, err error) error {
	if line == 0 {
		return err
	}
	return fmt.Errorf("line %d of the text: %w", line, err)
}

// pieces reads until the end of the text or, inside a block, until the word that
// ends this part of it.
func (p *textParser) pieces(inside bool) (out []piece, stop string, err error) {
	for p.next < len(p.marks) {
		m := p.marks[p.next]
		p.next++
		from, to := m[0], m[1]
		in := ""
		if m[2] >= 0 {
			in = strings.Join(strings.Fields(p.text[m[2]:m[3]]), " ")
			if strings.ContainsAny(in, `"'`) {
				in = p.text[m[2]:m[3]]
			}
		}
		line := p.line(from)
		word, rest, _ := strings.Cut(in, " ")
		block := slices.Contains(blockWords, word)
		if block { // alone in its line, it takes the whole line with it
			start := strings.LastIndexByte(p.text[:from], '\n') + 1
			end := len(p.text)
			if i := strings.IndexByte(p.text[to:], '\n'); i >= 0 {
				end = to + i + 1
			}
			if start >= p.at && strings.TrimSpace(p.text[start:from]) == "" && strings.TrimSpace(p.text[to:end]) == "" {
				from, to = start, end
			}
		}
		if from > p.at {
			out = append(out, piece{plain: p.text[p.at:from]})
		}
		p.at = to
		switch {
		case p.text[m[0]:m[1]] == "$${{":
			out = append(out, piece{plain: "${{"})
		case word == "end" && rest == "" || word == "else":
			if !inside {
				return nil, "", atLine(line, fmt.Errorf("${{ %s }} without a for or an if before it", in))
			}
			return out, in, nil
		case word == "for":
			one := piece{line: line, loop: &Loop{}}
			if err := one.loop.UnmarshalYAML(&yaml.Node{Kind: yaml.ScalarNode, Value: rest}); err != nil {
				return nil, "", atLine(line, err)
			}
			var ended string
			if one.body, ended, err = p.pieces(true); err != nil {
				return nil, "", err
			}
			if ended != "end" {
				return nil, "", atLine(line, notClosed("for", ended))
			}
			out = append(out, one)
		case word == "if":
			one := piece{line: line}
			for rest != "" {
				t, err := parseTest(rest)
				if err != nil {
					return nil, "", atLine(line, err)
				}
				body, ended, err := p.pieces(true)
				if err != nil {
					return nil, "", err
				}
				one.ways = append(one.ways, way{t, body})
				if again, ok := strings.CutPrefix(ended, "else if "); ok {
					rest = again
					continue
				}
				if ended == "else" {
					if body, ended, err = p.pieces(true); err != nil {
						return nil, "", err
					}
					one.ways = append(one.ways, way{nil, body})
				}
				if ended != "end" {
					return nil, "", atLine(line, notClosed("if", ended))
				}
				break
			}
			if len(one.ways) == 0 {
				return nil, "", atLine(line, errors.New("${{ if }} needs a condition, like ${{ if port > 80 }}"))
			}
			out = append(out, one)
		default:
			r, err := parseRef(in)
			if err != nil {
				return nil, "", atLine(line, err)
			}
			out = append(out, piece{line: line, ref: &r})
		}
	}
	if p.at < len(p.text) {
		out = append(out, piece{plain: p.text[p.at:]})
		p.at = len(p.text)
	}
	return out, "", nil
}

func notClosed(what, ended string) error {
	if ended == "" {
		return fmt.Errorf("this %s has no ${{ end }}", what)
	}
	return fmt.Errorf("this %s cannot have ${{ %s }} here", what, ended)
}

// parseTest reads a condition: `or` divides it first, and then `and`. There are
// no parentheses.
func parseTest(in string) (test, error) {
	all, err := tokens(in)
	if err != nil {
		return nil, fmt.Errorf("if: %w", err)
	}
	either := func(sep string, all []string, one func([]string) (test, error), stop bool) (test, error) {
		var tests []test
		for {
			i := slices.Index(all, sep)
			part := all
			if i >= 0 {
				part = all[:i]
			}
			t, err := one(part)
			if err != nil {
				return nil, err
			}
			if tests = append(tests, t); i < 0 {
				break
			}
			all = all[i+1:]
		}
		return func(sc scope) (bool, error) {
			for _, t := range tests {
				if yes, err := t(sc); err != nil || yes == stop {
					return yes, err
				}
			}
			return !stop, nil
		}, nil
	}
	return either("or", all, func(part []string) (test, error) {
		return either("and", part, parseCompare, false)
	}, true)
}

func parseCompare(all []string) (test, error) {
	if len(all) == 0 {
		return nil, errors.New("if: something is missing beside `and`, `or` or `not`")
	}
	if all[0] == "not" {
		t, err := parseCompare(all[1:])
		return func(sc scope) (bool, error) {
			yes, err := t(sc)
			return !yes && err == nil, err
		}, err
	}
	left, rest, err := takeValue(all)
	if err != nil {
		return nil, err
	}
	if len(rest) == 0 {
		return func(sc scope) (bool, error) {
			v, err := left(sc)
			return truth(v), err
		}, nil
	}
	how := rest[0]
	if !slices.Contains(compares, how) {
		return nil, fmt.Errorf("if: %q cannot be here. Compare with %s, and join with and, or, not", how, strings.Join(compares, ", "))
	}
	right, rest, err := takeValue(rest[1:])
	if err != nil {
		return nil, err
	}
	if len(rest) > 0 {
		return nil, fmt.Errorf("if: %q cannot be here: join two comparisons with `and` or `or`", rest[0])
	}
	return func(sc scope) (bool, error) {
		a, err := left(sc)
		if err != nil {
			return false, err
		}
		b, err := right(sc)
		if err != nil {
			return false, err
		}
		return compare(a, how, b)
	}, nil
}

// truth is of a value alone: empty and false are a no.
func truth(v string) bool { return v != "" && v != "false" && v != "[]" && v != "{}" }

func compare(a, how, b string) (bool, error) {
	switch how {
	case "==":
		return a == b, nil
	case "!=":
		return a != b, nil
	case "in":
		all, ok := data.Parse(b)
		if !ok {
			return strings.Contains(b, a), nil
		}
		switch all := all.(type) {
		case []any:
			return slices.ContainsFunc(all, func(v any) bool { return data.Text(v) == a }), nil
		case map[string]any:
			_, has := all[a]
			return has, nil
		}
	}
	x, one := data.Number(a)
	y, two := data.Number(b)
	if !one || !two {
		return false, fmt.Errorf("if: %s compares numbers, and one of the two is not a number", how)
	}
	return how == "<" && x < y || how == ">" && x > y || how == "<=" && x <= y || how == ">=" && x >= y, nil
}

type valueOf func(sc scope) (string, error)

// takeValue reads one side of a comparison.
func takeValue(all []string) (valueOf, []string, error) {
	if len(all) == 0 {
		return nil, nil, errors.New("if: something is missing at the end of the condition")
	}
	fixed := func(v string) (valueOf, []string, error) {
		return func(scope) (string, error) { return v, nil }, all[1:], nil
	}
	t := all[0]
	if _, number := data.Number(t); number || t == "true" || t == "false" {
		return fixed(t)
	}
	if isText(t) {
		return fixed(escapes.Replace(t[1 : len(t)-1]))
	}
	if t == "(" {
		return nil, nil, errors.New("if: there are no parentheses here. Put one if inside another")
	}
	r, rest, err := takeRef(all)
	if err != nil {
		return nil, nil, fmt.Errorf("if: %w", err)
	}
	return func(sc scope) (string, error) {
		if base, _ := sc.base(r.name); base == "" && !strings.Contains(r.name, ".") {
			return "", fmt.Errorf("%w. If it is a text and not a variable, put quotes around it: \"%s\"", sc.unknown(r.name), r.name)
		}
		return sc.open(r, true)
	}, rest, nil
}

// No text needs more than this, and one loop inside another can be endless.
const (
	maxTurns = 100_000
	maxText  = 10 << 20
)

// text is expand for what a file has inside, with its loops and conditions.
func (sc scope) text(text string) (string, error) {
	if m := shellVault.FindStringSubmatch(text); m != nil {
		return "", wrongBraces("vault." + m[1])
	}
	p := &textParser{text: text, marks: reference.FindAllStringSubmatchIndex(text, -1)}
	all, _, err := p.pieces(false)
	if err != nil {
		return "", err
	}
	w := &textWriter{}
	w.write(sc, all)
	if _, late := isLate(w.bad); w.bad != nil && !late {
		return "", w.bad
	}
	// Also what is in a part that is left out this time.
	for _, name := range uses(text) {
		if base, _ := sc.base(name); base == "" && !strings.HasPrefix(name, "vault.") {
			if _, err := sc.value(name); err != nil {
				return "", err
			}
		}
	}
	return w.out.String(), w.bad
}

type textWriter struct {
	out   strings.Builder
	turns int
	bad   error
}

func (w *textWriter) write(sc scope, all []piece) {
	fail := func(line int, err error) {
		if err != nil {
			w.bad = first(w.bad, atLine(line, err))
		}
	}
	for _, p := range all {
		if w.turns > maxTurns || w.out.Len() > maxText {
			w.bad = errors.New("the text is too big: it can have up to 10 MB, and its loops up to 100,000 turns")
			return
		}
		switch {
		case p.ref != nil:
			v, err := sc.open(*p.ref, false)
			fail(p.line, err)
			w.out.WriteString(v)
		case p.loop != nil:
			if err := sc.free(p.loop.Name); err != nil {
				fail(p.line, err)
				continue
			}
			items, err := sc.items(p.loop)
			if err != nil {
				fail(p.line, err)
				continue
			}
			for _, it := range items {
				w.turns++
				if w.turns > maxTurns {
					break
				}
				w.write(sc.with(p.loop, it), p.body)
			}
		case p.ways != nil:
			for _, one := range p.ways {
				yes, err := true, error(nil)
				if one.test != nil {
					yes, err = one.test(sc)
				}
				fail(p.line, err)
				if err != nil {
					break
				}
				if yes {
					w.write(sc, one.body)
					break
				}
			}
		default:
			w.out.WriteString(p.plain)
		}
	}
}
