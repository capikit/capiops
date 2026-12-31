package lang

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/data"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/secret"
	"go.yaml.in/yaml/v3"
)

// File is an open file, with the text of the editor.
type File struct {
	Dir     string // of the project
	Name    string // inside it, like tasks/site.yaml
	Lines   []string
	Secrets []secret.About // what the vault has, without what is secret

	row int // of the cursor
}

func Open(dir, name, text string, secrets []secret.About) *File {
	return &File{Dir: dir, Name: name, Lines: strings.Split(text, "\n"), Secrets: secrets}
}

// Item is one suggestion. It takes the place of the last Replace bytes.
type Item struct {
	Filter  string // what is compared with what was typed, if not the label
	Label   string
	Detail  string
	Source  string // where a module comes from
	Insert  string // $0 is where the cursor goes
	Replace int
	After   int // bytes after the cursor that it also replaces
	Kind    Kind
}

type Kind int

const (
	Option Kind = iota
	Module
	Value
	Variable
	Host
	FileName
)

func (f *File) schema() (*project.Project, *project.Schema) {
	p, err := project.Load(f.Dir)
	if err != nil {
		p = &project.Project{Dir: f.Dir} // it still has its modules
	}
	if f.Name == config.File {
		s := &project.Schema{}
		for _, o := range config.Options(config.Project) {
			field := project.Field{Name: o.Name, Help: o.Help + ". Default: " + fmt.Sprintf("%q.", o.Default), Schema: &project.Schema{Values: []string{o.Default}}}
			if o.Values != nil {
				field.Schema.Values = o.Values
			}
			if strings.HasSuffix(o.Name, "_dirs") {
				field.Schema.Values = nil
			}
			s.Fields = append(s.Fields, field)
		}
		return p, s
	}
	return p, project.SchemaOf(p, f.Name)
}

var (
	openReference = regexp.MustCompile(`\$\{(\{?)(\s*)([a-z0-9_.]*)$`)
	inReference   = regexp.MustCompile(`\$\{\{\s*$`)
	insideBraces  = regexp.MustCompile(`\$\{\{[^{}]*$`)
	afterPipe     = regexp.MustCompile(`\|\s*([a-z]*)$`)
	inCondition   = regexp.MustCompile(`\$\{\{\s*(?:for\s+[a-z0-9_]+\s+in|(?:else\s+)?if)\s(?:[^{}]*\s)?([a-z0-9_.]*)$`)
	textBlock     = regexp.MustCompile(`\$\{\{\s*(for|if|end)\b(?:\s+([a-z0-9_]+)\s+in\s+([^{}]*))?[^{}]*\}\}`)
	loop          = regexp.MustCompile(`^([a-z0-9_]+)\s+in\s+(.*)$`)
	wordEnd       = regexp.MustCompile(`[^\s,\["']*$`)
)

// Complete says what can be written at a column (in bytes) of a line.
func (f *File) Complete(row, col int) (out []Item) {
	f.row = row
	at, ok := find(f.Lines, row, col)
	if !ok {
		return nil
	}
	// The editor may have already closed the braces: take their place.
	closed := func(open string) int {
		rest := f.Lines[row][col:]
		braces := strings.TrimLeft(rest, " ")
		if n := strings.Count(open, "{"); n > 0 && strings.HasPrefix(braces, strings.Repeat("}", n)) {
			return len(rest) - len(braces) + n
		}
		return 0
	}
	p, root := f.schema()
	if insideBraces.MatchString(at.typed) {
		if m := afterPipe.FindStringSubmatch(at.typed); m != nil {
			return functions(m[1])
		}
		if m := inCondition.FindStringSubmatch(at.typed); m != nil {
			for name, about := range f.variables(p) {
				out = append(out, Item{Label: name, Detail: about, Insert: escape(name), Replace: len(m[1]), Kind: Variable})
			}
			return sorted(out)
		}
	}
	if m := openReference.FindStringSubmatch(at.typed); m != nil {
		for name, about := range f.variables(p) {
			out = append(out, reference(name, about, m, closed(m[0])))
		}
		for _, s := range f.Secrets {
			for _, ref := range s.Refs() {
				out = append(out, reference("vault."+ref, aboutSecret(s, ref), m, closed(m[0])))
			}
		}
		return sorted(out)
	}
	if at.script != "" {
		return nil
	}
	here := under(root, at.path)
	if here == nil {
		return nil
	}
	if at.key != "" {
		field := here.Field(at.key)
		s := here.Each
		if field != nil {
			s = field.Schema
		}
		if s == nil {
			return nil
		}
		return f.values(p, s, at.typed)
	}
	if here == root && here.Item != nil {
		if strings.TrimSpace(f.Lines[row]) != strings.TrimSpace(at.typed) {
			return nil
		}
		return []Item{{Label: "- name", Detail: "A new task.", Insert: "- name: $0", Replace: len(at.typed), Kind: Option}}
	}
	if len(here.Fields) == 0 && here.Each == nil {
		return f.values(p, here, at.typed)
	}
	return f.keys(here, at, row)
}

func (f *File) keys(here *project.Schema, at place, row int) (out []Item) {
	hasModule := false
	for _, k := range at.beside {
		if m := here.Field(k); m != nil && m.Module {
			hasModule = true
		}
	}
	after := ""
	if at.indent >= 0 {
		line := f.Lines[row]
		after = "\n" + strings.Repeat(" ", max(at.indent-(len(line)-len(strings.TrimLeft(line, " "))), 0)+2)
	}
	// A step starts with its name: a module that is chosen first brings it.
	named := ""
	if here.Step && after != "" && strings.HasPrefix(strings.TrimSpace(f.Lines[row]), "-") && !slices.Contains(at.beside, "name") {
		named = "name: $0" + after[:len(after)-2]
	}
	// With its prefix, a module is the only thing that can be there. It takes the
	// place of the prefix too: for an editor a dot ends a word, and it would be
	// written twice.
	core := here.Step && strings.HasPrefix(at.typed, project.CorePrefix)
	mine := here.Step && strings.HasPrefix(at.typed, project.OwnPrefix)
	for _, k := range here.Fields {
		own := k.Dir != ""
		if slices.Contains(at.beside, k.Name) || k.Module && hasModule || core && (!k.Module || own) || mine && (!k.Module || !own) {
			continue
		}
		name := k.Name
		if core {
			name = project.CorePrefix + name
		}
		item := Item{Label: name, Detail: k.Help, Insert: name + ": $0", Replace: len(at.typed), Kind: Option}
		if k.Module {
			item.Kind, item.Source = Module, map[bool]string{true: "of this project", false: "built in"}[own]
			if k.Off {
				item.Source = "disabled"
			}
		}
		s := k.Schema
		switch {
		case k.Name == "run" && here.Step && after != "":
			item.Insert = name + ": |" + after + "$0"
		case after == "":
		case s.Item != nil && len(s.Item.Fields) > 0:
			item.Insert = name + ":" + after + "- $0"
		case s.Each != nil || len(s.Fields) > 0:
			item.Insert = name + ":" + after + "$0"
		case k.Module: // without options
			item.Insert = name + ":$0"
		}
		if named != "" && k.Module {
			item.Insert = named + strings.Replace(item.Insert, "$0", "", 1)
		}
		out = append(out, item)
	}
	return out
}

func (f *File) values(p *project.Project, s *project.Schema, typed string) (out []Item) {
	word := wordEnd.FindString(typed)
	add := func(label, detail string, kind Kind) {
		out = append(out, Item{Label: label, Detail: detail, Insert: escape(label), Replace: len(word), Kind: kind})
	}
	for _, v := range s.Values {
		if v != "" {
			add(v, "", Value)
		}
	}
	switch s.Ref {
	case "loop":
		if m := loop.FindStringSubmatch(strings.TrimLeft(typed, `"' `)); m != nil && !strings.HasPrefix(m[2], "[") {
			if m := afterPipe.FindStringSubmatch(typed); m != nil {
				return functions(m[1])
			}
			all := f.variables(p)
			for _, name := range slices.Sorted(maps.Keys(all)) {
				if root, _, _ := strings.Cut(name, "."); root != m[1] {
					add(name, all[name], Variable)
				}
			}
		}
	case "target":
		add("all", "every host", Host)
		if p.IsHere(project.Here) {
			add(project.Here, "this computer, without SSH", Host)
		}
		for _, g := range slices.Sorted(maps.Keys(p.Groups)) {
			add(g, "group", Host)
		}
		for _, h := range slices.Sorted(maps.Keys(p.Hosts)) {
			add(h, p.Hosts[h].Address, Host)
		}
	case "group":
		for _, g := range slices.Sorted(maps.Keys(p.Groups)) {
			add(g, "group", Host)
		}
	case "step":
		for _, name := range f.named() {
			add(name, "step of this file", Value)
		}
	case "task":
		here := f.tasks()
		from, to := f.around()
		for _, name := range slices.Sorted(maps.Keys(here)) {
			if here[name] < from || here[name] >= to { // it cannot use itself
				add(name, "task of this file", Value)
			}
		}
		for _, t := range p.Tasks() {
			if t.Name != "" && t.File != f.Name {
				add(t.Name, t.File, Value)
			}
		}
	case "secret":
		for _, s := range f.Secrets {
			for _, ref := range s.Refs() {
				if _, field := secret.Split(ref); field == "" || s.Hides(field) {
					add("${{ vault."+ref+" }}", aboutSecret(s, ref), Variable)
				}
			}
		}
	case "access":
		for _, s := range f.Secrets {
			if s.ForAccess() == nil {
				add(s.Name, strings.TrimSpace("credential of the vault, "+string(s.Kind)+" "+s.Public[secret.User]), Value)
			}
		}
	case "file":
		root := filepath.Join(project.Around(f.Dir, f.Name), "files")
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && len(out) < 500 {
				if rel, err := filepath.Rel(root, path); err == nil {
					add(filepath.ToSlash(rel), "", FileName)
				}
			}
			return nil
		})
	}
	return out
}

// variables are the ones that this file can use, each with its value or where
// it comes from.
func (f *File) variables(p *project.Project) map[string]string {
	out := map[string]string{}
	for _, v := range project.HostValues {
		out["host."+v.Name] = v.Help
	}
	values := map[string][]string{}
	for _, name := range slices.Sorted(maps.Keys(p.Hosts)) {
		for k, v := range p.VarsFor(p.Hosts[name]) {
			if !strings.HasPrefix(k, "host.") && !slices.Contains(values[k], v) {
				values[k] = append(values[k], v)
			}
		}
	}
	for k, v := range values {
		if len(v) > 3 {
			v = append(v[:3], "…")
		}
		out[k] = strings.Join(v, ", ")
	}
	// The ones of this file, by its lines, because it can be half written.
	block := map[bool]string{true: "params", false: "vars"}[project.IsModule(f.Dir, f.Name)]
	fields := map[string][]string{} // of the items of each list
	loops := map[string]string{}
	from, to := f.around()
	eachKey(f.Lines, func(row int, path []string, name, value string) {
		if row < from || row >= to { // one task does not see the variables of another
			return
		}
		path = inTask(path)
		switch n := len(path); {
		case n == 1 && path[0] == block:
			if block == "params" || value == "" {
				value = "from this file"
			}
			out[name] = value
		case n > 2 && path[0] == "vars" && path[n-1] == "-" && !slices.Contains(path[:n-1], "-"):
			list := strings.Join(path[1:n-1], ".")
			fields[list] = append(fields[list], name)
		case n > 1 && path[0] == "vars" && block == "vars" && !slices.Contains(path, "-"):
			if value == "" {
				value = "from this file"
			}
			out[strings.Join(append(slices.Clone(path[1:]), name), ".")] = value
		case n == 2 && name == "save_as":
			if v := simple.FindString(value); v != "" {
				out["saved."+v] = "Saved by a step."
			}
		case n == 2 && name == "for":
			if m := loop.FindStringSubmatch(value); m != nil {
				loops[m[1]] = strings.TrimSpace(m[2])
			}
		}
	})
	maps.Copy(loops, f.textLoops(from))
	for name, list := range loops {
		list, _, _ = strings.Cut(list, "|")
		list = strings.TrimSpace(list)
		of := fields[list]
		if len(of) == 0 { // written right there, or a variable of the hosts
			for _, text := range append(values[list], list) {
				var items []map[string]any
				if yaml.Unmarshal([]byte(text), &items) == nil {
					for _, one := range items {
						of = slices.AppendSeq(of, maps.Keys(one))
					}
				}
			}
		}
		for _, k := range of { // only its fields have a value
			out[name+"."+k] = "of each item of " + list
		}
		if len(of) == 0 {
			out[name] = "each item of " + list
		}
	}
	for name, task := range f.kept(from, to) {
		for _, k := range f.gives(p, task) {
			out["saved."+name+"."+k] = "Given by the task " + task + "."
		}
	}
	return out
}

// textLoops are the loops of a text, like ${{ for s in servers }}, that are
// still open where the cursor is.
func (f *File) textLoops(from int) map[string]string {
	var open [][]string
	for _, l := range f.Lines[from:min(f.row, len(f.Lines))] {
		for _, m := range textBlock.FindAllStringSubmatch(l, -1) {
			if m[1] != "end" {
				open = append(open, m)
			} else if len(open) > 0 {
				open = open[:len(open)-1]
			}
		}
	}
	out := map[string]string{}
	for _, m := range open {
		if m[2] != "" {
			out[m[2]] = m[3]
		}
	}
	return out
}

// functions are the ones that go after a |, in the order of the guide.
func functions(typed string) (out []Item) {
	for _, fn := range data.Functions {
		out = append(out, Item{Label: fn.Name, Detail: fn.Help, Insert: escape(fn.Example), Replace: len(typed), Kind: Value})
	}
	return out
}

// kept are the steps of a task that keep what another one gives: the name of
// each save_as, and the one of the task or of the module.
func (f *File) kept(from, to int) map[string]string {
	out := map[string]string{}
	at, save, task := -1, "", ""
	end := func() {
		if save != "" && task != "" {
			out[save] = task
		}
		save, task = "", ""
	}
	eachKey(f.Lines, func(row int, path []string, name, value string) {
		path = inTask(path)
		if row < from || row >= to || len(path) < 2 || path[0] != "steps" {
			return
		}
		if len(path) == 2 && row != at && strings.HasPrefix(strings.TrimSpace(f.Lines[row]), "-") {
			end()
			at = row
		}
		switch {
		case len(path) == 2 && name == "save_as":
			save = value
		case len(path) == 2 && project.ModuleName(name) == "task" && value != "", len(path) == 3 && project.ModuleName(path[2]) == "task" && name == "name":
			task = value
		case len(path) == 2 && strings.HasPrefix(name, project.OwnPrefix):
			task = name
		}
	})
	end()
	return out
}

// gives are the names in the returns of a module or of a task, of this file or of
// another.
func (f *File) gives(p *project.Project, task string) (out []string) {
	if strings.HasPrefix(task, project.OwnPrefix) {
		for _, m := range p.ModuleFields() {
			if m.Name == task {
				out = slices.Sorted(maps.Keys(m.Gives))
			}
		}
		return out
	}
	start, here := f.tasks()[task]
	if !here {
		if t, err := p.Task(task); err == nil {
			out = slices.Sorted(maps.Keys(t.Returns))
		}
		return out
	}
	from, to := (&File{Name: f.Name, Lines: f.Lines, row: start}).around()
	eachKey(f.Lines, func(row int, path []string, name, _ string) {
		path = inTask(path)
		if row >= from && row < to && len(path) == 1 && path[0] == "returns" {
			out = append(out, name)
		}
	})
	return out
}

// inTask is a path without the list that every file of tasks is.
func inTask(path []string) []string {
	if len(path) > 0 && path[0] == "-" {
		return path[1:]
	}
	return path
}

func first(path []string) string {
	if len(path) == 0 {
		return ""
	}
	return path[0]
}

// around are the lines of the task where the cursor is: a file can have some.
func (f *File) around() (from, to int) {
	if project.IsModule(f.Dir, f.Name) {
		return 0, len(f.Lines)
	}
	from, to = f.row, f.row+1
	for from > 0 && !another(f.Lines[from]) {
		from--
	}
	for to < len(f.Lines) && !another(f.Lines[to]) {
		to++
	}
	return from, to
}

// named are the names of the steps before the cursor.
func (f *File) named() (out []string) {
	from, _ := f.around()
	eachKey(f.Lines, func(row int, path []string, name, value string) {
		path = inTask(path)
		if row >= from && row < f.row && name == "name" && value != "" && len(path) == 2 && path[0] == "steps" && !slices.Contains(out, value) {
			out = append(out, value)
		}
	})
	return out
}

// tasks are the ones of this file, with their lines.
func (f *File) tasks() map[string]int {
	out := map[string]int{}
	eachKey(f.Lines, func(row int, path []string, name, value string) {
		if len(path) == 1 && path[0] == "-" && name == "name" && value != "" {
			out[value] = row
		}
	})
	return out
}

var simple = regexp.MustCompile(`^[a-z_][a-z0-9_]*`)

// reference offers a variable for what openReference found.
func reference(name, about string, typed []string, after int) Item {
	text := "${{ " + name + " }}"
	i := Item{Label: text, Detail: about, Insert: escape(text), Replace: len(typed[0]), After: after, Kind: Variable}
	if typed[1] != "" {
		// The braces are there already. An editor compares only the last word
		// with the names, so only that is replaced.
		i.Filter, i.Replace, i.Insert = name, len(typed[3]), escape(name+" }}")
		if typed[2] == "" {
			i.Insert = " " + i.Insert
		}
	}
	return i
}

// escape keeps a $ from being a place of the snippet.
func escape(s string) string {
	return strings.NewReplacer(`\`, `\\`, "$", `\$`, "}", `\}`).Replace(s)
}

func sorted(items []Item) []Item {
	sort.Slice(items, func(i, j int) bool { return items[i].Label < items[j].Label })
	return items
}

// word is the name under the cursor.
func (f *File) word(row, col int) (text string, from, to int) {
	line := f.Lines[row]
	part := func(c byte) bool {
		return c == '_' || c == '-' || c == '.' || c == '/' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	from, to = col, col
	for from > 0 && part(line[from-1]) {
		from--
	}
	for to < len(line) && part(line[to]) {
		to++
	}
	return line[from:to], from, to
}

// Hover explains the name under the cursor, in Markdown.
func (f *File) Hover(row, col int) (text string, from, to int) {
	f.row = row
	name, from, to := f.word(row, col)
	if name == "" {
		return "", 0, 0
	}
	at, ok := find(f.Lines, row, from)
	if !ok {
		return "", 0, 0
	}
	p, root := f.schema()
	line := f.Lines[row]
	if insideBraces.MatchString(line[:from]) {
		if i := slices.IndexFunc(data.Functions, func(fn data.Function) bool { return fn.Name == name }); i >= 0 && strings.HasSuffix(strings.TrimSpace(line[:from]), "|") {
			fn := data.Functions[i]
			return fmt.Sprintf("**%s**: %s\n\n`| %s`", fn.Name, fn.Help, fn.Example), from, to
		}
		if ref, ok := strings.CutPrefix(name, "vault."); ok {
			one, field := secret.Split(ref)
			i := slices.IndexFunc(f.Secrets, func(s secret.About) bool { return s.Name == one })
			if i < 0 {
				return project.NoSecretError(one).Error(), from, to
			}
			if _, err := f.Secrets[i].Refer(field); err != nil {
				return project.Plain(err.Error()), from, to
			}
			return hoverSecret(f.Secrets[i], ref), from, to
		}
		all := f.variables(p)
		for part := name; part != ""; part = part[:max(strings.LastIndex(part, "."), 0)] { // release.assets.0
			if about, ok := all[part]; ok {
				return "**" + part + "**: " + about, from, to
			}
		}
		return "", 0, 0
	}
	if at.script != "" {
		return "", 0, 0
	}
	here := under(root, at.path)
	if here == nil {
		return "", 0, 0
	}
	if at.key == "" {
		if k := here.Field(name); k != nil && strings.HasPrefix(strings.TrimLeft(line[to:], `"' `), ":") {
			return describe(k), from, to
		}
	}
	ref := here
	if at.key != "" {
		if k := here.Field(at.key); k != nil {
			ref = k.Schema
		}
	}
	if about, ok := f.variables(p)[name]; ok && ref.Ref == "loop" {
		return "**" + name + "**: " + about, from, to
	}
	if ref.Ref == "access" {
		for _, s := range f.Secrets {
			if s.Name == name {
				if err := s.ForAccess(); err != nil {
					return err.Error(), from, to
				}
				return hoverSecret(s, ""), from, to
			}
		}
		if at.key != "" {
			return project.NoSecretError(name).Error(), from, to
		}
	}
	if ref.Ref == "target" || ref.Ref == "group" {
		if h, ok := p.Hosts[name]; ok {
			return fmt.Sprintf("**%s**: %s", name, h.Address), from, to
		}
		var in []string
		for _, h := range slices.Sorted(maps.Keys(p.Hosts)) {
			if name == "all" || slices.Contains(p.Hosts[h].Groups, name) {
				in = append(in, h)
			}
		}
		if len(in) > 0 {
			return fmt.Sprintf("**%s**: %s", name, strings.Join(in, ", ")), from, to
		}
	}
	return "", 0, 0
}

// aboutSecret is a short word on what a reference gives.
func aboutSecret(s secret.About, ref string) string {
	if _, field := secret.Split(ref); field != "" && !s.Hides(field) {
		return "from the vault, and not secret"
	}
	return "secret from the vault"
}

func hoverSecret(s secret.About, ref string) string {
	if _, field := secret.Split(ref); field != "" && !s.Hides(field) {
		return fmt.Sprintf("**%s**: from the vault, and not secret\n\n`%s`", ref, s.Public[field])
	}
	if ref != "" {
		return "Secret from the vault. The value is not shown here."
	}
	text := fmt.Sprintf("**%s**: a credential of the vault, of the kind %s.", s.Name, s.Kind)
	if user := s.Public[secret.User]; user != "" {
		text += " User: `" + user + "`."
	}
	return text
}

func describe(k *project.Field) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**%s**\n\n%s", k.Name, k.Help)
	if k.Off {
		fmt.Fprintf(&b, "\n\nIt is disabled in this project. To use it again: `cops module enable %s`", k.Dir)
	}
	if len(k.Schema.Values) > 0 {
		fmt.Fprintf(&b, "\n\nValues: `%s`", strings.Join(k.Schema.Values, "`, `"))
	}
	if k.Module && len(k.Schema.Fields) > 0 {
		b.WriteString("\n")
		for _, o := range k.Schema.Fields {
			fmt.Fprintf(&b, "\n- `%s`: %s", o.Name, o.Help)
		}
	}
	if len(k.Gives) > 0 {
		b.WriteString("\n\nWith save_as it gives:\n")
		for _, name := range slices.Sorted(maps.Keys(k.Gives)) {
			fmt.Fprintf(&b, "\n- `%s`: %s", name, project.Plain(k.Gives[name]))
		}
	}
	return b.String()
}

// Definition is the file, and the line from 0, where the name under the cursor
// comes from.
func (f *File) Definition(row, col int) (file string, line int, ok bool) {
	f.row = row
	name, from, _ := f.word(row, col)
	at, found := find(f.Lines, row, from)
	if name == "" || !found {
		return "", 0, false
	}
	p, root := f.schema()
	inHosts := func(look func(file string) (string, int, bool)) (string, int, bool) {
		for _, name := range project.HostFiles(f.Dir) {
			if file, line, ok := look(project.Path(f.Dir, name)); ok {
				return file, line, true
			}
		}
		return "", 0, false
	}
	before := f.Lines[row][:from]
	variable := func() (string, int, bool) {
		start, end := f.around()
		for i, l := range f.Lines {
			if i < start || i >= end {
				continue
			}
			ts, _, _ := tokens(l)
			if len(ts) > 0 && ts[len(ts)-1].name == name {
				if own, ok := find(f.Lines, i, ts[len(ts)-1].col); ok && slices.Contains([]string{"vars", "params"}, first(inTask(own.path))) {
					return project.Path(f.Dir, f.Name), i, true
				}
			}
		}
		return inHosts(func(file string) (string, int, bool) { return inFile(file, name, "vars") })
	}
	if insideBraces.MatchString(before) {
		return variable()
	}
	here := under(root, at.path)
	if here == nil || at.script != "" {
		return "", 0, false
	}
	if at.key == "" {
		if k := here.Field(name); k != nil && k.Module {
			if k.Dir == "" { // one of the project can have the same name
				return "", 0, false
			}
			file := filepath.Join(project.Path(f.Dir, p.ModulePath(k.Dir)), "module.yaml")
			_, err := os.Stat(file)
			return file, 0, err == nil
		}
	}
	ref := here
	if at.key != "" {
		k := here.Field(at.key)
		if k == nil {
			return "", 0, false
		}
		ref = k.Schema
	}
	switch ref.Ref {
	case "loop":
		return variable()
	case "task":
		_, value, _ := tokens(f.Lines[row])
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if line, ok := f.tasks()[value]; ok {
			return project.Path(f.Dir, f.Name), line, true
		}
		for _, t := range p.Tasks() {
			if t.Name == value {
				return project.Path(f.Dir, t.File), t.Line - 1, true
			}
		}
	case "file":
		file := filepath.Join(project.Around(f.Dir, f.Name), "files", filepath.FromSlash(name))
		_, err := os.Stat(file)
		return file, 0, err == nil
	case "target", "group":
		if _, ok := p.Hosts[name]; ok {
			return inHosts(func(file string) (string, int, bool) { return inFile(file, name, "hosts") })
		}
		if file, line, ok := inHosts(func(file string) (string, int, bool) { return inFile(file, name, "groups") }); ok {
			return file, line, true
		}
		return inHosts(func(file string) (string, int, bool) { return firstWith(file, name) }) // a group can exist only in its servers
	}
	return "", 0, false
}

func firstWith(file, name string) (string, int, bool) {
	b, err := os.ReadFile(file)
	if err != nil {
		return "", 0, false
	}
	word := regexp.MustCompile(`groups:.*[\s\[,"']` + regexp.QuoteMeta(name) + `([\s\],"']|$)`)
	for i, l := range strings.Split(string(b), "\n") {
		if !blank(l) && word.MatchString(l) {
			return file, i, true
		}
	}
	return "", 0, false
}

// inFile finds a key that is right under another one.
func inFile(file, name, parent string) (string, int, bool) {
	b, err := os.ReadFile(file)
	if err != nil {
		return "", 0, false
	}
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		ts, _, _ := tokens(l)
		if len(ts) == 0 || blank(l) || ts[len(ts)-1].name != name {
			continue
		}
		if at, ok := find(lines, i, ts[len(ts)-1].col); ok && len(at.path) > 0 && at.path[len(at.path)-1] == parent {
			return file, i, true
		}
	}
	return "", 0, false
}
