package app

import (
	"cmp"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/sethvargo/go-diceware/diceware"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// Home is where all projects are, each one in a directory of its own. It has what
// is of all of them: the master password and who can come in.
type Home struct {
	Dir string
	// Conf is the directory of the settings that are for all projects.
	Conf  string
	Store *store.Home
	Vault *vault.Vault
	// Version is the one of this program, for the modules that need a newer one.
	Version string
	// Log gets each change too. Nobody, until a server says where.
	Log *slog.Logger
	// Central is the one of a server, where there are other people to approve
	// something.
	Central bool

	ctx  context.Context // of the runs: they outlive the request that started them
	stop context.CancelFunc

	mu    sync.Mutex
	open  map[string]*App
	old   []*App       // of projects whose directory is another one now
	going atomic.Int64 // runs of this program

	backups chan struct{} // one at a time
	hashes  chan struct{} // the passwords that are checked now
	names   *naming       // of a server: its name on the network
	// Who was asked for something and did not answer yet: who is in, who wants to come
	// in with a passkey, and with a company. Each has its own place, so that who is
	// outside never takes the one of who is in.
	devices, strangers, trips devices
	wrongs                    wrongs // of a directory
	seconds                   wrongs // of the second step, in the browsers where that person came in before
	out                       out    // who was taken out and could not be saved
}

// All is every project, in what a user can do.
const All = "all"

// ErrProjectTaken is for the name of a project that exists.
var ErrProjectTaken = errors.New("there is already a project, or another directory, with this name")

// HostsTemplate only says where to begin: the hosts are written below it, and
// examples there would be in the way.
//
//go:embed skeleton/hosts.yaml
var HostsTemplate string

// IsHome says whether a directory was already used as one.
func IsHome(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, files.Private, files.HomeDatabase))
	return err == nil
}

// OpenHome also makes it, when it is not there. Without conf, the settings are
// in the same directory.
func OpenHome(dir, conf string) (*Home, error) {
	conf = cmp.Or(conf, dir)
	for _, d := range []string{dir, conf} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
	}
	s, err := store.OpenHome(filepath.Join(dir, files.Private, files.HomeDatabase))
	if err != nil {
		return nil, err
	}
	v, err := vault.New(s, filepath.Join(dir, files.Private, files.ServerKey))
	if err == nil {
		err = hide(dir)
	}
	if err != nil {
		return nil, errors.Join(err, s.Close())
	}
	ctx, stop := context.WithCancelCause(context.Background())
	return &Home{Dir: dir, Conf: conf, Store: s, Vault: v, Log: slog.New(slog.DiscardHandler), ctx: ctx, stop: func() { stop(core.ErrClosed) }, open: map[string]*App{}, backups: make(chan struct{}, 1), hashes: make(chan struct{}, mostHashing), names: newNaming()}, nil
}

// hide keeps keys and history out of Git, whatever is done with the directory.
func hide(dir string) error {
	ignore := filepath.Join(dir, files.Private, ".gitignore")
	if _, err := os.Stat(ignore); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.WriteFile(ignore, []byte("*\n"), 0o600)
}

// Busy says whether this program is running something.
func (h *Home) Busy() bool { return h.going.Load() > 0 }

// Close stops the runs of this program and waits for them to say so.
func (h *Home) Close() error {
	h.stop()
	h.mu.Lock()
	defer h.mu.Unlock()
	var err error
	for _, a := range h.old {
		err = errors.Join(err, a.close())
	}
	for _, a := range h.open {
		err = errors.Join(err, a.close())
	}
	return errors.Join(err, h.Store.Close())
}

// projects is the directory, inside the home, of all of them.
const projects = "projects"

func (h *Home) at(name string) string { return filepath.Join(h.Dir, projects, name) }

// Projects are the directories that have a hosts.yaml, and the links to the ones
// that a person keeps in another place. A link that leads nowhere is there too:
// a project never goes away without anyone being told.
func (h *Home) Projects() ([]string, error) {
	all, err := os.ReadDir(filepath.Join(h.Dir, projects))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	out := []string{}
	for _, e := range all {
		if h.isProject(e) || e.Type() == fs.ModeSymlink && named(e.Name()) {
			out = append(out, e.Name())
		}
	}
	return out, nil
}

func (h *Home) isProject(e fs.DirEntry) bool {
	if !e.IsDir() || !named(e.Name()) {
		return false
	}
	_, err := os.Stat(filepath.Join(h.at(e.Name()), project.HostsFile))
	return err == nil
}

func named(name string) bool { return !strings.HasPrefix(name, ".") && name != All }

// Kept says whether the files of a project are only in the data of capiops, and
// not in a directory that somebody chose.
func (h *Home) Kept(name string) bool {
	_, err := os.Readlink(h.at(name))
	return err != nil
}

// GoneError is a project of the list whose directory was moved or deleted.
type GoneError struct{ Name, Dir string }

func (e *GoneError) Error() string {
	return fmt.Sprintf("the project %q is not in %s anymore. If you moved it, run `cops init --name %s` in its new place. To take it out of the list: `cops project delete %s`", e.Name, e.Dir, e.Name, e.Name)
}

// Where is the directory of a project, also of one that is a link.
func (h *Home) Where(name string) (string, error) {
	all, err := h.Projects()
	if err != nil {
		return "", err
	}
	if !has(all, name) {
		return "", fmt.Errorf("the project %q: %w", name, store.ErrNotFound)
	}
	at := h.at(name)
	to, err := os.Readlink(at)
	if err != nil {
		return at, nil
	}
	dir, err := filepath.EvalSymlinks(at)
	if err == nil {
		_, err = os.Stat(filepath.Join(dir, project.HostsFile))
	}
	if errors.Is(err, fs.ErrNotExist) {
		return "", &GoneError{Name: name, Dir: to}
	}
	return dir, err
}

// Around is the project that has a directory inside of it, or nothing.
func (h *Home) Around(dir string) (string, error) {
	all, err := h.Projects()
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	found, longest := "", ""
	for _, name := range all {
		at, err := h.Where(name)
		if err != nil {
			continue
		}
		if real, err := filepath.EvalSymlinks(at); err == nil && inside(real, dir) && len(real) > len(longest) {
			found, longest = name, real
		}
	}
	return found, nil
}

func inside(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}

// Project opens one, and keeps it open. One that was deleted and made again
// with the same name is another one.
func (h *Home) Project(name string) (*App, error) {
	dir, err := h.Where(name)
	if err != nil {
		return nil, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	path := filepath.Join(dir, files.Private, files.Database)
	if a := h.open[name]; a != nil {
		if now, err := os.Stat(path); err == nil && os.SameFile(now, a.file) {
			return a, nil
		}
		h.old = append(h.old, a)
		delete(h.open, name)
	}
	s, err := store.Open(path)
	if err != nil {
		return nil, err
	}
	file, err := os.Stat(path)
	if err == nil {
		err = hide(dir)
	}
	if err != nil {
		return nil, errors.Join(err, s.Close())
	}
	a := &App{Name: name, Dir: dir, Store: s, Vault: h.Vault.Of(s), home: h, file: file, ctx: h.ctx, outputs: map[int64]string{}, traces: map[int64][2][]string{}, began: map[int64]map[string]Began{}, stuck: map[string]error{}, stops: map[int64]func(){}}
	h.open[name] = a
	return a, nil
}

var projectName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

func checkProjectName(name string) error {
	if !projectName.MatchString(name) || name == All {
		return Invalid(fmt.Errorf("%q cannot be the name of a project: use lowercase letters, numbers, - and _, as in web-shop", name))
	}
	return nil
}

// Create makes a project, with its files ready to be changed. Without dir it
// stays with the others; dir is another place, that a person chose. What is
// already there is kept, so this is also how one that exists comes in.
func (h *Home) Create(name, dir string) error {
	if err := checkProjectName(name); err != nil {
		return err
	}
	at := h.at(name)
	if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
		return err
	}
	if dir != "" {
		if other, err := h.is(dir); err != nil || other != "" {
			return cmp.Or(err, Invalid(fmt.Errorf("%s is already the project %q", dir, other)))
		}
	}
	if dir != "" && h.owns(dir, name) {
		// It is among the others already, or was asked for right above them.
		if err := os.MkdirAll(at, 0o755); err != nil {
			return err
		}
		return start(at)
	}
	if dir == "" {
		if err := os.Mkdir(at, 0o755); errors.Is(err, fs.ErrExist) {
			return ErrProjectTaken
		} else if err != nil {
			return err
		}
		return start(at)
	}
	dir, err := whole(dir)
	if err != nil {
		return Invalid(err)
	}
	_, err = os.Lstat(at)
	taken := err == nil
	if taken {
		// Before anything is made in dir: a no leaves nothing behind.
		var gone *GoneError
		if _, err := h.Where(name); !errors.As(err, &gone) {
			return ErrProjectTaken
		}
		// In its new place or, after being deleted, again in the same one.
		if !used(dir) && resolved(dir) != gone.Dir {
			return Invalid(gone)
		}
	}
	if dir, err = h.outside(dir); err != nil {
		return Invalid(err)
	}
	if taken {
		if err := os.Remove(at); err != nil {
			return err
		}
	}
	if err := start(dir); err != nil {
		return Invalid(err)
	}
	if err = os.Symlink(dir, at); errors.Is(err, fs.ErrExist) {
		return ErrProjectTaken
	}
	return err
}

// owns says whether a directory is the one that a project with this name has
// among the others, or in the home itself, where nobody would look for it.
func (h *Home) owns(dir, name string) bool {
	dir = filepath.Clean(dir)
	return dir == h.at(name) || dir == filepath.Join(h.Dir, name)
}

// used says whether dir has a project that already ran something: one that is not
// where it was is then the same one, in its new place.
func used(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, files.Private, files.Database))
	return err == nil
}

// resolved is dir without links, also when it does not exist yet.
func resolved(dir string) string {
	rest := ""
	for {
		if to, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(to, rest)
		}
		up := filepath.Dir(dir)
		if up == dir {
			return filepath.Join(dir, rest)
		}
		dir, rest = up, filepath.Join(filepath.Base(dir), rest)
	}
}

// whole is the path that a person wrote, from the root.
func whole(dir string) (string, error) {
	if rest, ok := strings.CutPrefix(dir, "~/"); ok {
		if user, err := os.UserHomeDir(); err == nil && user != "" {
			dir = filepath.Join(resolved(user), rest)
		}
	}
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("write the whole path of the directory, like ~/work/servers or /srv/servers, and not %q", dir)
	}
	return filepath.Clean(dir), nil
}

// start writes what a project does not have yet.
func start(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, project.HostsFile)); err == nil {
		return nil
	}
	for _, d := range []string{"tasks", "templates", "files", "modules"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			return err
		}
	}
	if err := write(filepath.Join(dir, config.File), config.Template(config.Project)); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	// The last one, because it is what makes it a project.
	return write(filepath.Join(dir, project.HostsFile), HostsTemplate)
}

// write never replaces a file.
func write(path, text string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	return errors.Join(err, f.Close())
}

// outside makes the directory that a person chose for a project, from whole, when
// it can be one, and gives its real path.
func (h *Home) outside(dir string) (string, error) {
	user, _ := os.UserHomeDir()
	if real, err := filepath.EvalSymlinks(user); err == nil {
		user = real
	}
	if err := h.fits(dir, user); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	if err := h.fits(dir, user); err != nil { // it can have been a link
		return "", err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	// Tasks can run commands on this computer, as who runs capiops.
	if info.Mode()&0o002 != 0 {
		return "", fmt.Errorf("any user of this computer can write in %s, and so change what your tasks do. Use another directory, or run: chmod o-w %s", dir, dir)
	}
	text, err := os.ReadFile(filepath.Join(dir, config.File))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err := config.Check(config.Project, text); err != nil {
		return "", fmt.Errorf("%s has a %s that is not of a project of capiops. Use a directory only for the project, like %s: %w", dir, config.File, filepath.Join(dir, "servers"), err)
	}
	return dir, nil
}

// is gives the name of the project that is exactly in a directory, or nothing.
func (h *Home) is(dir string) (string, error) {
	name, err := h.Around(dir)
	if err != nil || name == "" {
		return "", err
	}
	at, err := h.Where(name)
	if err != nil {
		return "", err
	}
	a, err := os.Stat(at)
	b, other := os.Stat(dir)
	if err == nil && other == nil && os.SameFile(a, b) {
		return name, nil
	}
	return "", nil
}

// fits refuses the directories that have much more than a project, because a
// backup takes all that is inside.
func (h *Home) fits(dir, user string) error {
	home := h.Dir
	if real, err := filepath.EvalSymlinks(home); err == nil {
		home = real
	}
	if inside(dir, user) || inside(dir, home) || inside(dir, h.Dir) {
		return fmt.Errorf("%s has much more than a project. Use a directory only for it, like %s", dir, filepath.Join(dir, "servers"))
	}
	if inside(home, dir) || inside(h.Dir, dir) {
		return fmt.Errorf("%s is where capiops keeps its data. Choose another directory, or give the project a name here: `cops init NAME`", dir)
	}
	return nil
}

// SuggestPassword gives a master password that nobody guesses and a person can
// type: six words, with more than 75 bits.
func SuggestPassword() (string, error) {
	words, err := diceware.Generate(6)
	return strings.Join(words, "-"), err
}

func (h *Home) Settings() ([]config.Setting, error) { return settings(config.Home, h.Conf) }

func (h *Home) SetSetting(ctx context.Context, name, value string) error {
	if name == config.RunHere && askerOf(ctx).Agent {
		if server, err := h.guards(ctx); err != nil || server {
			return cmp.Or(err, denied("an AI agent does not allow tasks on the server itself: a person does it, in the browser or in the terminal"))
		}
	}
	c, err := set(config.Home, h.Conf, h.Dir, name, value)
	if err != nil || c.Before == c.After {
		return err
	}
	return h.changed(ctx, c)
}

// fresh says whether nobody used it yet. The owner has to come in to restore a
// backup, so they do not count.
func (h *Home) fresh(ctx context.Context) (bool, error) {
	st, err := h.Vault.Status(ctx)
	if err != nil || st.Exists && !st.Alone { // a server makes its own at once
		return false, err
	}
	users, err := h.Store.Users(ctx)
	if err != nil || slices.ContainsFunc(users, func(u store.User) bool { return !u.Owner }) {
		return false, err
	}
	all, err := h.Projects()
	return len(all) == 0, err
}

func has(all []string, name string) bool { return slices.Contains(all, name) }
