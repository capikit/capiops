package project

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"reflect"
	"slices"
	"strings"
)

// Schema says what can be written in a place of a file. It is made from the
// same types that read the files, so it cannot be different from them.
type Schema struct {
	Fields []Field  // the known keys
	Each   *Schema  // what is under each key, when the names are free
	Item   *Schema  // what is in a list
	Values []string // the simple values that make sense
	Ref    string   // "target", "group", "file", "secret" or "access": names of the project
	Step   bool     // the fields are options and modules, of which there is only one
}

type Field struct {
	Name   string
	Help   string
	Module bool
	Off    bool              // a module that is disabled
	Dir    string            // of modules/, for one of the project
	Part   string            // of that module, when it has them
	Whole  string            // the help of that module
	Gives  map[string]string // what save_as keeps
	Need   bool              // it has to be given
	Schema *Schema
}

// Field is the one with a name. A module can be written in more than one way.
func (s *Schema) Field(name string) *Field {
	if s.Step {
		name = ModuleName(name)
	}
	for i := range s.Fields {
		if s.Fields[i].Name == name {
			return &s.Fields[i]
		}
	}
	return nil
}

// SchemaOf is for a file of the project, or nil. p can be nil, and then the
// modules of the project are left out.
func SchemaOf(p *Project, name string) *Schema {
	switch {
	case name == HostsFile:
		return p.schema(reflect.TypeFor[hostsDoc](), "")
	case hostFile.MatchString(name) || p != nil && IsHosts(p.Dir, name):
		return p.schema(reflect.TypeFor[moreHostsDoc](), "")
	case name == ModulesFile:
		return p.schema(reflect.TypeFor[modulesDoc](), "")
	case taskFile.MatchString(name) || templateFile.MatchString(name) || p != nil && IsTask(p.Dir, name):
		return p.schema(reflect.TypeFor[[]Task](), "")
	case IsModule("", name) || p != nil && IsModule(p.Dir, name):
		return p.schema(reflect.TypeFor[Module](), "")
	}
	return nil
}

// IsModule says whether it is the module.yaml of a module.
func IsModule(dir, name string) bool {
	if ok, _ := path.Match("modules/*/module.yaml", name); ok || dir == "" {
		return ok
	}
	return path.Base(name) == "module.yaml" && slices.Contains(ModuleDirs(dir)[1:], path.Dir(path.Dir(name)))
}

func (p *Project) schema(t reflect.Type, tag reflect.StructTag) *Schema {
	s := &Schema{Ref: tag.Get("ref")}
	if v := tag.Get("values"); v != "" {
		s.Values = strings.Split(v, ",")
	}
	switch t {
	case reflect.TypeFor[Vars]():
		return &Schema{Each: &Schema{}}
	case reflect.TypeFor[Loop]():
		return &Schema{Ref: "loop"}
	case reflect.TypeFor[SecretRef]():
		return &Schema{Ref: "secret"}
	case reflect.TypeFor[Credential]():
		return &Schema{Ref: "access"}
	case reflect.TypeFor[List]():
		s.Item = &Schema{Ref: s.Ref, Values: s.Values}
		return s
	case reflect.TypeFor[Step]():
		return p.stepSchema()
	}
	switch t.Kind() {
	case reflect.Pointer:
		return p.schema(t.Elem(), tag)
	case reflect.Bool:
		if s.Values == nil {
			s.Values = []string{"true", "false"}
		}
	case reflect.Map:
		s.Each = p.schema(t.Elem(), "")
	case reflect.Slice:
		s.Item = p.schema(t.Elem(), tag)
	case reflect.Struct:
		s.Fields = p.fields(t)
	}
	return s
}

func (p *Project) fields(t reflect.Type) (out []Field) {
	for i := range t.NumField() {
		f := t.Field(i)
		name, option, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		switch {
		case option == "inline":
			out = append(out, p.fields(f.Type)...)
		case name != "" && name != "-":
			out = append(out, Field{Name: name, Help: f.Tag.Get("help"), Schema: p.schema(f.Type, f.Tag)})
		}
	}
	return out
}

// ModuleFields are the modules that a step can use, with their options.
func (p *Project) ModuleFields() (out []Field) {
	for _, f := range p.stepSchema().Fields {
		if f.Module {
			out = append(out, f)
		}
	}
	return out
}

func (p *Project) stepSchema() *Schema {
	s := &Schema{Step: true}
	for _, name := range BuiltIn() {
		m := builtIns[name]
		one := p.schema(reflect.TypeOf(m.args), "")
		if name == "task" {
			one.Ref = "task" // task: install nginx
		}
		s.Fields = append(s.Fields, Field{Name: name, Help: m.help, Module: true, Schema: one})
	}
	if p != nil {
		origins, _ := p.Installed()
		for _, name := range p.Modules() {
			f := Field{Name: OwnPrefix + name, Help: "A module of this project.", Module: true, Off: origins[name].Disabled, Dir: name, Schema: &Schema{}}
			m, err := p.look(name)
			if err != nil {
				s.Fields = append(s.Fields, f)
				continue
			}
			f.Help = cmp.Or(Plain(m.Description), f.Help)
			if len(m.Parts) == 0 {
				s.Fields = append(s.Fields, f.with(Part(m.Whole)))
			}
			for _, part := range slices.Sorted(maps.Keys(m.Parts)) {
				one := f
				all, _ := m.Part(part)
				one.Name, one.Part, one.Whole, one.Help = f.Name+"."+part, part, f.Help, cmp.Or(Plain(all.Description), f.Help)
				s.Fields = append(s.Fields, one.with(all))
			}
		}
	}
	s.Fields = append(s.Fields, p.fields(reflect.TypeFor[Step]())...)
	return s
}

// with has the options of a module, or of one part of it.
func (f Field) with(p Part) Field {
	f.Schema, f.Gives = &Schema{}, p.Returns
	for _, k := range slices.Sorted(maps.Keys(p.Params)) {
		param := p.Params[k]
		s := &Schema{Values: param.Values}
		if param.Type == "bool" && s.Values == nil {
			s.Values = []string{"true", "false"}
		}
		f.Schema.Fields = append(f.Schema.Fields, Field{Name: k, Help: param.help(), Need: param.Required && param.Default == nil, Schema: s})
	}
	return f
}

func (p Param) help() string {
	out := p.Description
	if out != "" && !strings.HasSuffix(out, ".") {
		out += "."
	}
	switch {
	case p.Default != nil && *p.Default != "":
		out += fmt.Sprintf(" Default: %q.", *p.Default)
	case p.Required:
		out += " Required."
	}
	return Plain(out)
}
