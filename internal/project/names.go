package project

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// A built-in module is written `file` or `core.file`, which are the same, and one
// of the project is always written `module.kubernetes`. So the two can have the
// same name, and nobody has to guess which one a step uses.
const (
	CorePrefix = "core."
	OwnPrefix  = "module."
)

// ModuleName is the only name that a module has inside of capiops, whatever was
// written: a built-in one is short, and one of the project keeps its prefix. It
// is taken when a step is read, so everything that comes after compares only one
// name, and a check of `run` is also one of `core.run`.
func ModuleName(written string) string {
	if name, ok := strings.CutPrefix(written, CorePrefix); ok {
		if _, ready := builtIns[name]; ready {
			return name
		}
	}
	return written
}

// OwnModule is the directory in modules/ of a module of the project. ok is false
// for a built-in one.
func OwnModule(name string) (dir string, ok bool) { return strings.CutPrefix(name, OwnPrefix) }

// moduleError is about the name of a module. It is wrong whatever the variables
// have.
type moduleError string

func (e moduleError) Error() string { return string(e) }

// NoModule says if an error is that a step cannot use its module: it is
// disabled, or it is not here.
func NoModule(err error) bool {
	var name moduleError
	return errors.As(err, &name)
}

// UnknownModule says how to write the module that a name could be about. own are
// the directories in modules/.
func UnknownModule(name string, own []string) error {
	bad := func(format string, args ...any) error { return moduleError(fmt.Sprintf(format, args...)) }
	list := func(all []string) string { return strings.Join(all, ", ") }
	mine := make([]string, 0, len(own))
	for _, dir := range own {
		mine = append(mine, OwnPrefix+dir)
	}
	short, core := strings.CutPrefix(name, CorePrefix)
	dir, isOwn := OwnModule(name)
	missing := func(name string) string { return "To install it: cops module install " + name }
	switch {
	case (short == "line" || short == "block") && !slices.Contains(own, short): // how they were before
		return bad("unknown module %q: one line or many, it is `lines: { path: /x, content: ..., state: present }`", name)
	case isOwn && !hostName.MatchString(dir):
		return bad("unknown module %q: after %s goes the name of a directory in modules/", name, OwnPrefix)
	case isOwn && !slices.Contains(own, dir) && isOfficial(dir):
		return bad("%q is an official module that is not in this project. %s", name, missing(dir))
	case isOwn:
		text := fmt.Sprintf("unknown module %q: there is no modules/%s/module.yaml in this project", name, dir)
		if _, ready := builtIns[dir]; ready {
			return bad("%s. The one of capiops is written %s", text, dir)
		}
		if len(mine) > 0 {
			text += " (known: " + list(mine) + ")"
		}
		return bad("%s", text)
	case core && slices.Contains(own, short):
		return bad("unknown module %q: it is not one of capiops, but of this project: write %s%s", name, OwnPrefix, short)
	case !slices.Contains(own, short) && isOfficial(short):
		return bad("%q is an official module that is not in this project, and is written %s%s. %s", short, OwnPrefix, short, missing(short))
	case core:
		return bad("unknown module %q: it is not one of capiops (known: %s)", name, list(BuiltIn()))
	case slices.Contains(own, name):
		return bad("%q is a module of this project: write %s%s", name, OwnPrefix, name)
	}
	return bad("unknown module %q (known: %s)", name, list(append(BuiltIn(), mine...)))
}

// hasModule looks only at the name, without opening the module.
func (p *Project) hasModule(name string) error {
	if _, ready := builtIns[name]; ready {
		return nil
	}
	dir, own := OwnModule(name)
	if !own || !hostName.MatchString(dir) {
		return UnknownModule(name, p.Modules())
	}
	bad := func(format string, args ...any) error { return moduleError(fmt.Sprintf(format, args...)) }
	here := exists(filepath.Join(p.Dir, "modules", dir, "module.yaml"))
	all, err := p.Installed()
	switch one := all[dir]; {
	case err != nil:
		return bad("it is not known which modules are disabled: %v", err)
	case one.Disabled:
		return bad("the module %q is disabled in this project. To use it again: cops module enable %s", name, dir)
	case here:
		return nil
	case one.Official:
		return bad("the official module %q is in %s, and its files are not here. To bring them: cops module install", name, ModulesFile)
	}
	return UnknownModule(name, p.Modules())
}
