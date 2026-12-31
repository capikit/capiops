package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"unicode"

	"github.com/capikit/capiops/internal/files"
	"go.yaml.in/yaml/v3"
)

// ModulesFile says which modules the project uses, besides the built-in ones:
// where each one came from, its version and which are disabled. With it, who
// clones the project brings the same official ones, with `cops module install`.
const ModulesFile = "modules.yaml"

const aboutModules = "# The modules of modules/. Written by `cops module`: keep it with the project, also in Git.\n"

type modulesDoc struct {
	Modules map[string]Installed `yaml:"modules" help:"By name."`
}

// Installed is what is known about a module of modules/. One that somebody wrote
// there by hand is only here if it is disabled.
type Installed struct {
	Version  string `yaml:"version,omitempty" help:"The exact one."`
	Official bool   `yaml:"official,omitempty" help:"It is one of capiops, whose signature was checked."`
	SHA256   string `yaml:"sha256,omitempty" help:"Of its files, to know if one changed."`
	Disabled bool   `yaml:"disabled,omitempty" help:"No task can use it."`
}

// Installed is by directory of modules/. When the file cannot be read, nobody
// knows what is disabled, and it is an error for all of them.
func (p *Project) Installed() (map[string]Installed, error) {
	p.origins.once.Do(func() { p.origins.all, p.origins.err = ReadInstalled(p.Dir) })
	return p.origins.all, p.origins.err
}

func ReadInstalled(dir string) (map[string]Installed, error) {
	text, err := os.ReadFile(filepath.Join(dir, ModulesFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return parseInstalled(text)
}

func parseInstalled(text []byte) (map[string]Installed, error) {
	var in modulesDoc
	if err := decode(ModulesFile, text, &in); err != nil {
		return nil, err
	}
	out := map[string]Installed{}
	for name, one := range in.Modules {
		if !hostName.MatchString(name) {
			return nil, fmt.Errorf("%s: %q is not the name of a module", ModulesFile, name)
		}
		out[name] = one
	}
	return out, nil
}

// WriteInstalled is for who has the lock of the project.
func WriteInstalled(root *os.Root, all map[string]Installed) error {
	for name, one := range all {
		if one == (Installed{}) {
			delete(all, name)
		}
	}
	var text strings.Builder
	text.WriteString(aboutModules)
	enc := yaml.NewEncoder(&text)
	enc.SetIndent(2)
	if err := errors.Join(enc.Encode(modulesDoc{all}), enc.Close()); err != nil {
		return err
	}
	return files.Replace(root, ModulesFile, []byte(text.String()), 0o644)
}

var official atomic.Pointer[func(name string) bool]

// KnowOfficial tells how to know that a module is an official one, for the
// message of who uses it and does not have it. It cannot go to the internet.
func KnowOfficial(known func(name string) bool) { official.Store(&known) }

func isOfficial(name string) bool {
	known := official.Load()
	return known != nil && (*known)(name)
}

// ReadModule reads a module.yaml that is not in the project yet.
func ReadModule(text []byte) (*Module, error) {
	m := &Module{}
	if err := decode("module.yaml", text, m); err != nil {
		return nil, err
	}
	if !hostName.MatchString(m.Name) || len(m.Name) > 64 {
		return nil, fmt.Errorf("module.yaml: `module: %s` is not a good name: use lowercase letters, numbers and -", m.Name)
	}
	return m, m.valid(m.Name)
}

// Runs says whether a file of the module is its program.
func (m *Module) Runs(file string) bool {
	run := filepath.ToSlash(filepath.Clean(m.Run))
	for _, arch := range architectures {
		if file == run+"-"+arch {
			return true
		}
	}
	return file == run
}

// UsedBy are the tasks with a step of a module, by its directory. One that
// cannot be read counts by its text.
func (p *Project) UsedBy() map[string][]string {
	out, own := map[string][]string{}, p.Modules()
	if all, err := p.Installed(); err == nil { // also the ones that are not here now
		for name := range all {
			if !slices.Contains(own, name) {
				own = append(own, name)
			}
		}
	}
	for _, ref := range p.Tasks() {
		uses := func(string) bool { return false }
		if t, err := p.At(ref); err == nil {
			uses = func(name string) bool {
				for _, s := range t.Steps {
					if s.Module == name {
						return true
					}
				}
				return false
			}
		} else if text, err := os.ReadFile(Path(p.Dir, ref.File)); err == nil {
			uses = func(name string) bool { return strings.Contains(string(text), name+":") }
		}
		for _, dir := range own {
			if uses(OwnPrefix + dir) {
				called := ref.Name
				if called == "" {
					called = ref.File
				}
				out[dir] = append(out[dir], called)
			}
		}
	}
	return out
}

// Plain is a text of somebody else in one line, with nothing that could play
// with a screen.
func Plain(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return ' '
	}, s))
}
