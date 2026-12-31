package project

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// What a step saves is only known in the run, but not its names: a module and a
// task say them in `returns`. So a wrong one is found before anything changes.

// fieldError is about a name that is not in what a step gives. It is wrong
// whatever the variables have.
type fieldError string

func (e fieldError) Error() string { return string(e) }

// gives are the names that a step with save_as gives, or nil when nobody said
// them, as with the answer of a site.
func (b *builder) gives(s Step, sc scope) []string {
	if rest, ok := OwnModule(s.Module); ok {
		dir, name := PartOf(rest, b.project.ownModules())
		m, err := b.project.look(dir)
		if err != nil {
			return nil
		}
		part, err := m.Part(name)
		if err != nil {
			return nil
		}
		return slices.Sorted(maps.Keys(part.Returns))
	}
	if s.Module != "task" {
		return nil
	}
	var a taskArgs
	if err := decodeArgs(s.Args, &a.Name, &a); err != nil {
		return nil
	}
	name, err := sc.expand(a.Name)
	if err != nil {
		return nil
	}
	t, err := b.find(sc.task, name)
	if err != nil {
		return nil
	}
	return slices.Sorted(maps.Keys(t.Returns))
}

// keeps joins what the steps that save in the same place give.
func (sc scope) keeps(place string, names []string) {
	before, twice := sc.known[place]
	if twice && (before == nil || names == nil) {
		names = nil
	} else {
		names = slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(before), names...))))
	}
	sc.known[place] = names
}

// declared refuses a field that the step before does not give. With default, it
// is right that it is not there.
func (sc scope) declared(r ref) error {
	base, path := sc.base(r.name)
	names := sc.known[sc.saved[base]]
	if path == "" || len(names) == 0 || len(r.calls) > 0 && r.calls[0].Name == "default" {
		return nil
	}
	for _, name := range names { // which can have dots, too
		if path == name || strings.HasPrefix(path, name+".") {
			return nil
		}
	}
	field, _, _ := strings.Cut(path, ".")
	return fieldError(fmt.Sprintf("${{ %s }}: there is no %q: it has %s", r.name, field, strings.Join(names, ", ")))
}
