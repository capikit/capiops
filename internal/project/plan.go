package project

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/capikit/capiops/internal/proto"
	"go.yaml.in/yaml/v3"
)

const maxFile = 100 << 20

// Built is the plan of one server, with the files it may ask for.
type Built struct {
	Plan  proto.Plan
	Files map[string]Source // by their digest

	builder *builder // for the steps that wait for a value
}

type builder struct {
	project *Project
	files   map[string]Source
	next    int
	late    map[int]func() (proto.Step, error)
	values  map[string]string // what the host saved, by place
	keys    map[string]int    // of the debts
	owed    map[string]bool
	fixed   map[int]bool        // these never change anything
	here    map[int]*proto.Step // on the computer of capiops; nil is late
	grown   []proto.Step        // built in the middle of the run
	made    bool                // one of here came before
	turn    bool                // the run has begun
	check   bool

	tasks map[string]*Task
	watch *watch
}

// watch gets the problem of each step of a file, instead of stopping at the
// first one.
type watch struct {
	file   string // like tasks/site.yaml
	report func(Step, error)
	seen   map[*Task]bool // the ones that were called
}

// scope is where a step is: its variables, its folder and the modules around it.
//
// A variable with a secret is opened only by the step that uses it, so a
// secret goes only to the servers and scripts that need it.
type scope struct {
	vars   Vars
	host   Vars            // only the ones of the host, which every task sees
	caller *scope          // of the task that called this one
	saves  bool            // the step has save_as
	final  map[string]bool // the options of a module, whose secrets are already open
	secret Secrets
	dir    string
	task   *Task
	inside []*Task // the ones that called it, and itself

	saved   map[string]string   // what only the host knows, each with its place
	values  map[string]string   // of the builder
	known   map[string][]string // the names inside of what is saved, by place
	quiet   map[string]bool     // has a secret: only for the script that mentions it
	remote  map[string]bool     // came from the host
	touched *bool               // something remote was just used
	path    string              // of the tasks around, for the debts
	trail   string              // of the tasks around, for the names
	label   string              // of the item of the loop
	here    bool                // on the computer of capiops
}

type builtIn struct {
	build func(b *builder, args yaml.Node, sc scope, out *proto.Step) error
	args  any // the options, whose tags are also the help of the editor
	help  string
}

// builtIns is filled in init because the modules can call each other.
var builtIns map[string]builtIn

func init() {
	builtIns = map[string]builtIn{
		"archive":   {buildArchive, archiveArgs{}, "Unpacks a .tar, .tar.gz, .tar.xz, .tar.bz2, .tar.zst or .zip. Writes only what is different."},
		"copy":      {buildCopy, copyArgs{}, "Sends a file from files/. Writes only if the content, the mode or the owner changed."},
		"cron":      {buildCron, cronArgs{}, "Schedules a command."},
		"directory": {buildDirectory, directoryArgs{}, "Creates or removes a directory, and sets its owner and permissions."},
		"file":      {buildFile, fileArgs{}, "Writes a whole file, sets its owner and permissions, or removes it."},
		"git":       {buildGit, gitArgs{}, "Keeps a copy of a Git repository on the host."},
		"group":     {buildGroup, groupArgs{}, "Creates or removes a group of users."},
		"host":      {buildHost, hostArgs{}, "Puts a host in the project, in a file of its own in hosts/, or takes it out. For the ones that a task creates."},
		"hostname":  {buildHostname, hostnameArgs{}, "Sets the name of the host."},
		"http":      {buildHTTP, httpArgs{}, "Makes an HTTP request, or downloads a file."},
		"lines":     {buildLines, linesArgs{}, "Keeps one line or more inside a file that has other things."},
		"link":      {buildLink, linkArgs{}, "Creates or removes a symbolic link."},
		"package":   {buildPackage, packageArgs{}, "Installs, updates or removes packages, with the host's own package manager."},
		"run":       {buildRun, runArgs{}, "Runs a script with bash. A value goes in as `${{ port }}`, and `$port` is of the shell."},
		"service":   {buildService, serviceArgs{}, "Starts, stops, restarts or reloads a systemd service."},
		"task":      {buildTask, taskArgs{}, "Does all the steps of another task, on this same host."},
		"user":      {buildUser, userArgs{}, "Creates or removes a user, with its groups and SSH keys."},
		"wait":      {buildWait, waitArgs{}, "Waits until a port, a site or a file is ready."},
	}
}

func BuiltIn() []string {
	out := make([]string, 0, len(builtIns))
	for n := range builtIns {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Build turns the steps of a task into the plan of one server. Every mistake
// that can be seen without the server is found here, before connecting. given
// are the variables of who runs it.
func (p *Project) Build(t *Task, h *Host, given Vars, secret Secrets, check bool) (*Built, error) {
	for _, name := range t.needs {
		if given[name] == "" {
			return nil, fmt.Errorf("missing variable %s: the task needs it, as in --var %s=value", name, name)
		}
	}
	return p.build(t, p.VarsFor(h), given, secret, check, nil)
}

func (p *Project) build(t *Task, host, given Vars, secret Secrets, check bool, w *watch) (*Built, error) {
	// Replacing a variable of the host is for every task, and one of the task
	// is only for it.
	host = maps.Clone(host)
	for k, v := range given {
		_, mine := t.Vars[k]
		if _, ok := host[k]; ok && !mine {
			host[k] = v
		}
	}
	b := &builder{project: p, files: map[string]Source{}, late: map[int]func() (proto.Step, error){},
		values: map[string]string{}, keys: map[string]int{}, owed: map[string]bool{}, fixed: map[int]bool{}, here: map[int]*proto.Step{}, check: check, tasks: map[string]*Task{}, watch: w}
	sc := scope{vars: join(host, t.Vars, given), host: host, secret: secret, dir: Around(p.Dir, t.File), task: t, inside: []*Task{t}, values: b.values, known: map[string][]string{}, touched: new(bool),
		final: map[string]bool{}, quiet: map[string]bool{}, remote: map[string]bool{}, saved: readings()}
	out, end, err := b.list(t.Steps, sc)
	if err == nil {
		_, err = b.give(t, end) // nobody gets it, but a mistake there is still one
	}
	if err != nil {
		return nil, err
	}
	return &Built{Plan: proto.Plan{Check: check, Steps: out}, Files: b.files, builder: b}, nil
}

// join has the variables of all of these. The last one wins.
func join(all ...Vars) Vars {
	out := Vars{}
	for _, v := range all {
		maps.Copy(out, v)
	}
	return out
}

// list also gives the variables that there are after the last step.
func (b *builder) list(steps []Step, sc scope) ([]proto.Step, scope, error) {
	sc = sc.own() // what is saved here stays here
	mine := map[string]string{}
	ch := &chain{b: b, key: map[int]string{}, last: map[int]int{}}
	out := make([]proto.Step, 0, len(steps))
	for _, s := range steps {
		// Here, and not when it is built, that for some steps is only in the run.
		var built proto.Step
		err := b.project.hasModule(s.Module)
		if err == nil {
			built, err = b.step(s, sc)
		}
		if err == nil {
			err = ch.link(s, sc, out, &built)
		}
		if err == nil && s.SaveAs != "" {
			if mine[s.SaveAs] == "" { // two steps can save the same, each with its if
				if err = CheckVar(s.SaveAs); err == nil {
					mine[s.SaveAs] = fmt.Sprintf("%s#%d", s.SaveAs, built.ID)
					sc.saved[ofSaved+s.SaveAs] = mine[s.SaveAs]
				}
			}
			built.Save, built.SaveName = mine[s.SaveAs], s.SaveAs
			if err == nil {
				sc.keeps(built.Save, b.gives(s, sc))
			}
		}
		ch.steps = append(ch.steps, s)
		if err != nil {
			if b.watch != nil && b.watch.file == sc.task.File {
				b.watch.report(s, err)
				ch.at = append(ch.at, -1)
				continue
			}
			return nil, sc, fmt.Errorf("line %d (%s): %w", s.Line, s.Module, err)
		}
		built.Always = s.Always
		if s.limit > 0 {
			built.Limit = &proto.Limit{Text: s.TimeLimit, Time: s.limit}
		}
		ch.at = append(ch.at, len(out))
		out = append(out, built)
	}
	ch.settle(out)
	return out, sc, nil
}

func (b *builder) step(s Step, sc scope) (proto.Step, error) {
	sc.here = s.Here
	b.next++
	id := b.next
	sc = sc.own() // the ones after it do not exist yet
	do := func() (out proto.Step, err error) {
		if s.For != nil {
			out, err = b.turns(s, sc)
		} else {
			out, err = b.one(s, sc)
		}
		out.ID, out.Item = id, s.item
		if sc.trail != "" {
			out.Name = sc.trail + cmp.Or(out.Name, s.Module)
		}
		return out, err
	}
	if s.Here && s.For == nil {
		return b.away(id, s, sc, do)
	}
	out, err := do()
	late, ok := isLate(err)
	if !ok {
		b.fixed[id] = readOnly(out)
		return out, err
	}
	if err := sc.foresee(s); err != nil {
		return out, err
	}
	b.late[id] = do
	out = proto.Step{Module: s.Module}
	if s.For == nil {
		if out, err = b.common(s, sc); err != nil {
			return out, err
		}
	}
	out.ID, out.Item, out.Late, out.Name = id, s.item, true, sc.trail+cmp.Or(s.Name, late.short())
	return out, nil
}

// common is what every step has.
func (b *builder) common(s Step, sc scope) (proto.Step, error) {
	test, err := sc.script(s.If, "_capiops_if_")
	if err != nil {
		return proto.Step{}, fmt.Errorf("if: %w", err)
	}
	// It would be empty, and the test would only say "no" forever.
	for _, name := range shellNames(s.If) {
		return proto.Step{}, fmt.Errorf("if: $%s is of the shell, and nothing here creates it. A variable of capiops is written ${{ name }}", name)
	}
	if b.blind() && s.If != "" {
		// As if it needed a value that nobody has yet, so the host does not run it.
		test.fields = append(test.fields, proto.Field{Name: "_capiops_blind", Place: "blind", From: "the condition"})
	}
	return proto.Step{Module: s.Module, If: test.text, IfFields: test.fields, Env: test.env}, nil
}

// blind says whether nothing that the project wrote as a program runs now: a
// condition, a script, a request or a module of its own.
func (b *builder) blind() bool { return b.check && b.project.Blind }

func (b *builder) one(s Step, sc scope) (proto.Step, error) {
	out, err := b.common(s, sc)
	if err != nil {
		return out, err
	}
	if out.Name, err = sc.expand(s.Name); err != nil {
		return out, err
	}
	sc.saves = s.SaveAs != ""
	if m, ok := builtIns[s.Module]; ok {
		err = m.build(b, s.Args, sc, &out)
	} else {
		err = b.own(s, sc, &out)
	}
	if b.blind() {
		switch {
		case out.Run != nil:
			out.Run.ReadOnly = false
		case out.HTTP != nil:
			out.HTTP.ReadOnly = false
		case out.Exec != nil:
			out.Exec.Check = false
		}
	}
	if err == nil && s.SaveAs != "" && out.Run != nil && out.Run.Creates != "" {
		err = errors.New("save_as and creates cannot be together: there would be nothing to save the second time")
	}
	if err == nil && s.SaveAs != "" && out.Download != nil {
		err = errors.New("save_as and download_to cannot be together: the answer goes to the file")
	}
	if sc.label != "" && !strings.Contains(out.Name, sc.label) {
		out.Name += " [" + firstLine(sc.label) + "]"
	}
	return out, err
}

// own opens a module of the project.
func (b *builder) own(s Step, sc scope, out *proto.Step) error {
	rest, _ := OwnModule(s.Module)
	dir, name := PartOf(rest, b.project.ownModules())
	if err := b.project.hasModule(s.Module); err != nil {
		return err
	}
	m, err := b.project.look(dir)
	if err != nil {
		return err
	}
	part, err := m.Part(name)
	if err != nil {
		return err
	}
	if s.SaveAs != "" && len(part.Returns) == 0 {
		return fmt.Errorf("%s returns nothing, so there is nothing for save_as. A module says it with `returns`, in its module.yaml", s.Module)
	}
	given := map[string]Value{}
	if s.Args.Tag != "!!null" {
		if err := s.Args.Decode(&given); err != nil {
			return err
		}
	}
	// Like a task that is called, it only sees what is of the host and what it
	// is given.
	in := sc.alone(sc.host)
	vars, final := in.vars, in.final
	for k, v := range given {
		if _, ok := part.Params[k]; !ok {
			return fmt.Errorf("the module has no option %q", k)
		}
		text, remote, err := sc.given(s.Args, k, string(v))
		if err != nil {
			return err
		}
		in.forget(k)
		vars[k], final[k], in.remote[k], in.quiet[k] = text, true, remote, sc.secretive(string(v))
	}
	for k, param := range part.Params {
		if _, ok := given[k]; ok {
			continue
		}
		in.forget(k)
		switch {
		case param.Default != nil:
			vars[k], final[k] = string(*param.Default), false
		case param.Required:
			return fmt.Errorf("missing option %q", k)
		default:
			vars[k], final[k] = "", true
		}
	}
	if out.Name == "" {
		out.Name = s.Module
	}
	return b.program(m, name, part.Params, in, out)
}

// keep saves a file that the server may ask for.
func (b *builder) keep(s Source) string {
	b.files[s.sum] = s
	return s.sum
}

// Architectures of the servers, as in the name of a compiled module.
var architectures = []string{"amd64", "arm64"}

// program is a module that is one file: a script with its #! line, or a
// compiled program, which has one file for each architecture (name-amd64).
func (b *builder) program(m *Module, part string, params map[string]Param, sc scope, out *proto.Step) error {
	e := &proto.Exec{Part: part, Programs: map[string]string{}, Params: map[string]string{}, Check: m.Check}
	add := func(arch, name string) error {
		path, err := findFile(m.Dir, name)
		if err != nil {
			return err
		}
		file, err := b.project.sources.read(path)
		if err != nil {
			return err
		}
		content, err := file.start(256)
		if err != nil {
			return err
		}
		if !strings.HasPrefix(string(content), "#!") && !strings.HasPrefix(string(content), "\x7fELF") {
			return fmt.Errorf("%s must start with the line of the program that runs it, like #!/usr/bin/env python3", m.file(name))
		}
		if line, _, _ := strings.Cut(string(content), "\n"); strings.HasPrefix(line, "#!") && strings.HasSuffix(line, "\r") {
			return fmt.Errorf("%s has Windows line endings: save it with Linux ones", m.file(name))
		}
		e.Programs[arch] = b.keep(file)
		return b.project.used.mark(&b.project.used.all, m.file(name), file.sum)
	}
	if _, err := os.Stat(filepath.Join(m.Dir, m.Run)); err == nil {
		if err := add("", m.Run); err != nil {
			return err
		}
	} else {
		for _, arch := range architectures {
			if name := m.Run + "-" + arch; exists(filepath.Join(m.Dir, name)) {
				if err := add(arch, name); err != nil {
					return err
				}
			}
		}
		if len(e.Programs) == 0 {
			return fmt.Errorf("%s not found", m.file(m.Run))
		}
	}
	env, err := sc.env()
	if err != nil {
		return err
	}
	for _, k := range slices.Sorted(maps.Keys(params)) {
		if e.Params[k], err = sc.value(k); err != nil {
			return err
		}
		if err := params[k].fits(k, e.Params[k], sc.quiet[k]); err != nil {
			return err
		}
		env[k] = e.Params[k]
	}
	e.Env, out.Exec = env, e
	return nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

var (
	vaultReference = regexp.MustCompile(`\$\{\{\s*vault\.([^{}|]*?)\s*\}\}`)

	// With one brace it is of the shell. These cannot be, and would go wrong in
	// silence.
	shellVault = regexp.MustCompile(`\$\{\s*vault\.([a-z0-9_.]*)\s*\}`)
	shellName  = regexp.MustCompile(`\$\{([a-z_][a-z0-9_]*)\}`)
)

func wrongBraces(name string) error {
	return fmt.Errorf("write ${{ %s }}, with two braces: one is for the shell", name)
}

// Secrets gives the value of a secret by what goes after `vault.`: its name and,
// for some, a field.
type Secrets func(name string) (string, error)

// Get answers for a project used without a vault, too.
func (s Secrets) Get(name string) (string, error) {
	if s == nil {
		return "", errors.New("the vault cannot be used here")
	}
	return s(name)
}

// expandSecrets replaces only ${{ vault.name }}: the value of a variable is not a
// template, except for this.
func expandSecrets(text string, secret Secrets) (string, error) {
	if m := shellVault.FindStringSubmatch(text); m != nil {
		return "", wrongBraces("vault." + m[1])
	}
	var bad error
	out := vaultReference.ReplaceAllStringFunc(text, func(m string) string {
		v, err := secret.Get(vaultReference.FindStringSubmatch(m)[1])
		if err != nil && bad == nil {
			bad = err
		}
		return v
	})
	return out, bad
}

// expand replaces ${{ name }} and ${{ vault.name }}.
func (sc scope) expand(text string) (string, error) {
	return sc.expandWith(text, func(_, v string) (string, error) { return v, nil })
}

// expandWith lets fit look at each value before it goes in.
func (sc scope) expandWith(text string, fit func(name, value string) (string, error)) (string, error) {
	if m := shellVault.FindStringSubmatch(text); m != nil {
		return "", wrongBraces("vault." + m[1])
	}
	var bad error
	out := reference.ReplaceAllStringFunc(text, func(m string) string {
		if m == "$${{" {
			return "${{"
		}
		r, err := parseRef(reference.FindStringSubmatch(m)[1])
		if err != nil {
			bad = first(bad, err)
			return ""
		}
		v, err := sc.open(r, false)
		if err == nil {
			v, err = fit(r.name, v)
		}
		bad = first(bad, err)
		return v
	})
	return out, bad
}

// decodeArgs reads the options of a module. A single value goes to short.
func decodeArgs(n yaml.Node, short *string, into any) error {
	if n.Kind == yaml.ScalarNode && n.Tag != "!!null" && short != nil {
		*short = n.Value
		return nil
	}
	if n.Kind != yaml.MappingNode {
		return errors.New("invalid options")
	}
	// Decoding a node does not refuse unknown fields; decoding text does.
	raw, err := yaml.Marshal(&n)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(strings.NewReader(string(raw)))
	dec.KnownFields(true)
	if err := dec.Decode(into); err != nil {
		// The line is of this piece; who calls knows the one of the file.
		return errors.New(ofPiece.ReplaceAllString(plain(err).Error(), ""))
	}
	return nil
}

func (sc scope) has(name string) bool {
	_, ok := sc.vars[name]
	_, saved := sc.saved[name]
	return ok || saved
}

// expandAll is for short options, that no shell reads.
func expandAll(sc scope, fields ...*string) error {
	for _, f := range fields {
		if m := shellName.FindStringSubmatch(*f); m != nil {
			if ours := sc.meant(m[1]); ours != "" {
				return wrongBraces(ours)
			}
		}
		v, err := sc.expand(*f)
		if err != nil {
			return err
		}
		*f = v
	}
	return nil
}

type runArgs struct {
	Script   string `yaml:"script" help:"The commands. Stops at the first one that fails."`
	Creates  string `yaml:"creates" help:"Does not run if this path already exists on the host."`
	ReadOnly bool   `yaml:"read_only" help:"It only looks and changes nothing, so --check runs it too."`
}

func buildRun(_ *builder, n yaml.Node, sc scope, out *proto.Step) error {
	var a runArgs
	if err := decodeArgs(n, &a.Script, &a); err != nil {
		return err
	}
	if err := expandAll(sc, &a.Creates); err != nil {
		return err
	}
	if strings.TrimSpace(a.Script) == "" {
		return errors.New("missing the script")
	}
	if a.ReadOnly && a.Creates != "" {
		return errors.New("what is read_only does not create anything")
	}
	ready, err := sc.script(a.Script, "_capiops_")
	if err != nil {
		return err
	}
	if out.Name == "" {
		out.Name = firstLine(a.Script)
	}
	maps.Copy(out.Env, ready.env)
	out.Run = &proto.Run{Script: ready.text, Creates: a.Creates, ReadOnly: a.ReadOnly, Fields: ready.fields}
	if ready.text != a.Script {
		out.Run.Shown = a.Script
	}
	return nil
}

type copyArgs struct {
	From       string `yaml:"from" ref:"file" help:"A file from files/. Required."`
	To         string `yaml:"to" help:"Full path on the host. Required."`
	Vars       bool   `yaml:"vars" help:"Replaces each ${{ name }} inside the file."`
	attributes `yaml:",inline"`
}

func buildCopy(b *builder, n yaml.Node, sc scope, out *proto.Step) error {
	var a copyArgs
	if under(n, "content").Kind != 0 {
		return errors.New("copy takes a file from files/. To write the text here, use `file: { path: /x, content: ..., state: present }`")
	}
	if err := decodeArgs(n, nil, &a); err != nil {
		return err
	}
	if err := errors.Join(sc.local(&a.From), expandAll(sc, &a.To)); err != nil {
		return err
	}
	if !filepath.IsAbs(a.To) || strings.HasSuffix(a.To, "/") {
		return errors.New("`to` must be the full path of the file, starting with /")
	}
	if a.From == "" {
		return errors.New("missing `from`: the name of a file in files/")
	}
	file, err := b.open(sc, a.From)
	if err != nil {
		return err
	}
	if a.Vars {
		content, err := b.project.readFile(sc.dir, a.From)
		if err != nil {
			return err
		}
		if made(content).sum != file.sum {
			return fmt.Errorf("file %s changed just now: run it again", a.From)
		}
		text, err := sc.text(string(content))
		if err != nil {
			return fmt.Errorf("%s: %w", a.From, err)
		}
		file = made([]byte(text))
	}
	attrs, err := a.build(sc)
	if err != nil {
		return err
	}
	name(out, a.To)
	out.Copy = &proto.Copy{To: a.To, SHA256: b.keep(file), Attributes: attrs}
	return nil
}

// find is where a file is, when who runs the task may take it.
func (p *Project) find(dir, from string) (string, error) {
	if p.Confined && !ours(dir, from) {
		return "", fmt.Errorf("file %s: only an admin takes a file from outside of files/", from)
	}
	return findFile(dir, from)
}

func (p *Project) readFile(dir, from string) ([]byte, error) {
	path, err := p.find(dir, from)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// ours says whether what findFile would find is of the project, without what is
// hidden in it, like the vault. A link cannot lead out of it.
func ours(dir, from string) bool {
	for _, at := range []string{filepath.Join(dir, "files"), dir} {
		if !filepath.IsLocal(from) || at == dir && strings.Contains("/"+filepath.ToSlash(filepath.Clean(from)), "/.") {
			return false
		}
		root, err := os.OpenRoot(at)
		if err != nil {
			continue
		}
		_, err = root.Stat(from)
		_ = root.Close()
		if err == nil {
			return true
		}
		if _, err := os.Stat(filepath.Join(at, from)); err == nil {
			return false // it is there, and it is a link to outside
		}
	}
	return true // it does not exist, and findFile says so
}

// findFile looks in files/ and then beside it, inside the project or module.
func findFile(dir, from string) (string, error) {
	path := from
	if !filepath.IsAbs(from) {
		path = filepath.Join(dir, "files", from)
		if _, err := os.Stat(path); err != nil {
			path = filepath.Join(dir, from)
		}
	}
	info, err := os.Stat(path)
	switch {
	case err != nil:
		return "", fmt.Errorf("file %s not found in files/", from)
	case info.IsDir():
		return "", fmt.Errorf("%s is a directory, and copy takes one file at a time", from)
	case info.Size() > maxFile:
		return "", fmt.Errorf("%s is larger than 100 MB", from)
	}
	return path, nil
}

func firstLine(s string) string {
	line, _, more := strings.Cut(strings.TrimSpace(s), "\n")
	r := []rune(line)
	if len(r) > 60 {
		r, more = r[:60], true
	}
	if more {
		return string(r) + " …"
	}
	return string(r)
}
