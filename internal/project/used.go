package project

import (
	"cmp"
	"encoding/json"
	"fmt"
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
	mu   sync.Mutex
	all  []Used
	sent []Used // the files of the project, or of this computer, that go to the hosts
	// pinned are the only versions that are good, once somebody approved them.
	pinned map[string]bool
}

func (u *used) add(file string, text []byte) error { return u.mark(&u.all, file, markOf(text)) }

func (u *used) mark(into *[]Used, file, mark string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	x := Used{file, mark}
	if slices.Contains(*into, x) {
		return nil
	}
	if u.pinned[file] {
		return fmt.Errorf("%s changed after it was approved: ask for it again", file)
	}
	*into = append(*into, x)
	return nil
}

// Used are the ones until now, by name. Not the files that a task sends, nor
// hosts.yaml.
func (p *Project) Used() []Used {
	p.used.mu.Lock()
	defer p.used.mu.Unlock()
	return inOrder(slices.Clone(p.used.all))
}

func inOrder(all []Used) []Used {
	slices.SortFunc(all, func(a, b Used) int { return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Mark, b.Mark)) })
	return all
}

// Exactly is all that decides what a run does on these hosts, for an approval:
// Used, the files that are sent and what hosts.yaml says of each host. A file
// that a step makes during the run is not in it, as nobody can know it before.
func (p *Project) Exactly(hosts []*Host) []Used {
	p.used.mu.Lock()
	defer p.used.mu.Unlock()
	out := append(slices.Clone(p.used.all), p.used.sent...)
	for _, h := range hosts {
		// The passwords are only their names in the vault.
		text, _ := json.Marshal([]any{h.Address, h.User, h.Port, h.Key, h.Password, h.KeyPassword, h.SudoPassword, p.VarsFor(h), h.Credential})
		out = append(out, Used{cmp.Or(h.File, HostsFile) + " (" + h.Name + ")", markOf(text)})
	}
	return inOrder(out)
}

// Pin refuses, from now on, another version of a file that was read already: a
// step that waits for a value reads its files again in the middle of the run.
func (p *Project) Pin() {
	p.used.mu.Lock()
	defer p.used.mu.Unlock()
	p.used.pinned = map[string]bool{}
	for _, x := range append(slices.Clone(p.used.all), p.used.sent...) {
		p.used.pinned[x.File] = true
	}
}

// send notes a file that goes to the hosts.
func (p *Project) send(path, mark string) error {
	name := path
	if rel, err := filepath.Rel(p.Dir, path); err == nil && filepath.IsLocal(rel) {
		name = filepath.ToSlash(rel)
	}
	return p.used.mark(&p.used.sent, name, mark)
}

// file is the name in the project of a file of this module: by its directory,
// whatever the step calls it.
func (m *Module) file(name string) string {
	return path.Join(cmp.Or(m.at, "modules/"+filepath.Base(m.Dir)), name)
}
