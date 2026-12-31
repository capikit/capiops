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
		for option, p := range m.Params {
			if p.Description == "" {
				t.Errorf("%s: %s has no description", name, option)
			}
			if !strings.Contains(string(guide), "`"+option+"`") {
				t.Errorf("%s: %s is not in the guide", name, option)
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
