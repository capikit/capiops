package project

import (
	"fmt"
	"path"
	"reflect"
	"sort"
	"strings"
)

// Schema says what can be written in a place of a file. It is made from the
// same types that read the files, so it cannot be different from them.
type Schema struct {
	Fields []Field  // the known keys
	Each   *Schema  // what is under each key, when the names are free
	Item   *Schema  // what is in a list
	Values []string // the simple values that make sense
	Ref    string   // "target", "group", "file" or "secret": names of the project
	Step   bool     // the fields are options and modules, of which there is only one
}

type Field struct {
	Name   string
	Help   string
	Module bool
	Off    bool // a module that is disabled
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
	case name == ModulesFile:
		return p.schema(reflect.TypeFor[modulesDoc](), "")
	case taskFile.MatchString(name) || templateFile.MatchString(name) || p != nil && IsTask(p.Dir, name):
		return p.schema(reflect.TypeFor[[]Task](), "")
	case IsModule(name):
		return p.schema(reflect.TypeFor[Module](), "")
	}
	return nil
}

// IsModule says whether it is the module.yaml of a module.
func IsModule(name string) bool {
	ok, _ := path.Match("modules/*/module.yaml", name)
	return ok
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
			f := Field{Name: OwnPrefix + name, Help: "A module of this project.", Module: true, Off: origins[name].Disabled, Schema: &Schema{}}
			if m, err := p.look(name); err == nil {
				if about := Plain(m.Description); about != "" {
					f.Help = about
				}
				for k, param := range m.Params {
					f.Schema.Fields = append(f.Schema.Fields, Field{Name: k, Help: param.help(), Schema: &Schema{}})
				}
				sort.Slice(f.Schema.Fields, func(i, j int) bool { return f.Schema.Fields[i].Name < f.Schema.Fields[j].Name })
			}
			s.Fields = append(s.Fields, f)
		}
	}
	s.Fields = append(s.Fields, p.fields(reflect.TypeFor[Step]())...)
	return s
}

func (p Param) help() string {
	out := p.Description
	switch {
	case p.Default != nil && *p.Default != "":
		out += fmt.Sprintf(" Default: %q.", *p.Default)
	case p.Required:
		out += " Required."
	}
	return Plain(out)
}
