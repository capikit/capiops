package project

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/capikit/capiops/templates"
	"go.yaml.in/yaml/v3"
)

// EmptyTemplate is the one for who starts from nothing.
const EmptyTemplate = "empty"

// Template is a file of tasks that new ones are copied from. Its name is the
// one of the file.
type Template struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Mine        bool   `json:"mine"` // of templates/ of the project, and not of capiops
	Error       string `json:"error,omitempty"`
	text        []byte
}

var templateFile = regexp.MustCompile(`^templates/([^./\\][^/\\]*)\.yaml$`)

// Templates are the ones of the project and the ones that come with capiops.
// One of the project takes the place of another with the same name.
func (p *Project) Templates() []Template {
	var out []Template
	add := func(dir fs.FS, mine bool) {
		files, _ := fs.Glob(dir, "*.yaml")
		for _, file := range files {
			name := strings.TrimSuffix(file, ".yaml")
			if !templateFile.MatchString("templates/"+file) || slices.ContainsFunc(out, func(t Template) bool { return t.Name == name }) {
				continue
			}
			t := Template{Name: name, Mine: mine}
			var err error
			if t.text, err = fs.ReadFile(dir, file); err == nil {
				if len(bytes.TrimSpace(t.text)) == 0 {
					continue // `template show nginx > templates/nginx.yaml` starts by making it
				}
				var all []*Task
				if all, err = parseTasks("templates/"+file, t.text); err == nil {
					t.Description = all[0].Description
				}
			}
			if err != nil {
				t.Error = err.Error()
			}
			if name == EmptyTemplate && !mine {
				t.Description = "Only the parts of a task, to start from nothing"
			}
			out = append(out, t)
		}
	}
	if p.Dir != "" {
		add(os.DirFS(filepath.Join(p.Dir, "templates")), true)
	}
	add(templates.Files, false)
	slices.SortFunc(out, func(a, b Template) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// FromTemplate is the text of a template. Its first task gets the name in as;
// without one, nothing changes.
func (p *Project) FromTemplate(name, as string) (string, error) {
	var known []string
	for _, t := range p.Templates() {
		known = append(known, t.Name)
		switch {
		case t.Name != name:
		case as == "":
			return string(t.text), nil
		case t.Error != "":
			return "", fmt.Errorf("the template has a mistake: %s", t.Error)
		default:
			return rename(string(t.text), as)
		}
	}
	return "", fmt.Errorf("there is no template %q (known: %s)", name, strings.Join(known, ", "))
}

// rename changes the name of the first task and nothing else, so the comments
// stay as they are.
func rename(text, as string) (string, error) {
	var items []yaml.Node
	if err := yaml.Unmarshal([]byte(text), &items); err != nil || len(items) == 0 {
		return "", fmt.Errorf("the template cannot be read: %w", err)
	}
	b, err := yaml.Marshal(as)
	if err != nil {
		return "", err
	}
	written := strings.TrimSpace(string(b))
	old := under(items[0], "name")
	lines := strings.Split(text, "\n")
	line := lines[old.Line-1]
	line = line[:strings.Index(line, "name:")] + "name: " + written
	if old.LineComment != "" {
		line += " " + old.LineComment
	}
	lines[old.Line-1] = line
	text = strings.Join(lines, "\n")
	all, err := parseTasks(path.Join("tasks", as+".yaml"), []byte(text))
	if err != nil {
		return "", err
	}
	if all[0].Name != as {
		return "", fmt.Errorf("the name of the template is written in a way that cannot be changed: use `- name: %s`", old.Value)
	}
	return text, nil
}
