package app

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/project"
)

// Module is what a step can use or, with available, could.
type Module struct {
	Name    string   `json:"name"` // as a step writes it: file, or module.mine for one of the project
	BuiltIn bool     `json:"built_in"`
	Help    string   `json:"help"`
	Options []Option `json:"options,omitempty"`
	Returns []Given  `json:"returns,omitempty"` // what save_as keeps
	Parts   []Part   `json:"parts,omitempty"`   // when it has them, a step uses one of these and not the module
	ModuleState
}

// Part is one of the things that a module looks after.
type Part struct {
	Name    string   `json:"name"` // as a step writes it: module.mine.part
	Help    string   `json:"help"`
	Options []Option `json:"options,omitempty"`
	Returns []Given  `json:"returns,omitempty"`
}

// Given is something that a module gives back.
type Given struct {
	Name string `json:"name"`
	Help string `json:"help"`
}

type Option struct {
	Name     string   `json:"name"`
	Help     string   `json:"help"`
	Values   []string `json:"values,omitempty"` // the ones that make sense, when they are few
	Required bool     `json:"required,omitempty"`
}

// modulesOf are the ones of a project or, without one, what is the same in all.
func modulesOf(p *project.Project, states map[string]ModuleState) []Module {
	out := []Module{}
	for _, f := range p.ModuleFields() {
		one := Part{Name: f.Name, Help: f.Help}
		for _, o := range f.Schema.Fields {
			one.Options = append(one.Options, Option{Name: o.Name, Help: o.Help, Values: o.Schema.Values, Required: o.Need || strings.Contains(o.Help, "Required.")})
		}
		for _, name := range slices.Sorted(maps.Keys(f.Gives)) {
			one.Returns = append(one.Returns, Given{name, project.Plain(f.Gives[name])})
		}
		own, last := f.Dir != "", len(out)-1
		if f.Part != "" && last >= 0 && out[last].Name == project.OwnPrefix+f.Dir {
			out[last].Parts = append(out[last].Parts, one)
			continue
		}
		m := Module{Name: f.Name, BuiltIn: !own, Help: f.Help, Options: one.Options, Returns: one.Returns, ModuleState: ModuleState{Source: BuiltIn}}
		if f.Part != "" {
			m.Name, m.Help, m.Options, m.Returns, m.Parts = project.OwnPrefix+f.Dir, f.Whole, nil, nil, []Part{one}
		}
		if own {
			m.ModuleState = states[f.Dir]
			delete(states, f.Dir)
		}
		out = append(out, m)
	}
	for dir, x := range states { // the ones with no files here
		out = append(out, Module{Name: project.OwnPrefix + dir, Help: x.About, ModuleState: x})
	}
	slices.SortStableFunc(out, func(a, b Module) int {
		if a.BuiltIn != b.BuiltIn {
			return map[bool]int{true: -1, false: 1}[a.BuiltIn]
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return out
}
