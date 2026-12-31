package app

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
)

// Where a module comes from.
const (
	BuiltIn  = "built in"
	Official = "official"
	FromFile = "not official" // it came in a file, that nobody signed
	Yours    = "yours"
)

// ModuleState is what there is to say about a module of modules/, or about an
// official one that can be installed.
type ModuleState struct {
	Source   string   `json:"source"`            // built in, official, not official (it came in a file) or yours
	Version  string   `json:"version,omitempty"` // of the installed one or, without it, of the one that can be
	Disabled bool     `json:"disabled,omitempty"`
	Changed  bool     `json:"changed,omitempty"` // its files are not the ones that modules.yaml says
	Missing  bool     `json:"missing,omitempty"` // it is only in modules.yaml
	Defect   string   `json:"defect,omitempty"`  // of this version, by the last signed list that was seen
	UsedBy   []string `json:"used_by,omitempty"` // tasks
	// Only when the official ones were asked for.
	Available bool   `json:"available,omitempty"` // it is not installed
	Newer     string `json:"newer,omitempty"`     // the version that it can be updated to
	Problem   string `json:"problem,omitempty"`   // why this capiops cannot take it

	// Dir is where it is, when that is not in the project but in a directory of
	// module_dirs.
	Dir string `json:"dir,omitempty"`

	About string `json:"-"` // of one that is not here
}

// ModuleStates is by directory of modules/. With a list, it also has the official
// ones that are not here. Without it, nothing is downloaded.
func (a *App) ModuleStates(p *project.Project, l *official.List) (map[string]ModuleState, error) {
	all, err := p.Installed()
	if err != nil {
		return nil, Invalid(err)
	}
	last, _ := official.Kept(a.home.Dir)
	if l != nil {
		last = *l
	}
	used, here, out := p.UsedBy(), p.Modules(), map[string]ModuleState{}
	for _, name := range here {
		one := all[name]
		s := ModuleState{Source: sourceOf(one), Version: project.Plain(one.Version), Disabled: one.Disabled, UsedBy: used[name]}
		if at := p.ModulePath(name); filepath.IsAbs(at) {
			s.Dir = at
		}
		s.Changed = one.SHA256 != "" && a.moduleMark(name) != one.SHA256
		out[name] = s
	}
	for name, one := range all {
		if _, ok := out[name]; !ok && sourceOf(one) != Yours {
			out[name] = ModuleState{Source: sourceOf(one), Version: project.Plain(one.Version), Disabled: one.Disabled, UsedBy: used[name], Missing: true}
		}
	}
	for _, m := range last.Modules {
		s, ok := out[m.Name]
		if ok && s.Source != Official {
			continue // of the project, with the same name
		}
		if ok {
			if v, ok := m.Exactly(s.Version); ok {
				s.Defect = v.Defect
			}
		}
		if s.About = m.Description; l != nil {
			if latest, some := m.Latest(); some {
				if !ok {
					s.Source, s.Version, s.Available = Official, latest.Version.Version, true
				} else if official.Newer(latest.Version.Version, s.Version) {
					s.Newer = latest.Version.Version
				}
				if err := latest.Fits(a.home.Version); err != nil && (s.Available || s.Newer != "") {
					s.Problem = err.Error()
				}
				ok = true
			}
		}
		if ok {
			out[m.Name] = s
		}
	}
	return out, nil
}

// ToInstall are the official ones, for who is not in a project.
func (h *Home) ToInstall(l official.List) map[string]ModuleState {
	out := map[string]ModuleState{}
	for _, m := range l.Modules {
		if latest, some := m.Latest(); some {
			s := ModuleState{Source: Official, Version: latest.Version.Version, Available: true, About: m.Description}
			if err := latest.Fits(h.Version); err != nil {
				s.Problem = err.Error()
			}
			out[m.Name] = s
		}
	}
	return out
}

func sourceOf(one project.Installed) string {
	switch {
	case one.Official:
		return Official
	case one.SHA256 != "":
		return FromFile
	}
	return Yours
}

// moduleMark is of the files that are in modules/ now.
func (a *App) moduleMark(name string) string {
	now, err := official.ReadDir(os.DirFS(project.Path(a.Dir, (&project.Project{Dir: a.Dir}).ModulePath(name))))
	if err != nil {
		return ""
	}
	return official.Mark(now)
}

// Official is the signed list, from GitHub.
func (h *Home) Official(ctx context.Context) (official.List, error) {
	s, err := official.Fetch(ctx)
	if err != nil {
		return official.List{}, err
	}
	return official.Keep(h.Dir, s)
}

// ModuleChange is what was done with a module.
type ModuleChange struct {
	Name string `json:"name"`
	From string `json:"from,omitempty"` // the version before
	To   string `json:"to,omitempty"`   // and now. The same, when there was nothing to do
	Kept string `json:"kept,omitempty"` // why it was left as it is
}

// ModuleFile is what somebody gave: the module that is inside, or the official
// ones.
type ModuleFile struct {
	Name        string           `json:"name,omitempty"`
	Version     string           `json:"version,omitempty"`
	Description string           `json:"description,omitempty"`
	Files       []ModulePart     `json:"files,omitempty"`
	SHA256      string           `json:"sha256,omitempty"`
	Official    []OfficialModule `json:"official,omitempty"`
	Changes     []ModuleChange   `json:"changes,omitempty"` // nothing, when it was only looked at
}

type ModulePart struct {
	Name    string `json:"name"`
	Size    int    `json:"size"`
	Program bool   `json:"program,omitempty"` // the one that runs on the hosts
}

type OfficialModule struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ModuleState
}

// ModuleAsk is what to do with official modules. A name can have the version, as
// in firewall@1.0.0. Without names, it is about all the ones of modules.yaml.
type ModuleAsk struct {
	Names  []string
	Update bool // to the newest version, and not only to have them
}

type taker = func([]official.Pick) (map[string]*official.Module, error)

// OfficialModules installs or updates, from GitHub.
func (a *App) OfficialModules(ctx context.Context, ask ModuleAsk) ([]ModuleChange, error) {
	l, err := a.home.Official(ctx)
	if err != nil {
		return nil, err
	}
	return a.bring(ctx, l, ask, func(want []official.Pick) (map[string]*official.Module, error) {
		out := map[string]*official.Module{}
		for _, p := range want {
			if out[p.Name], err = official.Download(ctx, p); err != nil {
				return nil, err
			}
		}
		return out, nil
	})
}

// wish is one module of a ModuleAsk.
type wish struct {
	name    string
	version string // exactly this one
	update  bool
	pinned  bool // it has to be the one of modules.yaml
}

func (a *App) bring(ctx context.Context, l official.List, ask ModuleAsk, take taker) ([]ModuleChange, error) {
	have, err := project.ReadInstalled(a.Dir)
	if err != nil {
		return nil, Invalid(err)
	}
	var all []wish
	for _, text := range ask.Names {
		name, version, exact := strings.Cut(strings.TrimPrefix(text, project.OwnPrefix), "@")
		if exact && version == "" {
			return nil, Invalid(fmt.Errorf("%q: after @ goes a version, as in %s@1.0.0", text, name))
		}
		all = append(all, wish{name: name, version: version, update: ask.Update})
	}
	out := []ModuleChange{}
	if len(ask.Names) == 0 {
		for name, one := range have {
			switch {
			case one.Official:
				all = append(all, wish{name: name, update: ask.Update, pinned: !ask.Update})
			case sourceOf(one) == FromFile && !ask.Update && a.moduleMark(name) == "":
				out = append(out, ModuleChange{Name: name, To: one.Version, Kept: "it is not official, so it has to come from its file: cops module install FILE"})
			}
		}
	}
	slices.SortFunc(all, func(a, b wish) int { return strings.Compare(a.name, b.name) })
	todo, wishes := []official.Pick{}, map[string]wish{}
	for _, w := range all {
		if _, twice := wishes[w.name]; twice {
			return nil, Invalid(fmt.Errorf("%s is there twice", w.name))
		}
		wishes[w.name] = w
		pick, needed, err := a.choose(l, w)
		one := ModuleChange{Name: w.name, From: have[w.name].Version, To: pick.Version.Version}
		switch {
		case errors.Is(err, official.ErrUntrusted):
			return nil, err
		case err != nil && len(ask.Names) == 0:
			one.To, one.Kept = one.From, err.Error()
			if pick.Defect != "" {
				one.Kept += ". To have another version: cops module update " + w.name
			}
		case err != nil:
			return nil, Invalid(err)
		case !needed:
			one.To = one.From
		default:
			if a.moduleMark(w.name) == "" {
				one.From = "" // it was not here
			}
			todo = append(todo, pick)
		}
		out = append(out, one)
	}
	slices.SortStableFunc(out, func(a, b ModuleChange) int { return strings.Compare(a.Name, b.Name) })
	if len(todo) == 0 {
		return out, nil
	}
	modules, err := take(todo)
	if err != nil {
		return nil, err
	}
	for _, p := range todo {
		err := a.place(modules[p.Name], true, func() error {
			_, needed, err := a.choose(l, wishes[p.Name]) // it can have changed meanwhile
			if err == nil && !needed {
				err = errors.New("another capiops did the same just now")
			}
			return err
		})
		if err == nil {
			err = a.recordModule(ctx, have[p.Name].Version, p.Version.Version, p.Name, "official, sha256 "+p.SHA256)
		}
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (a *App) recordModule(ctx context.Context, before, after, name, detail string) error {
	c := store.Change{Action: "module install", Target: name, After: after, Detail: detail}
	if before != "" && before != after {
		c.Action, c.Before = "module update", before
	}
	return a.moduleChanged(ctx, c)
}

// choose says which version somebody wants, and whether it has to be written, or
// why it cannot be.
func (a *App) choose(l official.List, w wish) (pick official.Pick, needed bool, err error) {
	all, err := project.ReadInstalled(a.Dir)
	if err != nil {
		return pick, false, err
	}
	have := all[w.name]
	_, err = os.Lstat(filepath.Join(a.Dir, "modules", w.name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return pick, false, err
	}
	here := err == nil
	m, ok := l.Find(w.name)
	switch at := (&project.Project{Dir: a.Dir}).ModulePath(w.name); {
	case filepath.IsAbs(at) && !here:
		return pick, false, shared(w.name, at)
	case !ok:
		return pick, false, fmt.Errorf("there is no official module %q. See them with `cops module list --available`", w.name)
	case here && !have.Official:
		return pick, false, fmt.Errorf("modules/%s is already in this project, and is not the official one. Nothing was changed. To have the official one, first give yours another name, or delete it with `cops module delete %s`", w.name, w.name)
	case !here && !have.Official && w.update:
		return pick, false, fmt.Errorf("the module %q is not installed: `cops module install %s`", w.name, w.name)
	}
	version := w.version
	if have.Official && !w.update && version == "" && (w.pinned || !here) {
		version = have.Version // what the project says, and not what is new
	}
	if version == "" {
		if pick, ok = m.Latest(); !ok {
			return pick, false, fmt.Errorf("every version of %s has a serious defect: %s", w.name, m.Versions[0].Defect)
		}
	} else if pick, ok = m.Exactly(version); !ok {
		return pick, false, fmt.Errorf("there is no version %q of %s. The latest is %s", version, w.name, m.Versions[0].Version)
	}
	if version == have.Version && have.SHA256 != "" && have.SHA256 != pick.Files {
		return pick, false, fmt.Errorf("the sha256 of %s %s in %s is not the one of the signed list, so %w", w.name, version, project.ModulesFile, official.ErrUntrusted)
	}
	if here {
		now := a.moduleMark(w.name)
		// The files can be of another version, when it is modules.yaml that changed.
		ours := now == have.SHA256 || slices.ContainsFunc(m.Versions, func(v official.Version) bool { return v.Files == now })
		switch {
		case now == pick.Files && version != "":
			return pick, have.Version != pick.Version.Version || have.SHA256 != now, nil
		case version == "" && !official.Newer(pick.Version.Version, have.Version):
			return pick, false, nil
		case version == "" && !w.update:
			return pick, false, fmt.Errorf("%s %s is installed, and there is the version %s: `cops module update %s`", w.name, have.Version, pick.Version.Version, w.name)
		case !ours:
			return pick, false, fmt.Errorf("modules/%s was changed in this project, and the version %s would lose that, so it was left as it is. To keep your change, rename the directory to modules/my-%s, write that name in its module.yaml and in your tasks, and install the official one again. To lose it: `cops module delete %s`, and then `cops module install %s`", w.name, pick.Version.Version, w.name, w.name, w.name)
		}
	}
	return pick, true, pick.Fits(a.home.Version)
}

// MostModuleFile is what a file with modules can have.
const MostModuleFile = 1 << 30

// ModuleFrom reads a file that somebody gave. Of one with the official modules,
// it installs the ones that were asked for. A module that nobody signed is only
// shown, until who asks says its SHA-256 back: that is a person who saw what is
// inside of it.
func (a *App) ModuleFrom(ctx context.Context, r io.Reader, ask ModuleAsk, act bool, trust string) (out ModuleFile, err error) {
	in := bufio.NewReaderSize(io.LimitReader(r, MostModuleFile), 64<<10)
	start, _ := in.Peek(32 << 10)
	if official.IsPackage(start) {
		p, err := official.OpenPackage(in)
		if err != nil {
			return out, Invalid(err)
		}
		l, err := official.Keep(a.home.Dir, p.Signed)
		if err != nil {
			return out, err
		}
		if act {
			out.Changes, err = a.bring(ctx, l, ask, p.Take)
			return out, err
		}
		states, err := a.ModuleStates(&project.Project{Dir: a.Dir}, &l)
		for _, m := range l.Modules {
			if s := states[m.Name]; s.Source == Official {
				out.Official = append(out.Official, OfficialModule{m.Name, m.Description, s})
			}
		}
		return out, err
	}
	if act {
		return out, Invalid(official.ErrNoPackage)
	}
	archive, err := io.ReadAll(io.LimitReader(in, official.MostArchive+1))
	if err != nil {
		return out, Invalid(err)
	}
	m, err := official.Open(archive)
	if err != nil {
		return out, Invalid(err)
	}
	out = ModuleFile{Name: m.Name, Version: project.Plain(m.Version), Description: project.Plain(m.Description), SHA256: m.SHA256}
	for _, f := range m.Files {
		out.Files = append(out.Files, ModulePart{f.Name, len(f.Content), m.Runs(f.Name)})
	}
	free := func() error {
		if _, err := os.Lstat(filepath.Join(a.Dir, "modules", m.Name)); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("modules/%s is already in this project, and nothing takes its place. To put this one there, delete it first: `cops module delete %s`", m.Name, m.Name)
		}
		if at := (&project.Project{Dir: a.Dir}).ModulePath(m.Name); filepath.IsAbs(at) {
			return shared(m.Name, at)
		}
		all, err := project.ReadInstalled(a.Dir)
		if have := all[m.Name]; err == nil && have.SHA256 != "" && have.SHA256 != official.Mark(m.Files) {
			return fmt.Errorf("%s has another %s, with other files. To have this one, delete that first: `cops module delete %s`", project.ModulesFile, m.Name, m.Name)
		}
		return err
	}
	if err := free(); err != nil {
		return out, Invalid(err)
	}
	if trust == "" {
		return out, nil
	}
	if trust != m.SHA256 {
		return out, Invalid(errors.New("this is not the file that was shown before: its SHA-256 is another one. Nothing was changed"))
	}
	if err := a.place(m, false, free); err != nil {
		return out, err
	}
	out.Changes = []ModuleChange{{Name: m.Name, To: out.Version}}
	return out, a.recordModule(ctx, "", out.Version, m.Name, "not official, sha256 "+m.SHA256)
}

// shared is for one that other projects can be using too.
func shared(name, at string) error {
	return fmt.Errorf("the module %s of this project is in %s, by the setting %s, and is only changed there", name, at, config.ModuleDirs)
}

// place writes a module in modules/, all of it or nothing. still says, with the
// project locked, whether it can.
func (a *App) place(m *official.Module, signed bool, still func() error) error {
	return a.modules(func(root *os.Root, all map[string]project.Installed) error {
		if err := still(); err != nil {
			return Invalid(err)
		}
		at, tmp := path.Join("modules", m.Name), aside()
		err := func() error {
			for _, f := range m.Files {
				mode := fs.FileMode(0o644)
				if f.Program {
					mode = 0o755
				}
				if err := files.Replace(root, path.Join(tmp, f.Name), f.Content, mode); err != nil {
					return err
				}
			}
			return root.MkdirAll("modules", 0o755)
		}()
		if err != nil {
			return errors.Join(err, root.RemoveAll(tmp))
		}
		all[m.Name] = project.Installed{Version: project.Plain(m.Version), Official: signed, SHA256: official.Mark(m.Files), Disabled: all[m.Name].Disabled}
		return swap(root, at, tmp, all)
	})
}

// swap puts what is in from, if anything, in the place of at, and writes
// modules.yaml. What was there is only deleted when the rest is done.
func swap(root *os.Root, at, from string, all map[string]project.Installed) (err error) {
	old := aside()
	err = root.Rename(at, old)
	had := err == nil
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	put := false
	if err == nil && from != "" {
		err = root.Rename(from, at)
		put = err == nil
	}
	if err == nil {
		err = project.WriteInstalled(root, all)
	}
	if err == nil {
		return root.RemoveAll(old)
	}
	if put {
		err = errors.Join(err, root.Rename(at, from))
	}
	if had {
		err = errors.Join(err, root.Rename(old, at))
	}
	if from != "" {
		err = errors.Join(err, root.RemoveAll(from))
	}
	return err
}

func aside() string { return path.Join(files.Private, files.ModulePrefix+rand.Text()) }

// modules gives the directory of the project, that no link leads out of, while
// nobody else changes it.
func (a *App) modules(do func(*os.Root, map[string]project.Installed) error) error {
	unlock, err := files.Lock(a.Dir)
	if err != nil {
		return err
	}
	defer unlock()
	root, err := os.OpenRoot(a.Dir)
	if err != nil {
		return err
	}
	defer root.Close()
	all, err := project.ReadInstalled(a.Dir)
	if err != nil {
		return Invalid(err)
	}
	return do(root, all)
}

// ownModule is the directory of a module that is here, from a name as a person
// writes it.
func (a *App) ownModule(name string) (string, error) {
	own := (&project.Project{Dir: a.Dir}).Modules()
	dir, prefix := strings.CutPrefix(name, project.OwnPrefix)
	if !prefix && slices.Contains(project.BuiltIn(), strings.TrimPrefix(name, project.CorePrefix)) {
		text := fmt.Sprintf("%s is built in: only the modules of modules/ can be disabled or deleted", name)
		if slices.Contains(own, name) {
			text += fmt.Sprintf(". The one of this project is %s%s", project.OwnPrefix, name)
		}
		return "", Invalid(errors.New(text))
	}
	if whole, part := project.PartOf(dir, own); part != "" && slices.Contains(own, whole) {
		return "", Invalid(fmt.Errorf("%s is a part of the module %s, and its parts are only disabled or deleted together: use %[2]s", dir, whole))
	}
	if all, _ := project.ReadInstalled(a.Dir); !slices.Contains(own, dir) && all[dir] == (project.Installed{}) {
		return "", fmt.Errorf("the module %q of this project: %w", dir, store.ErrNotFound)
	}
	return dir, nil
}

// DisableModule makes every task that uses it wrong, before anything runs, or
// lets them use it again.
func (a *App) DisableModule(ctx context.Context, name string, disabled bool) error {
	name, err := a.ownModule(name)
	if err != nil {
		return err
	}
	same := false
	err = a.modules(func(root *os.Root, all map[string]project.Installed) error {
		one := all[name]
		if same = one.Disabled == disabled; same {
			return nil
		}
		one.Disabled = disabled
		all[name] = one
		return project.WriteInstalled(root, all)
	})
	if err != nil || same {
		return err
	}
	action := "module enable"
	if disabled {
		action = "module disable"
	}
	return a.moduleChanged(ctx, store.Change{Action: action, Target: name})
}

// DeleteModule takes it out of modules/, for good.
func (a *App) DeleteModule(ctx context.Context, name string) error {
	name, err := a.ownModule(name)
	if err != nil {
		return err
	}
	if at := (&project.Project{Dir: a.Dir}).ModulePath(name); filepath.IsAbs(at) {
		return Invalid(shared(name, at))
	}
	var was project.Installed
	err = a.modules(func(root *os.Root, all map[string]project.Installed) error {
		was = all[name]
		delete(all, name)
		return swap(root, path.Join("modules", name), "", all)
	})
	if err != nil {
		return err
	}
	return a.moduleChanged(ctx, store.Change{Action: "module delete", Target: name, Before: was.Version})
}

// moduleChanged ends the requests that wait for approval and use this module,
// also when what it does is the same, and writes the change in the audit. What
// somebody changes by hand is seen when the request is approved.
func (a *App) moduleChanged(ctx context.Context, c store.Change) error {
	err := a.changed(ctx, c)
	all, e := a.Approvals(ctx, store.Waiting, 0)
	if e != nil {
		return errors.Join(err, e)
	}
	for _, x := range all {
		at := (&project.Project{Dir: a.Dir}).ModulePath(c.Target)
		uses := func(f project.Used) bool {
			return strings.HasPrefix(f.File, "modules/"+c.Target+"/") || strings.HasPrefix(f.File, at+"/")
		}
		if !slices.ContainsFunc(x.Files, uses) {
			continue
		}
		e := a.outdate(ctx, Caller{Name: askerOf(ctx).Name}, &x, "changed after the request: the module "+project.OwnPrefix+c.Target)
		if !errors.Is(e, ErrOutdated) && !errors.Is(e, store.ErrDecided) || errors.Is(e, ErrUnrecorded) {
			err = errors.Join(err, e)
		}
	}
	return err
}
