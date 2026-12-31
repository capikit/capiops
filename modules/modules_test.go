// Package modules only checks that each official module follows the same form.
package modules

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/update"
)

const sdk = "github.com/capikit/capiops/pkg/sdk"

// An official module is a program in Go, made with pkg/sdk, that is only built
// by GitHub: nothing that is built is in the repository.
func TestEveryModuleHasTheSameForm(t *testing.T) {
	all, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile("../docs/en/tasks/official.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range all {
		if !d.IsDir() {
			if !slices.Contains([]string{"modules_test.go", "defects.yaml"}, d.Name()) {
				t.Errorf("%s is not a module", d.Name())
			}
			continue
		}
		name := d.Name()
		text, err := os.ReadFile(filepath.Join(name, "module.yaml"))
		if err != nil {
			t.Error(err)
			continue
		}
		m, err := project.ReadModule(text)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if m.Name != name || m.Run != name {
			t.Errorf("%s: module and run have to be the name of the directory", name)
		}
		if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(m.Version) || m.Description == "" || !m.Check || m.Needs != "" && !update.Valid(m.Needs) {
			t.Errorf("%s: it needs a version like 1.0.0, a description and check: true; and needs is like v0.2.0", name)
		}
		if slices.Contains(project.BuiltIn(), name) {
			t.Errorf("%s has the name of a built-in one", name)
		}
		if !strings.Contains(string(guide), "\n## "+name+"\n") {
			t.Errorf("%s is not in the guide, docs/en/tasks/official.md", name)
		}
		options := func(of string, part project.Part) {
			if part.Description == "" {
				t.Errorf("%s has no description", of)
			}
			for option, p := range part.Params {
				if p.Description == "" {
					t.Errorf("%s: %s has no description", of, option)
				}
				if !strings.Contains(string(guide), "`"+option+"`") {
					t.Errorf("%s: %s is not in the guide", of, option)
				}
			}
			for given, about := range part.Returns {
				if about == "" || !strings.Contains(string(guide), "`"+given+"`") {
					t.Errorf("%s: it returns %s, that has no description or is not in the guide", of, given)
				}
			}
		}
		options(name, project.Part(m.Whole))
		for part, p := range m.Parts {
			options(name+"."+part, *p)
			if !strings.Contains(string(guide), "module."+name+"."+part) {
				t.Errorf("%s.%s is not in the guide", name, part)
			}
		}
		form(t, name)
	}
}

func form(t *testing.T, name string) {
	files, err := os.ReadDir(name)
	if err != nil {
		t.Fatal(err)
	}
	made, tested := false, false
	for _, f := range files {
		if f.Name() == "module.yaml" || f.IsDir() && f.Name() == "testdata" {
			continue
		}
		if !strings.HasSuffix(f.Name(), ".go") {
			t.Errorf("%s/%s: a module is only module.yaml and Go", name, f.Name())
			continue
		}
		if strings.HasSuffix(f.Name(), "_test.go") {
			tested = true
			continue
		}
		code, err := parser.ParseFile(token.NewFileSet(), filepath.Join(name, f.Name()), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range code.Imports {
			path, _ := strconv.Unquote(i.Path.Value)
			made = made || path == sdk
			if strings.HasPrefix(path, "github.com/capikit/capiops/") && path != sdk {
				t.Errorf("%s imports %s: a module only knows pkg/sdk", name, path)
			}
		}
	}
	if !made || !tested {
		t.Errorf("%s: it has to use pkg/sdk and to have tests", name)
	}
}

// The program and the modules only know each other by what is written in
// docs/en/tasks/module-spec.md. So a module of anybody, in any language, can do all
// that an official one does, and capiops has no rule about any of them.
func TestTheCoreKnowsNoModule(t *testing.T) {
	all, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{"../internal", "../cmd", "../pkg"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			// The reference of the API only has examples.
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "api/reference.go") {
				return nil
			}
			text, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range all {
				for _, word := range []string{`"` + m.Name() + `"`, `"module.` + m.Name(), "capiops/modules/"} {
					if m.IsDir() && strings.Contains(string(text), word) {
						t.Errorf("%s has %s: only the module can know what it does", path, word)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
