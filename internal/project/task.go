package project

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/config"
	"go.yaml.in/yaml/v3"
)

// Task is an item of a file of tasks.
type Task struct {
	File        string `yaml:"-"` // like tasks/site.yaml
	Line        int    `yaml:"-"`
	Name        string `yaml:"name" help:"The name, to run it and to use it in others. Required."`
	Description string `yaml:"description" help:"What this task does."`
	Hosts       List   `yaml:"hosts" ref:"target" help:"Where it runs: hosts, groups or all, or here, which is the computer of capiops. With web+production, only the ones in both groups."`
	Batches     List   `yaml:"batches" help:"How many hosts at a time, like 2, or [1, all] for one before the others. If a host fails, the next batches do not start."`
	Sudo        bool   `yaml:"sudo" help:"Run as root."`
	Vars        Vars   `yaml:"vars" help:"Variables of this task. They win over the ones of the host. One without a value must be given by who uses the task."`
	Returns     Vars   `yaml:"returns" help:"What it gives back to the task that called it with save_as."`
	Steps       []Step `yaml:"steps" help:"The steps, in order."`

	file    []*Task   // all of the same file, with this one
	needs   []string  // the variables without a value
	returns yaml.Node // as written
}

// Step is one action as written: some options and exactly one module.
type Step struct {
	Name      string    `yaml:"name" help:"The name shown when it runs."`
	If        string    `yaml:"if" help:"A shell test: the step only runs if it succeeds."`
	IfChanged List      `yaml:"if_changed" ref:"step" help:"Only runs if the step with this name changed something. It can be a list."`
	For       *Loop     `yaml:"for" help:"Repeats the step for each item: person in people. The list is a variable, or is right there: [ana, bia]."`
	Always    bool      `yaml:"always" help:"Runs even when a step before it failed, to put something back or to tell somebody. The task still counts as failed."`
	TimeLimit string    `yaml:"time_limit" values:"30s,10m,2h" help:"How long the step can take, like 30s, 10m or 2h. When the time ends, all that it started is stopped, and it fails. For everything that the step does: all the items of for, and all the steps of a task."`
	SaveAs    string    `yaml:"save_as" help:"Saves the output of run or http, or what a task or a module returns, in a variable for the next steps."`
	Here      bool      `yaml:"here" values:"true,once" help:"Does this step on the computer where capiops is running, and not on the host. true: for each host. once: one time only."`
	Once      bool      `yaml:"-"` // here: once
	Module    string    `yaml:"-"` // as ModuleName gives it
	Args      yaml.Node `yaml:"-"`
	Line      int       `yaml:"-"`
	limit     time.Duration
	item      bool // of a loop
}

func (s *Step) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: a step is written as `module: options`", n.Line)
	}
	s.Line = n.Line
	wrote := ""
	for i := 0; i < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		var err error
		switch k.Value {
		case "name":
			err = v.Decode(&s.Name)
		case "if":
			err = v.Decode(&s.If)
		case "if_changed":
			if v.Tag == "!!bool" {
				err = errors.New("say which step, like `if_changed: config`, and give that step `name: config`")
				break
			}
			err = v.Decode(&s.IfChanged)
		case "for":
			s.For = &Loop{}
			err = v.Decode(s.For)
		case "always":
			err = yes(v, &s.Always)
		case "time_limit":
			s.TimeLimit = strings.TrimSpace(v.Value)
			s.limit, err = howLong(v)
		case "here":
			if s.Once = v.Value == "once"; s.Once {
				s.Here = true
			} else if yes(v, &s.Here) != nil {
				err = errors.New("use true, for each host, or once, for one time only")
			}
		case "once":
			err = errors.New("write it as `here: once`")
		case "save_as":
			err = v.Decode(&s.SaveAs)
		default:
			if s.Module != "" {
				return fmt.Errorf("line %d: a step uses a single module, and here there are %q and %q", k.Line, wrote, k.Value)
			}
			wrote = k.Value
			s.Module, s.Args = ModuleName(wrote), *v
		}
		if err != nil {
			return fmt.Errorf("line %d: %s: %w", k.Line, k.Value, err)
		}
	}
	if s.Module == "" {
		return fmt.Errorf("line %d: the step does not say what to do", n.Line)
	}
	if s.Module == "host" { // the hosts of the project are nowhere else
		s.Here = true
	}
	if _, own := OwnModule(s.Module); s.SaveAs != "" && !own && !slices.Contains(saveModules, s.Module) {
		return fmt.Errorf("line %d: save_as is only for %s and the modules of the project that return something", n.Line, strings.Join(saveModules, ", "))
	}
	if s.Here && !slices.Contains(hereModules, s.Module) {
		return fmt.Errorf("line %d: here is only for %s", n.Line, strings.Join(hereModules, ", "))
	}
	if s.SaveAs != "" && s.For != nil {
		return fmt.Errorf("line %d: save_as and for cannot be together: only the last output would stay", n.Line)
	}
	return nil
}

// What touches files or programs stays out: a mistake would be in the computer
// of who is only taking care of others.
var hereModules = []string{"host", "run", "http", "wait"}

var saveModules = []string{"run", "http", "task"}

var duration = regexp.MustCompile(`^(\d+h)?(\d+m)?(\d+s)?$`)

// howLong reads a time with its unit.
func howLong(n *yaml.Node) (time.Duration, error) {
	text := strings.TrimSpace(n.Value)
	if strings.Contains(text, "${{") {
		return 0, errors.New("write the time itself, like 10m: it cannot come from a variable")
	}
	if n.Kind != yaml.ScalarNode || text == "" || !duration.MatchString(text) {
		return 0, errors.New("write a time with its unit, like 30s, 10m, 2h or 1h30m")
	}
	d, err := time.ParseDuration(text)
	if err != nil {
		return 0, fmt.Errorf("%s is too long", text)
	}
	if d == 0 {
		return 0, errors.New("the step would have no time at all. Without `time_limit`, it has no limit")
	}
	return d, nil
}

func yes(n *yaml.Node, into *bool) error {
	if n.Decode(into) != nil {
		return errors.New("use true or false")
	}
	return nil
}

// List is written as one value or as a list.
type List []string

func (l *List) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		*l = List{n.Value}
		return nil
	}
	var many []string
	if err := n.Decode(&many); err != nil {
		return err
	}
	*l = many
	return nil
}

// Turns divides a number of hosts in the batches of the task. The last size is
// used again until there are no more.
func (t *Task) Turns(hosts int) (out []int, err error) {
	const everybody = "all"
	for i, size := range t.Batches {
		last := i == len(t.Batches)-1
		n, err := strconv.Atoi(size)
		if size == everybody && last {
			n, err = max(hosts, 1), nil
		}
		if err != nil || n < 1 {
			return nil, fmt.Errorf("batches: %q is not a number of hosts. Write how many at a time, like 2, or a list like [1, 5, all], with all only at the end", size)
		}
		for again := true; hosts > 0 && again; again = last {
			out, hosts = append(out, min(n, hosts)), hosts-min(n, hosts)
		}
	}
	if hosts > 0 {
		out = append(out, hosts)
	}
	return out, nil
}

// Needs are the variables that who uses the task has to give.
func (t *Task) Needs() []string { return t.needs }

// nested finds a variable made of another one. The value of a variable is not
// opened, but for its secrets, so it would go as it is written.
func (t *Task) nested(vars yaml.Node) (line int, err error) {
	for i := 1; i < len(vars.Content); i += 2 {
		text := textsOf(vars.Content[i])
		for _, m := range reference.FindAllStringSubmatch(text, -1) {
			if strings.HasPrefix(m[1], "vault.") && !vaultReference.MatchString("${{ "+m[1]+" }}") {
				return vars.Content[i-1].Line, fmt.Errorf("the value of %s has a password, which can only be used as it is, without functions", vars.Content[i-1].Value)
			}
		}
		for _, name := range uses(text) {
			root := root(name)
			if _, own := t.Vars[root]; own || root == "host" || root == "saved" {
				return vars.Content[i-1].Line, fmt.Errorf("the value of %s cannot use ${{ %s }}: in `vars` go only fixed values and secrets, so write ${{ %[2]s }} in the step", vars.Content[i-1].Value, name)
			}
		}
	}
	return 0, nil
}

// parseTasks reads a file, which is a list of tasks.
func parseTasks(file string, text []byte) ([]*Task, error) {
	bad := func(line int, format string, args ...any) error {
		return fmt.Errorf("%s: line %d: %w", file, line, fmt.Errorf(format, args...))
	}
	var doc, more yaml.Node
	each := yaml.NewDecoder(bytes.NewReader(text))
	if err := each.Decode(&doc); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", file, plain(err))
	}
	if doc.Kind == 0 || doc.Content[0].Tag == "!!null" {
		return nil, fmt.Errorf("%s has no tasks", file)
	}
	root := doc.Content[0]
	if root.Kind != yaml.SequenceNode {
		return nil, bad(root.Line, "a file is a list of tasks, so each one starts with `- name:`, and the rest of it goes two spaces in")
	}
	if err := each.Decode(&more); err == nil {
		return nil, bad(more.Line, "take out the `---`: all the tasks go in the same list, each one with its `- name:`")
	}
	var all []*Task
	dec := yaml.NewDecoder(bytes.NewReader(text))
	dec.KnownFields(true)
	if err := dec.Decode(&all); err != nil {
		return nil, fmt.Errorf("%s: %w", file, plain(err))
	}
	for i, t := range all {
		n := *root.Content[i]
		if n.Kind == yaml.AliasNode {
			n = *n.Alias
		}
		switch {
		case t == nil || t.Name == "":
			return nil, bad(n.Line, "the task needs a name: start it with `- name:`")
		case strings.HasPrefix(t.Name, "-") || strings.TrimSpace(t.Name) != t.Name || strings.ContainsAny(t.Name, "\n\t"):
			return nil, bad(n.Line, "%q cannot be the name of a task", t.Name)
		case t.Name == "exec":
			return nil, bad(n.Line, "`exec` is the name of what `cops exec` runs: choose another one")
		case slices.ContainsFunc(all[:i], func(o *Task) bool { return o.Name == t.Name }):
			return nil, bad(n.Line, "there are two tasks with the name %q", t.Name)
		case len(t.Steps) == 0:
			return nil, bad(n.Line, "the task %s has no steps", t.Name)
		}
		if _, err := t.Turns(0); err != nil {
			return nil, bad(under(n, "batches").Line, "%w", err)
		}
		t.File, t.Line, t.file, t.returns = file, n.Line, all, under(n, "returns")
		vars := under(n, "vars")
		if line, err := t.nested(vars); err != nil {
			return nil, bad(line, "%w", err)
		}
		for i := 0; i+1 < len(vars.Content); i += 2 {
			if vars.Content[i+1].Tag == "!!null" {
				t.needs = append(t.needs, vars.Content[i].Value)
			}
		}
	}
	return all, nil
}

// Module is a folder of modules/ with a module.yaml: a program, with a name and
// parameters, that a step uses as `module.NAME`. One that looks after more than
// one thing has parts, and a step uses each one as `module.NAME.PART`.
type Module struct {
	Name    string `yaml:"module" help:"The name, the same as the directory."`
	Whole   `yaml:",inline"`
	Parts   map[string]*Part `yaml:"parts" help:"The things that it looks after, when there is more than one. A step writes module.NAME.PART."`
	Run     string           `yaml:"run" help:"The program, from the module's directory. Required."`
	Version string           `yaml:"version" help:"Its version, like 1.0.0. An official one needs it."`
	Needs   string           `yaml:"needs" help:"The oldest capiops that it works with, like v0.2.0. Only for an official one."`
	Check   bool             `yaml:"check" help:"The program changes nothing when it gets check: true."` // the program knows how to only look
	Dir     string           `yaml:"-"`
	at      string           // the same, as a name of the project
}

// look opens the one of a directory of modules/, also when it is disabled. A step
// asks hasModule first.
func (p *Project) look(name string) (*Module, error) {
	at := p.ModulePath(name)
	m := &Module{Dir: Path(p.Dir, at), at: at}
	text, err := os.ReadFile(filepath.Join(m.Dir, "module.yaml"))
	if err == nil {
		err = decode("module.yaml", text, m)
	}
	if err != nil {
		return nil, fmt.Errorf("%s/%w", at, err)
	}
	if err := m.valid(name); err != nil {
		return nil, err
	}
	return m, p.used.add(m.file("module.yaml"), text)
}

func (m *Module) valid(name string) error {
	at := cmp.Or(m.at, "modules/"+name)
	if m.Name != name {
		return fmt.Errorf("%s/module.yaml says `module: %s`; the two names must be the same", at, Plain(m.Name))
	}
	if !hostName.MatchString(m.Name) || len(m.Name) > 64 {
		return fmt.Errorf("%s/module.yaml: `module: %s` is not a good name: use letters, numbers, -, _ and ., with a letter or a number first, and up to 64", at, Plain(m.Name))
	}
	if m.Run == "" {
		return fmt.Errorf("%s/module.yaml needs `run`, with the program. To reuse steps, use another task: `task: NAME`", at)
	}
	if !filepath.IsLocal(m.Run) {
		return fmt.Errorf("%s: `run` is the name of a file in the module's directory", at)
	}
	if err := m.partsValid(); err != nil {
		return fmt.Errorf("%s: %w", at, err)
	}
	return nil
}

// ModuleDirs are the directories with modules: the one of the project, and then
// the ones of the settings.
func ModuleDirs(dir string) []string { return dirs(dir, "modules", config.ModuleDirs) }

func (p *Project) moduleDirs() []string {
	p.dirs.once.Do(func() { p.dirs.all = ModuleDirs(p.Dir) })
	return p.dirs.all
}

// modulePlaces are the directories that have a module: one, or it is not known
// which one a step uses.
func (p *Project) modulePlaces(name string) (out []string) {
	seen := map[string]bool{}
	for i, d := range p.moduleDirs() {
		at := filepath.Join(d, name)
		real, err := filepath.EvalSymlinks(filepath.Join(at, "module.yaml"))
		if err != nil || seen[real] {
			continue
		}
		seen[real] = true
		if i == 0 {
			at = "modules/" + name
		}
		out = append(out, at)
	}
	return out
}

// ModulePath is where a module is: modules/NAME, or a whole path when it is of
// a directory of the settings.
func (p *Project) ModulePath(name string) string {
	if all := p.modulePlaces(name); len(all) > 0 {
		return all[0]
	}
	return "modules/" + name
}

// Modules are the names of all of them. A step writes them with OwnPrefix.
func (p *Project) Modules() []string {
	var out []string
	for _, dir := range p.moduleDirs() {
		out = append(out, names(dir, func(e fs.DirEntry) string {
			if !exists(filepath.Join(dir, e.Name(), "module.yaml")) {
				return ""
			}
			return e.Name()
		})...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}
