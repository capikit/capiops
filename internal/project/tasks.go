package project

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/config"
	"go.yaml.in/yaml/v3"
)

// A task is known by the name written in it. In which file it is, and in which
// directory, is only for who organizes them.

// TaskRef says where a task is. Name is empty when it was not written.
type TaskRef struct {
	Name string
	File string // like tasks/web/site.yaml, or a whole path out of the project
	Line int
}

var taskFile = regexp.MustCompile(`^tasks/([^./\\][^/\\]*/)*[^./\\][^/\\]*\.yaml$`)

// TaskDirs are the directories with tasks: the one of the project, and then the
// ones of the settings.
func TaskDirs(dir string) []string {
	out := []string{filepath.Join(dir, "tasks")}
	conf, err := config.Load(config.Project, dir)
	if err != nil { // who reads the settings says it
		return out
	}
	for _, d := range config.List(conf, config.TaskDirs) {
		if d = inFull(dir, d); !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return out
}

func inFull(dir, d string) string {
	if rest, ok := strings.CutPrefix(d, "~"); ok && (rest == "" || rest[0] == '/') {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	if filepath.IsAbs(d) {
		return filepath.Clean(d)
	}
	return filepath.Join(dir, d)
}

// Path is where a file of the project is. A task can be out of it.
func Path(dir, name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(dir, filepath.FromSlash(name))
}

// IsTask says whether a name is of a file of tasks, or of a template of them.
func IsTask(dir, name string) bool {
	return taskFile.MatchString(name) || templateFile.MatchString(name) || taskDirOf(dir, name) != ""
}

// taskDirOf is the directory of the settings that has this file, or "".
func taskDirOf(dir, name string) (out string) {
	if !filepath.IsAbs(name) || filepath.Clean(name) != name || filepath.Ext(name) != ".yaml" {
		return ""
	}
	for _, d := range TaskDirs(dir)[1:] {
		rel, err := filepath.Rel(d, name)
		if err == nil && filepath.IsLocal(rel) && !strings.Contains("/"+rel, "/.") && len(d) > len(out) {
			out = d
		}
	}
	return out
}

// Around is the directory that has the files/ of a task: the one where its
// directory of tasks is.
func Around(dir, name string) string {
	if d := taskDirOf(dir, name); d != "" {
		return filepath.Dir(d)
	}
	return dir
}

// Tasks are all the ones of the project, in the order of the names.
func (p *Project) Tasks() []TaskRef {
	p.once.Do(func() {
		seen := map[string]bool{}
		for _, d := range TaskDirs(p.Dir) {
			_ = fs.WalkDir(os.DirFS(d), ".", func(at string, e fs.DirEntry, err error) error {
				switch {
				case err != nil:
					return nil
				case strings.HasPrefix(e.Name(), ".") && at != ".":
					if e.IsDir() {
						return fs.SkipDir
					}
					return nil
				case e.IsDir() || path.Ext(at) != ".yaml":
					return nil
				}
				file := filepath.Join(d, filepath.FromSlash(at))
				// One directory can be inside another, or be a link to it.
				real, err := filepath.EvalSymlinks(file)
				if err != nil || seen[real] {
					return nil
				}
				seen[real] = true
				text, err := os.ReadFile(file)
				if err != nil {
					return nil
				}
				if rel, err := filepath.Rel(p.Dir, file); err == nil && taskFile.MatchString(filepath.ToSlash(rel)) {
					file = filepath.ToSlash(rel)
				}
				for _, t := range tasksIn(text) {
					p.tasks = append(p.tasks, TaskRef{Name: t.Name, File: file, Line: t.Line})
				}
				return nil
			})
		}
		slices.SortStableFunc(p.tasks, func(a, b TaskRef) int { return strings.Compare(a.Name, b.Name) })
	})
	return p.tasks
}

var nameLine = regexp.MustCompile(`^-\s+name:\s+(.+)$`)

// tasksIn finds the names, even in a file with a mistake.
func tasksIn(text []byte) (out []TaskRef) {
	var items []yaml.Node
	if yaml.Unmarshal(text, &items) == nil {
		for _, n := range items {
			out = append(out, TaskRef{Name: under(n, "name").Value, Line: n.Line})
		}
	} else {
		for i, l := range strings.Split(string(text), "\n") {
			var name string
			if m := nameLine.FindStringSubmatch(strings.TrimRight(l, " \r")); m != nil && yaml.Unmarshal([]byte(m[1]), &name) == nil {
				out = append(out, TaskRef{Name: name, Line: i + 1})
			}
		}
	}
	if len(out) == 0 {
		out = []TaskRef{{Line: 1}} // it is still a file to show
	}
	return out
}

func (p *Project) taskNames() []string {
	var out []string
	for _, t := range p.Tasks() {
		if t.Name != "" {
			out = append(out, t.Name)
		}
	}
	return slices.Compact(out)
}

// Task reads the one with this name.
func (p *Project) Task(name string) (*Task, error) {
	files := map[string]bool{}
	hint := ""
	for _, t := range p.Tasks() {
		switch {
		case t.Name == name && name != "":
			files[t.File] = true
		case t.Name == "" && strings.TrimSuffix(path.Base(t.File), ".yaml") == name:
			hint = t.File
		}
	}
	if len(files) > 1 {
		return nil, sameName(name, files)
	}
	for file := range files {
		return p.readTask(file, name)
	}
	if hint != "" { // it may only be missing its name
		return p.readTask(hint, name)
	}
	if len(p.taskNames()) == 0 {
		return nil, fmt.Errorf("there is no task %q: the project has none yet", name)
	}
	return nil, fmt.Errorf("there is no task %q (known: %s)", name, strings.Join(p.taskNames(), ", "))
}

func (p *Project) readTask(file, name string) (*Task, error) {
	text, err := os.ReadFile(Path(p.Dir, file))
	if err != nil {
		return nil, err
	}
	all, err := parseTasks(file, text)
	if err != nil {
		return nil, err
	}
	if err := p.used.add(file, text); err != nil {
		return nil, err
	}
	for _, t := range all {
		if t.Name == name {
			return t, nil
		}
	}
	return nil, fmt.Errorf("there is no task %q in %s", name, file)
}

func sameName(name string, files map[string]bool) error {
	return fmt.Errorf("there is more than one task with the name %q: in %s. Change one of them", name, strings.Join(slices.Sorted(maps.Keys(files)), " and in "))
}

// unique refuses a name that a task of another file has.
func (p *Project) unique(t *Task) error {
	if templateFile.MatchString(t.File) { // its name is changed when it is used
		return nil
	}
	files := map[string]bool{t.File: true}
	for _, o := range p.Tasks() {
		if o.Name == t.Name {
			files[o.File] = true
		}
	}
	if len(files) > 1 {
		return sameName(t.Name, files)
	}
	return nil
}

// checkTaskDirs finds the ones that are written but are not there.
func checkTaskDirs(dir string, text []byte) error {
	var errs []error
	for _, d := range config.ListIn(text, config.TaskDirs) {
		if info, err := os.Stat(inFull(dir, d)); err != nil || !info.IsDir() {
			errs = append(errs, fmt.Errorf("%s: there is no directory %s", config.TaskDirs, d))
		}
	}
	return errors.Join(errs...)
}

// At reads the task of a TaskRef. It says why, when it cannot run.
func (p *Project) At(ref TaskRef) (*Task, error) {
	if ref.Name != "" {
		return p.Task(ref.Name)
	}
	text, err := os.ReadFile(Path(p.Dir, ref.File))
	if err != nil {
		return nil, err
	}
	if _, err = parseTasks(ref.File, text); err == nil {
		err = fmt.Errorf("%s: it changed just now", ref.File)
	}
	return nil, err
}
