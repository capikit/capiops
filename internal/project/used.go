package project

import (
	"cmp"
	"path"
	"path/filepath"
	"slices"
	"sync"
)

// Used is a file that a task was made of, and the mark of its version: the same
// one that ReadText and WriteText give.
type Used struct {
	File string `json:"file"`
	Mark string `json:"mark"`
}

// used are the files of the tasks and of the modules that were read. If one
// changed in the middle, both versions are there.
type used struct {
	mu  sync.Mutex
	all []Used
}

func (u *used) add(file string, text []byte) { u.mark(file, markOf(text)) }

func (u *used) mark(file, mark string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if x := (Used{file, mark}); !slices.Contains(u.all, x) {
		u.all = append(u.all, x)
	}
}

// Used are the ones until now, by name. Not the files that a task sends, nor
// hosts.yaml.
func (p *Project) Used() []Used {
	p.used.mu.Lock()
	defer p.used.mu.Unlock()
	out := slices.Clone(p.used.all)
	slices.SortFunc(out, func(a, b Used) int { return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Mark, b.Mark)) })
	return out
}

// file is the name in the project of a file of this module: by its directory,
// whatever the step calls it.
func (m *Module) file(name string) string {
	return path.Join("modules", filepath.Base(m.Dir), name)
}
