package project

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/secret"
)

// Problem is something wrong in a file, in a line that counts from 1.
type Problem struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
	Warning bool   `json:"warning,omitempty"` // it can still be right later
	Rule    string `json:"rule,omitempty"`    // the name that turns it off, in lint_ignore
}

// NoSecretError is for a name that is not in the vault.
type NoSecretError string

func (e NoSecretError) Error() string {
	return fmt.Sprintf("the secret %q is not in the vault: save it with `cops vault set %s`", string(e), string(e))
}

// NoCredentialError is for a name in `access` that is not in the vault.
type NoCredentialError string

func (e NoCredentialError) Error() string {
	return fmt.Sprintf("the vault has no credential called %s: make one with `cops vault set %s --kind ssh_key --generate`", string(e), string(e))
}

// notKnown is what a check has in the place of what is secret.
const notKnown = "x"

// Files are the ones that Problems knows how to read.
func (p *Project) Files() []string {
	var out []string
	for _, name := range []string{HostsFile, config.File, ModulesFile} {
		if exists(filepath.Join(p.Dir, name)) {
			out = append(out, name)
		}
	}
	var files []string
	for _, name := range HostFiles(p.Dir) {
		if name != HostsFile {
			files = append(files, name)
		}
	}
	slices.Sort(files)
	out = append(out, files...)
	files = nil
	for _, t := range p.Tasks() {
		files = append(files, t.File)
	}
	for _, t := range p.Templates() {
		if t.Mine {
			files = append(files, "templates/"+t.Name+".yaml")
		}
	}
	slices.Sort(files)
	out = append(out, slices.Compact(files)...)
	for _, m := range p.Modules() {
		out = append(out, p.ModulePath(m)+"/module.yaml")
	}
	return out
}

// Problems reads a text as if it were a file of the project, by the same way
// that a run does. Nothing is changed and no server is reached. secrets are
// the ones of the vault, without what is secret in them.
func Problems(dir, name, text string, secrets []secret.About) []Problem {
	c := &checker{name: name, text: text, seen: map[Problem]bool{}}
	if conf, err := config.Load(config.Project, dir); err == nil {
		c.ignore = config.List(conf, config.LintIgnore)
	}
	c.secrets = secrets
	c.known = func(ref string) (string, error) {
		name, field := secret.Split(ref)
		one, err := c.secret(name)
		if err == nil {
			field, err = one.Refer(field)
		}
		return cmp.Or(one.Public[field], notKnown), err
	}
	switch {
	case name == config.File:
		c.add(0, config.Check(config.Project, []byte(text)))
		for _, setting := range []string{config.TaskDirs, config.HostDirs, config.ModuleDirs} {
			c.add(c.lineOf(setting, 1), checkDirs(dir, setting, []byte(text)))
		}
	case IsHosts(dir, name):
		c.hosts(dir)
	case name == ModulesFile:
		_, err := parseInstalled([]byte(text))
		c.add(0, err)
	case IsTask(dir, name):
		c.task(dir)
	case IsModule(dir, name):
		c.module(dir)
	}
	sort.SliceStable(c.out, func(i, j int) bool { return c.out[i].Line < c.out[j].Line })
	return c.out
}

type checker struct {
	name, text string
	known      Secrets
	secrets    []secret.About
	out        []Problem
	seen       map[Problem]bool
	ignore     []string // rules
}

func (c *checker) secret(name string) (secret.About, error) {
	for _, s := range c.secrets {
		if s.Name == name {
			return s, nil
		}
	}
	return secret.About{}, NoSecretError(name)
}

var (
	problemLine  = regexp.MustCompile(`line (\d+)(?: \([^)]*\))?: `)
	problemAbout = regexp.MustCompile(`"([^"]+)"| in (\S+)$`)
)

// add places an error. The line is the given one, or the one that the error
// says, or the one of the name it is about.
func (c *checker) add(line int, err error) {
	if err == nil {
		return
	}
	var missing NoSecretError
	warning := errors.As(err, &missing)
	for _, text := range strings.Split(err.Error(), "\n") {
		at, text := line, strings.TrimSpace(text)
		if m := problemLine.FindStringSubmatchIndex(text); m != nil {
			if n, _ := strconv.Atoi(text[m[2]:m[3]]); at == 0 {
				at = n
			}
			if line == 0 || m[0] == 0 { // or else it is about another file
				text = text[m[1]:]
			}
		}
		text = strings.TrimPrefix(strings.TrimPrefix(text, c.name+": "), path.Base(c.name)+": ")
		if at == 0 {
			if m := problemAbout.FindStringSubmatch(text); m != nil {
				at = c.lineOf(m[1]+m[2], 1)
			}
		}
		p := Problem{File: c.name, Line: max(at, 1), Message: text, Warning: warning}
		if text != "" && !c.seen[p] {
			c.seen[p] = true
			c.out = append(c.out, p)
		}
	}
}

// told are the words of a message that can be in the file: a value or a name.
var told = regexp.MustCompile("\\$\\{\\{ *([\\w.-]+)|\"([^\"]+)\"|`([\\w-]+)`|^(\\w+): |^file (\\S+) not found")

var inScript = regexp.MustCompile(`^the script has a mistake in its line (\d+): `)

// place is the line of a step that a message is about: the one with the word that
// it says, or else the first one.
func (c *checker) place(s Step, err error) int {
	if m := inScript.FindStringSubmatch(err.Error()); m != nil && s.Module == "run" {
		n := s.script()
		line, _ := strconv.Atoi(m[1])
		return lineIn(&n, line)
	}
	lines := strings.Split(c.text, "\n")
	if s.Line < 1 || s.Line > len(lines) || strings.Contains(err.Error(), "\n") || problemLine.MatchString(err.Error()) {
		return s.Line
	}
	depth := func(l string) int { return len(l) - len(strings.TrimLeft(l, " ")) }
	first := depth(lines[s.Line-1])
	if !strings.HasPrefix(strings.TrimSpace(lines[s.Line-1]), "-") {
		first-- // the - is in the line above
	}
	end := s.Line
	for end < len(lines) && (strings.TrimSpace(lines[end]) == "" || depth(lines[end]) > first) {
		end++
	}
	for _, m := range told.FindAllStringSubmatch(err.Error(), -1) {
		word := strings.Join(m[1:], "")
		if at := c.lineOf(word, s.Line); at > 0 && at <= end {
			return at
		}
	}
	return s.Line
}

// lineOf finds where a key is, or else a word, starting in a line.
func (c *checker) lineOf(word string, from int) int {
	for _, pattern := range []string{`^\s*(- )?["']?` + regexp.QuoteMeta(word) + `["']?:`, `(^|[^\w.-])` + regexp.QuoteMeta(word) + `($|[^\w.-])`} {
		re := regexp.MustCompile(pattern)
		for i, l := range strings.Split(c.text, "\n") {
			if i+1 >= from && re.MatchString(l) && !strings.HasPrefix(strings.TrimSpace(l), "#") {
				return i + 1
			}
		}
	}
	return 0
}

func (c *checker) hosts(dir string) {
	if _, err := ParseHosts(dir, c.name, []byte(c.text)); err != nil {
		if !slices.ContainsFunc(HostFiles(dir), func(name string) bool { return name != c.name && strings.HasPrefix(err.Error(), name+": ") }) &&
			!strings.HasPrefix(err.Error(), config.HostDirs+": ") {
			c.add(0, err) // or else it is said where it is
		}
		return
	}
	for i, l := range strings.Split(c.text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		for _, m := range vaultReference.FindAllStringSubmatch(l, -1) {
			_, err := c.known(m[1])
			c.add(i+1, err)
		}
	}
	c.credentials(true)
}

// credentials looks at the ones that are named in a file of hosts, or in the
// step `host` of a task.
func (c *checker) credentials(hosts bool) {
	for _, u := range usesIn(c.name, hosts, c.text) {
		if u.As != AsAccess {
			continue
		}
		one, err := c.secret(u.Secret)
		if missing := NoSecretError(""); errors.As(err, &missing) {
			err = NoCredentialError(u.Secret)
		} else if err == nil {
			err = one.ForAccess()
		}
		c.add(u.Line, err)
	}
}

func (c *checker) task(dir string) {
	all, err := parseTasks(c.name, []byte(c.text))
	if err != nil {
		c.add(0, err)
		return
	}
	p, err := Load(dir)
	if err != nil {
		c.out = append(c.out, Problem{File: c.name, Line: 1, Message: err.Error()})
		return
	}
	c.credentials(false)
	called := map[*Task]bool{}
	for _, t := range all {
		c.add(t.Line, p.unique(t))
		c.quality(p, t)
		if len(t.Hosts) == 0 || len(p.Hosts) == 0 && !slices.ContainsFunc(t.Hosts, p.IsHere) {
			continue
		}
		hosts, err := p.Select(t.Hosts)
		if err != nil {
			c.add(c.lineOf("hosts", t.Line), err)
			continue
		}
		called[t] = true
		if len(t.needs) > 0 { // who runs it has to give them
			c.loose(p, t, called)
			continue
		}
		for _, h := range hosts {
			_, _ = p.build(t, p.VarsFor(h), nil, c.known, true, &watch{t.File, func(s Step, err error) { c.add(c.place(s, err), err) }, called})
		}
	}
	// Without servers, what depends on their variables cannot be known.
	for _, t := range all {
		if !called[t] {
			c.loose(p, t, called)
		}
	}
}

func (c *checker) module(dir string) {
	m := &Module{Dir: filepath.Dir(Path(dir, c.name)), at: path.Dir(c.name)}
	if err := decode("module.yaml", []byte(c.text), m); err != nil {
		c.add(0, err)
		return
	}
	c.add(0, m.valid(path.Base(path.Dir(c.name))))
}

// loose checks steps whose variables are not all known: what depends on the
// value of an unknown one is not a problem.
func (c *checker) loose(p *Project, t *Task, called map[*Task]bool) {
	vars, steps, given := maps.Clone(t.Vars), t.Steps, Vars{}
	for _, name := range t.needs {
		delete(vars, name)
		given[name] = "x"
	}
	free := len(p.Hosts) == 0 // any could be of a host
	known := about("x", "x", nil)
	for _, h := range p.Hosts {
		maps.Copy(known, p.VarsFor(h))
	}
	made := map[string]bool{} // by the steps themselves
	for _, s := range steps {
		made[s.SaveAs] = true
		if s.For != nil {
			made[s.For.Name] = true
		}
	}
	for name := range made {
		if _, ok := vars[name]; !ok {
			delete(known, name) // of some host, that may not be the one
		}
	}
	guess := map[int]bool{}
	for _, s := range steps {
		text := textsOf(&s.Args) + s.Name + "\n" + s.If
		if s.For != nil {
			text += textsOf(s.For.items)
		}
		for _, name := range uses(text) {
			if strings.Contains(name, ".") || made[name] || reserved[name] != "" {
				continue
			}
			if _, ok := vars[name]; !ok {
				guess[s.Line] = true
			}
			if _, ok := known[name]; !ok && free {
				given[name] = "x"
			}
		}
	}
	_, _ = p.build(t, known, given, c.known, true, &watch{t.File, func(s Step, err error) {
		var name moduleError
		var field fieldError
		if guess[s.Line] && !errors.As(err, &name) && !errors.As(err, &field) && !strings.Contains(err.Error(), "unknown ") && !strings.Contains(err.Error(), "missing variable") {
			return
		}
		if s.Module == "task" && len(p.Hosts) == 0 && strings.Contains(err.Error(), "unknown variable $") {
			return // it can be of a host
		}
		c.add(c.place(s, err), err)
	}, called})
}
