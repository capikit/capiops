// Package lang is what an editor needs to help with the files of a project:
// what can be written in a place, what a name is and where it comes from.
package lang

import (
	"regexp"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/project"
)

// place is where the cursor is. It is found by the indentation, line by line,
// because while someone types the file is almost never valid YAML.
type place struct {
	path   []string // the keys around it; "-" is an item of a list
	key    string   // of the value being written, or ""
	typed  string   // what is written before the cursor
	script string   // the key of the block of text it is in, like run
	indent int      // where the key being written starts
	beside []string // the other keys of the same mapping
}

// token is a key or a "-" that starts in a column.
type token struct {
	col  int
	name string // "-" for a list
	text bool   // opens a block of text, with | or >
}

var (
	keyPattern   = regexp.MustCompile(`^("[^"]*"|'[^']*'|[^\s:#'"{}\[\],&*!|>%@` + "`" + `][^:#{}\[\],]*?)\s*:(\s+|$)`)
	blockPattern = regexp.MustCompile(`^[|>][+-]?\d?[+-]?\s*(#.*)?$`)
)

// tokens splits a line in what gives it structure and the rest, which starts
// in the column at.
func tokens(line string) (out []token, rest string, at int) {
	rest = line
	for {
		trimmed := strings.TrimLeft(rest, " ")
		at += len(rest) - len(trimmed)
		rest = trimmed
		if rest == "-" || strings.HasPrefix(rest, "- ") {
			out = append(out, token{col: at, name: "-"})
			rest = rest[1:]
			at++
			continue
		}
		m := keyPattern.FindStringSubmatch(rest)
		if m == nil {
			return out, rest, at
		}
		value := rest[len(m[0]):]
		out = append(out, token{col: at, name: strings.Trim(m[1], `"'`), text: blockPattern.MatchString(value)})
		return out, value, at + len(m[0])
	}
}

func blank(line string) bool {
	line = strings.TrimSpace(line)
	return line == "" || strings.HasPrefix(line, "#")
}

// another says whether a task starts here.
func another(line string) bool { return line == "-" || strings.HasPrefix(line, "- ") }

// find says where a column of a line is. ok is false inside a comment.
func find(lines []string, row, col int) (p place, ok bool) {
	before := lines[row][:col]
	own, rest, at := tokens(before)
	p.typed, p.indent = rest, at

	var chain []token
	limit := at
	if n := len(own); n > 0 {
		if last := own[n-1]; last.name != "-" {
			p.key, p.indent = last.name, last.col
			own = own[:n-1]
		}
		chain = own
		limit = p.indent
		if len(own) > 0 {
			limit = own[0].col
		}
	}
	list := len(own) > 0
	for r := row - 1; r >= 0 && (limit > 0 || list); r-- {
		if blank(lines[r]) {
			continue
		}
		above, _, _ := tokens(lines[r])
		for _, t := range slices.Backward(above) {
			// A list can start in the same column as its key.
			if t.col < limit || list && t.col == limit && t.name != "-" {
				chain = append([]token{t}, chain...)
				limit, list = t.col, t.name == "-"
			}
		}
		if len(above) == 0 {
			// Text, of a block or loose: nothing under it is structure.
			if n := len(lines[r]) - len(strings.TrimLeft(lines[r], " ")); n < limit {
				limit = n
			}
		}
	}
	for i, t := range chain {
		if t.text {
			// Everything deeper is text, even what looks like a key.
			p = place{script: t.name, path: names(chain[:i]), typed: before, indent: t.col}
			return p, true
		}
	}
	if strings.HasPrefix(strings.TrimSpace(before), "#") || strings.Contains(before, " #") {
		return p, false
	}
	p.path = names(chain)
	p.beside = beside(lines, row, p.indent)
	if p.key != "" || strings.HasPrefix(p.typed, "{") { // the item of a list can be { a: b }
		p.flow()
	}
	return p, true
}

func names(ts []token) []string {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, t.name)
	}
	return out
}

// beside has the keys of the mapping around, in the other lines.
func beside(lines []string, row, indent int) (out []string) {
	look := func(r int) (more bool) {
		if blank(lines[r]) {
			return true
		}
		ts, _, at := tokens(lines[r])
		if len(ts) == 0 {
			return at >= indent
		}
		for i, t := range ts {
			if t.col == indent && t.name != "-" {
				out = append(out, t.name)
				return i == 0 // the "-" before it starts the mapping
			}
		}
		return ts[0].col > indent
	}
	// After a "-" in its own line, a mapping starts here.
	ts, _, _ := tokens(lines[row])
	if !slices.ContainsFunc(ts, func(t token) bool { return t.name == "-" && t.col < indent }) {
		for r := row - 1; r >= 0 && look(r); r-- {
		}
	}
	for r := row + 1; r < len(lines); r++ {
		ts, _, _ := tokens(lines[r])
		if len(ts) > 0 && ts[0].col < indent || !look(r) {
			break
		}
	}
	return out
}

// flow goes into { a: b, c: [d] } written in the line of the key.
func (p *place) flow() {
	type level struct {
		list bool
		key  string
		seen []string
	}
	var stack []level
	start := 0
	s := p.typed
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch {
		case (c == '"' || c == '\'') && strings.TrimSpace(s[start:i]) == "":
			quote = c
		case c == '$' && i+1 < len(s) && s[i+1] == '{':
			closing := "}"
			if strings.HasPrefix(s[i:], "${{") {
				closing = "}}"
			}
			end := strings.Index(s[i:], closing)
			if end < 0 {
				i = len(s)
				continue
			}
			i += end + len(closing) - 1
		case c == '{' || c == '[':
			if len(stack) > 0 || strings.TrimSpace(s[:i]) == "" {
				stack = append(stack, level{list: c == '['})
				start = i + 1
			}
		case (c == '}' || c == ']') && len(stack) > 0:
			stack = stack[:len(stack)-1]
			start = i + 1
		case c == ',' && len(stack) > 0:
			top := &stack[len(stack)-1]
			if top.key != "" {
				top.seen = append(top.seen, top.key)
			}
			top.key = ""
			start = i + 1
		case c == ':' && len(stack) > 0 && !stack[len(stack)-1].list && (i+1 == len(s) || s[i+1] == ' '):
			stack[len(stack)-1].key = strings.Trim(strings.TrimSpace(s[start:i]), `"'`)
			start = i + 1
		}
	}
	if len(stack) == 0 {
		return
	}
	if p.key != "" {
		p.path = append(p.path, p.key)
	}
	for _, l := range stack[:len(stack)-1] {
		if l.list {
			p.path = append(p.path, "-")
		} else {
			p.path = append(p.path, l.key)
		}
	}
	top := stack[len(stack)-1]
	p.typed = strings.TrimLeft(s[start:], " ")
	p.key, p.beside, p.indent = top.key, top.seen, -1 // in the same line
	if top.list {
		p.path, p.key, p.beside = append(p.path, "-"), "", nil
	}
}

// under goes down the schema by the keys. It is nil for an unknown place.
func under(s *project.Schema, path []string) *project.Schema {
	for _, k := range path {
		switch f := (*project.Field)(nil); {
		case s == nil:
			return nil
		case k == "-":
			s = s.Item
		default:
			if f = s.Field(k); f != nil {
				s = f.Schema
			} else {
				s = s.Each
			}
		}
	}
	return s
}

var flowKey = regexp.MustCompile(`[{,]\s*([a-z_][A-Za-z0-9_.-]*):(?:\s+|$)`)

// eachKey goes once through the file and says where each key is, with its value
// when that is simple. It accepts a file that is half written, like find.
func eachKey(lines []string, see func(row int, path []string, name, value string)) {
	var around []token
	for row, l := range lines {
		if blank(l) {
			continue
		}
		start := len(l) - len(strings.TrimLeft(l, " "))
		for len(around) > 0 && around[len(around)-1].col > start {
			around = around[:len(around)-1]
		}
		if slices.ContainsFunc(around, func(t token) bool { return t.text && t.col < start }) {
			continue
		}
		ts, rest, _ := tokens(l)
		for _, t := range ts {
			// A list can start in the same column as its key.
			for n := len(around); n > 0 && (around[n-1].col > t.col || around[n-1].col == t.col && (t.name != "-" || around[n-1].name == "-")); n-- {
				around = around[:n-1]
			}
			if t.name != "-" {
				value := strings.Trim(strings.TrimSpace(rest), `"'`)
				if t.text || strings.HasPrefix(rest, "{") || strings.HasPrefix(rest, "[") {
					value = ""
				}
				see(row, names(around), t.name, value)
			}
			around = append(around, t)
		}
		if !strings.Contains(rest, "{") || len(ts) > 0 && ts[len(ts)-1].text {
			continue
		}
		for _, m := range flowKey.FindAllStringSubmatchIndex(rest, -1) {
			p := place{path: names(around), typed: rest[:m[2]]}
			if n := len(p.path); n > 0 && p.path[n-1] != "-" {
				p.path, p.key = p.path[:n-1], p.path[n-1]
			} else if n > 0 { // - { name: x }
				p.path, p.key = p.path[:n-1], "-"
			}
			value := rest[m[1]:]
			if end := strings.IndexAny(value, ",}"); end >= 0 {
				value = value[:end]
			}
			if strings.HasPrefix(value, "[") || strings.HasPrefix(value, "{") {
				value = ""
			}
			before := len(p.path)
			if p.flow(); len(p.path) > before {
				see(row, p.path, rest[m[2]:m[3]], strings.Trim(strings.TrimSpace(value), `"'`))
			}
		}
	}
}
