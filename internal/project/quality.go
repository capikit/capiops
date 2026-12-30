package project

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/config"
	"go.yaml.in/yaml/v3"
	"mvdan.cc/sh/v3/syntax"
)

// What follows looks at how a task is written. It finds what would run and still
// be a surprise, and says it only when it is sure: a warning that is wrong half
// of the time teaches people to ignore all of them. A project turns a rule off by
// its name, in the setting lint_ignore.

// advise adds what a rule says, unless the project ignores it.
func (c *checker) advise(rule string, line int, warning bool, format string, args ...any) {
	if slices.Contains(c.ignore, rule) {
		return
	}
	p := Problem{File: c.name, Line: max(line, 1), Message: fmt.Sprintf(format, args...), Warning: warning, Rule: rule}
	if !c.seen[p] {
		c.seen[p] = true
		c.out = append(c.out, p)
	}
}

func (c *checker) quality(p *Project, t *Task) {
	secret := p.secretVars(t)
	for _, s := range t.Steps {
		switch s.Module {
		case "run":
			n := s.script()
			ro, _ := strconv.ParseBool(under(s.Args, "read_only").Value)
			c.script(&n, ro || s.SaveAs != "")
		case "file", "copy", "directory":
			c.access(p, t, s, secret)
		}
	}
	c.unused(p, t)
}

// value is a ${{ }} where the shell will have a word.
var value = regexp.MustCompile(`\$?\$\{\{.*?\}\}`)

// script of a step that is a run.
func (s Step) script() yaml.Node {
	if s.Args.Kind == yaml.MappingNode {
		return under(s.Args, "script")
	}
	return s.Args
}

// lineIn is where a line of a script is in the file.
func lineIn(n *yaml.Node, line int) int {
	if n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
		return n.Line + line
	}
	return n.Line
}

// script reads one as bash does, without running it. One that only asks something
// has its answer to tell when a program failed.
func (c *checker) script(n *yaml.Node, asks bool) {
	if n.Kind != yaml.ScalarNode || strings.TrimSpace(n.Value) == "" {
		return
	}
	// With the same size, the places stay the same.
	text := value.ReplaceAllStringFunc(n.Value, func(m string) string { return strings.Repeat("x", len(m)) })
	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(text), "")
	var wrong syntax.ParseError
	if errors.As(err, &wrong) {
		if strings.Contains(n.Value, "${{") {
			return // the step itself says it, because the values need a place
		}
		c.advise(config.RuleScript, lineIn(n, int(wrong.Pos.Line())), false, "the script has a mistake: %s", wrong.Text)
		return
	}
	if err != nil || asks || strings.Contains(text, "pipefail") {
		return
	}
	pipes(file.Stmts, func(s *syntax.Stmt, program string) {
		c.advise(config.RulePipe, lineIn(n, int(s.Pos().Line())), true, "if %s fails, the step still counts as right, because only the last command of a | is looked at. Start the script with `set -o pipefail`", program)
	})
}

// looks are programs that only show things, or whose "no" is an answer: at the
// start of a | nobody misses their failure.
var looks = strings.Fields(`awk cat cut date df dig dmesg du echo egrep env fgrep find free getent grep head
	hostname id ip journalctl ls lsblk lscpu mount printf ps pwd sed seq sleep sort ss stat systemctl tail tr true
	uname uniq uptime wc which who whoami yes`)

// pipes finds each a | b that is done for what it does, where a failure of a
// would not be seen. One in a test, in $( ) or before || is an answer.
func pipes(all []*syntax.Stmt, found func(*syntax.Stmt, string)) {
	for _, s := range all {
		if s.Negated {
			continue
		}
		switch x := s.Cmd.(type) {
		case *syntax.BinaryCmd:
			switch x.Op {
			case syntax.AndStmt:
				pipes([]*syntax.Stmt{x.Y}, found)
			case syntax.Pipe, syntax.PipeAll:
				if name := quietFailure(x.X); name != "" {
					found(s, name)
				}
			}
		case *syntax.Block:
			pipes(x.Stmts, found)
		case *syntax.Subshell:
			pipes(x.Stmts, found)
		case *syntax.ForClause:
			pipes(x.Do, found)
		case *syntax.WhileClause:
			pipes(x.Do, found)
		case *syntax.IfClause:
			for ; x != nil; x = x.Else {
				pipes(x.Then, found)
			}
		case *syntax.CaseClause:
			for _, i := range x.Items {
				pipes(i.Stmts, found)
			}
		}
	}
}

// quietFailure is the program of this side of a | that can fail and matters.
func quietFailure(s *syntax.Stmt) string {
	switch x := s.Cmd.(type) {
	case *syntax.BinaryCmd:
		if x.Op == syntax.Pipe || x.Op == syntax.PipeAll {
			if name := quietFailure(x.X); name != "" {
				return name
			}
			return quietFailure(x.Y)
		}
	case *syntax.CallExpr:
		for _, a := range x.Args {
			name := a.Lit()
			if name == "sudo" {
				continue
			}
			if name == "" || strings.HasPrefix(name, "-") || slices.Contains(looks, name[strings.LastIndex(name, "/")+1:]) {
				return ""
			}
			return name
		}
	}
	return ""
}

// access looks at who can read and change what a step writes.
func (c *checker) access(p *Project, t *Task, s Step, secret map[string]bool) {
	if under(s.Args, "state").Value == "absent" {
		return
	}
	given := under(s.Args, "mode").Value
	mode, err := strconv.ParseUint(given, 8, 32)
	if given != "" && (err != nil || mode > 0o777) {
		return // a variable, or a mistake that was already told
	}
	line := s.Line
	if given != "" {
		line = max(c.lineOf("mode", s.Line), s.Line)
	}
	if mode&0o002 != 0 {
		c.advise(config.RuleWritable, line, true, "mode %s: every user of the host can change it. Take the 2 out of the last number, as in %04o", given, mode&^0o002)
	}
	if given != "" && mode&0o004 == 0 || s.Module == "directory" {
		return
	}
	text, _ := p.written(t, s)
	if slices.ContainsFunc(uses(text), func(name string) bool { return strings.HasPrefix(name, "vault.") || secret[root(name)] }) {
		c.advise(config.RuleSecretFile, line, true, "there is a password in this file, and every user of the host can read it. Give it `mode: \"0600\"`")
	}
}

// written is the text that a step puts in a file, when it has values inside.
func (p *Project) written(t *Task, s Step) (string, error) {
	switch s.Module {
	case "file":
		return under(s.Args, "content").Value, nil
	case "copy":
		if on, _ := strconv.ParseBool(under(s.Args, "vars").Value); on {
			text, err := p.readFile(Around(p.Dir, t.File), under(s.Args, "from").Value)
			return string(text), err
		}
	}
	return "", nil
}

// secretVars are the variables of a task and of the hosts with a password inside.
func (p *Project) secretVars(t *Task) map[string]bool {
	out := map[string]bool{}
	for _, h := range p.Hosts {
		for name, text := range join(p.VarsFor(h), t.Vars) {
			out[name] = out[name] || vaultReference.MatchString(text)
		}
	}
	for name, text := range t.Vars {
		out[name] = vaultReference.MatchString(text)
	}
	return out
}

// unused finds the variables of a task that nothing in it reads. They are only
// of it, so nobody else could.
func (c *checker) unused(p *Project, t *Task) {
	var text strings.Builder
	text.WriteString(textsOf(&t.returns))
	for _, s := range t.Steps {
		inside, err := p.written(t, s)
		if err != nil {
			return // it can be in the file
		}
		_, _ = io.WriteString(&text, s.Name+"\n"+s.If+"\n"+textsOf(&s.Args)+inside+"\n")
		if s.For != nil {
			text.WriteString(textsOf(s.For.items))
		}
	}
	read := map[string]bool{}
	for _, name := range uses(text.String()) {
		read[root(name)] = true
	}
	for _, name := range slices.Sorted(maps.Keys(t.Vars)) {
		if !read[name] {
			c.advise(config.RuleUnused, max(c.lineOf(name, max(c.lineOf("vars", t.Line), t.Line)), t.Line), true, "nothing in this task uses the variable %s", name)
		}
	}
}
