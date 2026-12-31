package api

import (
	"cmp"
	"context"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/project"
)

// Module is what a step can use or, with available, could.
type Module struct {
	Name    string   `json:"name"` // as a step writes it: file, or module.mine for one of the project
	BuiltIn bool     `json:"built_in"`
	Help    string   `json:"help"`
	Options []Option `json:"options,omitempty"`
	app.ModuleState
}

type Option struct {
	Name     string   `json:"name"`
	Help     string   `json:"help"`
	Values   []string `json:"values,omitempty"` // the ones that make sense, when they are few
	Required bool     `json:"required,omitempty"`
}

// ModuleNames are official modules. One can have the version, as in
// firewall@1.0.0.
type ModuleNames struct {
	Names []string `json:"names"`
}

// ModuleUse says whether the tasks can use a module.
type ModuleUse struct {
	Disabled bool `json:"disabled"`
}

// modulesOf are the ones of a project or, without one, what is the same in all.
func modulesOf(p *project.Project, states map[string]app.ModuleState) []Module {
	out := []Module{}
	for _, f := range p.ModuleFields() {
		dir, own := project.OwnModule(f.Name)
		m := Module{Name: f.Name, BuiltIn: !own, Help: f.Help, ModuleState: app.ModuleState{Source: app.BuiltIn}}
		if own {
			m.ModuleState = states[dir]
			delete(states, dir)
		}
		for _, o := range f.Schema.Fields {
			m.Options = append(m.Options, Option{Name: o.Name, Help: o.Help, Values: o.Schema.Values, Required: strings.Contains(o.Help, "Required.")})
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

func (s *server) modules() {
	on := s.on
	on("GET "+inProject+"/modules", func(r *http.Request) (any, error) {
		a := at(r)
		p, err := a.Project()
		if err != nil {
			return nil, app.Invalid(err)
		}
		var list *official.List
		if r.FormValue("available") == "true" {
			l, err := s.home.Official(r.Context())
			if err != nil {
				return nil, err
			}
			list = &l
		}
		states, err := a.ModuleStates(p, list)
		if err != nil {
			return nil, err
		}
		return modulesOf(p, states), nil
	})
	on("GET /modules", func(r *http.Request) (any, error) {
		var states map[string]app.ModuleState
		if r.FormValue("available") == "true" {
			l, err := s.home.Official(r.Context())
			if err != nil {
				return nil, err
			}
			states = s.home.ToInstall(l)
		}
		return modulesOf(nil, states), nil
	})
	bring := func(update bool) func(*http.Request) (any, error) {
		return func(r *http.Request) (any, error) {
			var in ModuleNames
			if err := read(r, &in); err != nil {
				return nil, err
			}
			return at(r).OfficialModules(r.Context(), app.ModuleAsk{Names: in.Names, Update: update})
		}
	}
	on("POST "+inProject+"/modules", bring(false))
	on("POST "+inProject+"/modules/update", bring(true))
	on("POST "+inProject+"/modules/file", s.moduleFile)
	on("PUT "+inProject+"/modules/{name}", func(r *http.Request) (any, error) {
		var in ModuleUse
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, at(r).DisableModule(r.Context(), param(r, "name"), in.Disabled)
	})
	on("DELETE "+inProject+"/modules/{name}", func(r *http.Request) (any, error) {
		return nil, at(r).DeleteModule(r.Context(), param(r, "name"))
	})
}

// moduleFile reads a form, with the file at the end, as restore does.
func (s *server) moduleFile(r *http.Request) (any, error) {
	said, file, err := form(r)
	if err != nil {
		return nil, err
	}
	ask := app.ModuleAsk{Update: said["update"] == "true"}
	for name := range strings.FieldsFuncSeq(said["names"], func(r rune) bool { return r == ',' || r == ' ' }) {
		ask.Names = append(ask.Names, name)
	}
	// Without anything to do, it is only to look.
	act := len(ask.Names) > 0 || ask.Update || said["install"] == "true"
	a := at(r)
	return a.ModuleFrom(r.Context(), checked{file, s.still(r, app.Admin, a)}, ask, act, said["trust"])
}

// form gives the fields that come before the file, and the file as it arrives.
func form(r *http.Request) (said map[string]string, file io.Reader, err error) {
	parts, err := r.MultipartReader()
	if err != nil {
		return nil, nil, app.Invalid(err)
	}
	said = map[string]string{}
	for range 20 {
		part, err := parts.NextPart()
		if err != nil {
			break
		}
		if part.FormName() == "file" {
			return said, part, nil
		}
		b, err := io.ReadAll(io.LimitReader(part, 4<<10))
		if err != nil {
			return nil, nil, app.Invalid(err)
		}
		said[part.FormName()] = string(b)
	}
	return nil, nil, app.Invalid(errNoFile)
}

// Modules are the ones that a step can use. With available, the official ones
// that can be installed too, if they can be seen: when they cannot, unseen says
// why, and the others are there.
func (c *Client) Modules(ctx context.Context, available bool) (all []Module, unseen, err error) {
	if available {
		unseen = c.Do(ctx, http.MethodGet, "/modules?available=true", nil, &all)
		if unseen == nil {
			return all, nil, nil
		}
	}
	all = nil
	err = c.Do(ctx, http.MethodGet, "/modules", nil, &all)
	return all, unseen, err
}
