package project

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/data"
)

// Part is one thing that a module looks after. A module without parts is one by
// itself.
type Part struct {
	Description string            `yaml:"description" help:"What it does."`
	Params      map[string]Param  `yaml:"params" help:"The options that it takes. The ones of the module are also of all its parts."`
	Returns     map[string]string `yaml:"returns" help:"What a step can keep with save_as: each name, and what it is."`
}

// Whole is the same, for a module that is written without a part.
type Whole Part

// Param is an option of a module.
type Param struct {
	Description string   `yaml:"description" help:"What it is for."`
	Type        string   `yaml:"type" values:"text,number,bool,size,list,map" help:"What it takes: text, which is the normal, number, bool (true or false), size (like 4GB), list or map. A wrong one is refused before anything runs."`
	Values      []string `yaml:"values" help:"The only values that it takes."`
	Required    bool     `yaml:"required" help:"Whoever uses the module must give it."`
	Default     *Value   `yaml:"default" help:"The value when none is given."`
}

var (
	partName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,40}$`)

	// The same sizes that pkg/sdk reads: pkg/sdk/testdata/sizes.json has them.
	paramSize   = regexp.MustCompile(`^(?i)\d+(\.\d+)?\s*[kmgt](i?b)?$`)
	paramNumber = regexp.MustCompile(`^-?\d+(\.\d+)?$`)
	paramTypes  = []string{"", "text", "number", "bool", "size", "list", "map"}
)

// Part is what a step can use, with the options that are of all the parts. It
// has no name when the module has no parts.
func (m *Module) Part(name string) (Part, error) {
	known := make([]string, 0, len(m.Parts))
	for _, k := range slices.Sorted(maps.Keys(m.Parts)) {
		known = append(known, OwnPrefix+m.Name+"."+k)
	}
	switch p := m.Parts[name]; {
	case p != nil:
		out := *p
		out.Params = maps.Clone(m.Params)
		if out.Params == nil {
			out.Params = map[string]Param{}
		}
		maps.Copy(out.Params, p.Params)
		return out, nil
	case name == "" && len(known) == 0:
		return Part(m.Whole), nil
	case name == "":
		return Part{}, moduleError(fmt.Sprintf("%s%s has parts: write %s", OwnPrefix, m.Name, strings.Join(known, " or ")))
	case len(known) == 0:
		return Part{}, moduleError(fmt.Sprintf("%s%s has no parts: write it without .%s", OwnPrefix, m.Name, name))
	}
	return Part{}, moduleError(fmt.Sprintf("%s%s has no part %q (known: %s)", OwnPrefix, m.Name, name, strings.Join(known, ", ")))
}

func (m *Module) partsValid() error {
	for k, p := range m.Params {
		if err := errors.Join(CheckVar(k), p.valid(k)); err != nil {
			return err
		}
	}
	if len(m.Parts) > 0 && len(m.Returns) > 0 {
		return errors.New("`returns` goes in each one of the parts")
	}
	for name, p := range m.Parts {
		if !partName.MatchString(name) {
			return fmt.Errorf("the part %q: use lowercase letters, numbers, - and _", name)
		}
		if p == nil {
			m.Parts[name] = &Part{}
			continue
		}
		for k, param := range p.Params {
			if _, twice := m.Params[k]; twice {
				return fmt.Errorf("the option %q is of the module and of its part %s: leave it in only one place", k, name)
			}
			if err := errors.Join(CheckVar(k), param.valid(k)); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
	}
	return nil
}

func (p Param) valid(name string) error {
	if !slices.Contains(paramTypes, p.Type) {
		return fmt.Errorf("the type of %s is %q, and it can be: %s", name, p.Type, strings.Join(paramTypes[1:], ", "))
	}
	if p.Default != nil && !strings.Contains(string(*p.Default), "${{") {
		if err := p.fits(name, string(*p.Default), false); err != nil {
			return fmt.Errorf("the default is wrong: %w", err)
		}
	}
	return nil
}

// fits says whether a value is what the option takes. An empty one is the same as
// none. The value of a quiet one, like a password, is not told.
func (p Param) fits(name, text string, quiet bool) error {
	if text == "" {
		return nil
	}
	said := ", and not " + strconv.Quote(text)
	if quiet {
		said = ""
	}
	bad := func(want string) error { return fmt.Errorf("%s has to be %s%s", name, want, said) }
	each := []any{text}
	switch p.Type {
	case "number":
		if !paramNumber.MatchString(text) {
			return bad("a number")
		}
	case "bool":
		if text != "true" && text != "false" {
			return bad("true or false")
		}
	case "size":
		if !paramSize.MatchString(text) {
			return bad("a size with its unit, like 512MB or 4GB")
		}
	case "list", "map":
		v, ok := data.Parse(text)
		if !ok {
			v = nil // only the start of it is good
		}
		_, group := v.(map[string]any)
		if p.Type == "map" && !group {
			return bad("a group of names and values")
		}
		if p.Type == "list" && group {
			return bad("a list")
		}
		if list, ok := v.([]any); ok {
			each = list
		}
	}
	for _, x := range each {
		if len(p.Values) > 0 && p.Type != "map" && !slices.Contains(p.Values, data.Text(x)) {
			return bad("one of these: " + strings.Join(p.Values, ", "))
		}
	}
	return nil
}
