package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/backup"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// Backup is a file with all projects, or with one. Close deletes it.
type Backup struct {
	io.ReadCloser
	Name string // the one to save it with
	Size int64
}

// temporary is a file in a directory that goes away with it.
type temporary struct {
	*os.File
	dir string
}

func (t temporary) Close() error { return errors.Join(t.File.Close(), os.RemoveAll(t.dir)) }

// turn waits until no other backup is made or restored here. To make a password
// hard to guess, opening a file takes 256 MB of memory on purpose: many at once
// would not fit in a small server. done gives the memory back at once.
func (h *Home) turn(ctx context.Context) (done func(), err error) {
	select {
	case h.backups <- struct{}{}:
		return func() { debug.FreeOSMemory(); <-h.backups }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// BackupName is what a backup is called when nobody says it.
func BackupName(project string) string {
	if project != "" {
		project = "-" + project
	}
	return "capiops" + project + "-" + time.Now().Format("2006-01-02-1504") + backup.Ext
}

// Backup makes one, of a project or, without its name, of all of them. It reads
// it until the end before giving it: one that does not open is only found out on
// the day it is needed.
func (h *Home) Backup(ctx context.Context, password, only string) (b *Backup, err error) {
	done, err := h.turn(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	if password, err = h.Vault.Password(ctx, password); err != nil {
		return nil, err
	}
	names, err := h.Projects()
	if err != nil {
		return nil, err
	}
	if only != "" {
		if !has(names, only) {
			return nil, fmt.Errorf("the project %q: %w", only, store.ErrNotFound)
		}
		names = []string{only}
	}
	dir, err := os.MkdirTemp(filepath.Join(h.Dir, files.Private), backup.Prefix)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "file"), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		return nil, errors.Join(err, os.RemoveAll(dir))
	}
	b = &Backup{ReadCloser: temporary{f, dir}, Name: BackupName(only)}
	if b.Size, err = h.fill(ctx, temporary{f, dir}, password, only, names); err != nil {
		return nil, errors.Join(err, b.Close())
	}
	if err := h.changed(ctx, store.Change{Project: only, Action: "backup", Target: cmp.Or(only, "all projects")}); err != nil {
		h.Log.Error("a backup was not given, because of the audit")
		return nil, errors.Join(errors.New("the backup was not given: it could not be written in the audit"), b.Close())
	}
	return b, nil
}

func (h *Home) fill(ctx context.Context, b temporary, password, only string, names []string) (size int64, err error) {
	in := backup.Content{Trees: map[string]string{}, Databases: map[string]string{}}
	if only == "" {
		// Any of the two can be a link, and what it leads to is what goes.
		dir, err := filepath.EvalSymlinks(h.Dir)
		if err != nil {
			return 0, err
		}
		in.Trees[""] = dir
		conf, err := filepath.EvalSymlinks(filepath.Join(h.Conf, config.File))
		if err == nil {
			in.Trees[config.File] = conf
		} else if !errors.Is(err, os.ErrNotExist) {
			return 0, err
		}
	}
	home := filepath.Join(b.dir, files.HomeDatabase)
	in.Databases[path.Join(files.Private, files.HomeDatabase)] = home
	for i, name := range names {
		a, err := h.Project(name)
		if err != nil {
			return 0, err
		}
		to := filepath.Join(b.dir, fmt.Sprintf("%d.db", i))
		if err := a.Store.Copy(ctx, to); err != nil {
			return 0, err
		}
		in.Trees[path.Join(projects, name)] = a.Dir
		in.Databases[path.Join(projects, name, files.Private, files.Database)] = to
	}
	if only == "" {
		if err := h.Store.Copy(ctx, home); err != nil {
			return 0, err
		}
		if err := h.closed(ctx, home, password); err != nil {
			return 0, err
		}
	} else if err := h.alone(ctx, home, in.Databases[path.Join(projects, only, files.Private, files.Database)], password); err != nil {
		return 0, err
	}
	err = backup.Write(ctx, b, in, password)
	debug.FreeOSMemory() // before reading it, which takes as much again
	if err == nil {
		size, err = b.Seek(0, io.SeekCurrent)
	}
	if err == nil {
		_, err = b.Seek(0, io.SeekStart)
	}
	if err == nil {
		err = backup.Check(b, password)
	}
	if err == nil {
		_, err = b.Seek(0, io.SeekStart)
	}
	return size, err
}

// closed makes the password of the backup open the vault in it. The key of a
// server stays there, and so do the codes and the browsers that are open.
func (h *Home) closed(ctx context.Context, home, password string) (err error) {
	to, err := store.OpenHome(home)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, to.Close()) }()
	return errors.Join(to.ForgetWaysIn(ctx), h.Vault.CloseFor(ctx, to, password))
}

// alone makes a home for one project, that has nothing of the others: no user,
// and another key for the vault.
func (h *Home) alone(ctx context.Context, home, db, password string) (err error) {
	to, err := store.OpenHome(home)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, to.Close()) }()
	mine, err := h.Vault.With(ctx, password)
	if errors.Is(err, vault.ErrNoVault) {
		return nil
	}
	if err != nil {
		return err
	}
	other, err := vault.CreateWith(ctx, to, password)
	if err != nil {
		return err
	}
	return move(ctx, db, mine, other)
}

// move gives a project, by its database, to another vault.
func move(ctx context.Context, db string, from, to *vault.Vault) error {
	s, err := store.Open(db)
	if err != nil {
		return err
	}
	return errors.Join(from.Of(s).MoveTo(ctx, to), s.Close())
}

// void ends what waited for approval when the backup was made: it was asked in
// another moment, and maybe to other people.
func void(ctx context.Context, db string) error {
	if _, err := os.Stat(db); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	s, err := store.Open(db)
	if err != nil {
		return err
	}
	return errors.Join(s.VoidApprovals(ctx, "it came in a backup"), s.Close())
}

// room is how to give their names to other projects. Only one that is in a
// directory that somebody chose can leave the list: the others are renamed.
func (h *Home) room(taken []string) string {
	var kept, commands, how []string
	for _, name := range taken {
		if h.Kept(name) {
			kept = append(kept, name)
		} else {
			commands = append(commands, "`cops project delete "+name+"`")
		}
	}
	if len(commands) > 0 {
		how = append(how, "take it out of the list with "+strings.Join(commands, " and ")+", which deletes no file")
	}
	if len(kept) > 0 {
		word := "directory"
		if len(kept) > 1 {
			word = "directories"
		}
		how = append(how, "rename the "+word+" "+strings.Join(kept, ", ")+" in "+filepath.Join(h.Dir, projects))
	}
	how[0] = strings.ToUpper(how[0][:1]) + how[0][1:]
	return strings.Join(how, ", and ")
}

// Restored says what came from a backup.
type Restored struct {
	Projects []string `json:"projects"`
	// Whole is when the home was new, so the users, the keys and the master
	// password came too.
	Whole bool `json:"whole"`
}

// Restore brings the projects of a backup, or only one of them. It never writes
// over a project: when one of them exists, nothing is changed.
func (h *Home) Restore(ctx context.Context, r io.Reader, password, only string) (out Restored, err error) {
	done, err := h.turn(ctx)
	if err != nil {
		return out, err
	}
	defer done()
	dir, err := os.MkdirTemp(filepath.Join(h.Dir, files.Private), backup.Prefix)
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	if err := backup.Extract(r, password, dir); err != nil {
		return out, Invalid(err)
	}
	from, err := store.OpenHome(filepath.Join(dir, files.Private, files.HomeDatabase))
	if err != nil {
		return out, Invalid(err)
	}
	defer func() { err = errors.Join(err, from.Close()) }()
	theirHome := &Home{Dir: dir}
	all, err := theirHome.Projects()
	if err != nil {
		return out, err
	}
	// A link would be to something of the other computer.
	all = slices.DeleteFunc(all, func(name string) bool {
		info, err := os.Lstat(theirHome.at(name))
		return err != nil || !info.IsDir()
	})
	if only != "" {
		if !has(all, only) {
			return out, Invalid(fmt.Errorf("the backup has no project %q. It has: %s", only, strings.Join(all, ", ")))
		}
		all = []string{only}
	}
	if out.Projects = all; only == "" {
		if out.Whole, err = h.fresh(ctx); err != nil {
			return out, err
		}
	}
	taken := slices.DeleteFunc(slices.Clone(all), func(name string) bool {
		_, err := os.Lstat(h.at(name))
		return errors.Is(err, os.ErrNotExist)
	})
	if len(taken) > 0 {
		return out, fmt.Errorf("%w: %s. A backup never replaces one. %s. Or say which other project to bring, with --project", ErrProjectTaken, strings.Join(taken, ", "), h.room(taken))
	}

	for _, name := range all {
		if err := void(ctx, filepath.Join(theirHome.at(name), files.Private, files.Database)); err != nil {
			return out, err
		}
	}
	theirs, err := vault.OpenWith(ctx, from, password)
	switch {
	case errors.Is(err, vault.ErrNoVault): // so the projects have no secrets
	case err != nil:
		return out, Invalid(fmt.Errorf("the vault of the backup: %w", err))
	case !out.Whole:
		for _, name := range all {
			if err := move(ctx, filepath.Join(theirHome.at(name), files.Private, files.Database), theirs, h.Vault); err != nil {
				return out, err
			}
		}
	}
	if err := h.place(theirHome, all); err != nil {
		return out, err
	}
	// What was brought is there, whatever happens next.
	var lost error
	for _, name := range all {
		lost = cmp.Or(lost, h.changed(ctx, store.Change{Project: name, Action: "restore", Target: name}))
	}
	if !out.Whole {
		return out, lost
	}
	sealed, err := h.sealedFor(ctx, theirs)
	if err != nil {
		return out, err
	}
	if err := h.Store.Adopt(ctx, from, sealed); err != nil {
		return out, err
	}
	lost = cmp.Or(lost, h.changed(ctx, store.Change{Action: "restore", Target: "users, keys, settings and vault"}))
	conf := filepath.Join(h.Conf, config.File)
	if _, err := os.Stat(conf); errors.Is(err, os.ErrNotExist) {
		// Written again, because the settings can be on another disk.
		text, err := readIn(dir, config.File)
		if err == nil {
			err = write(conf, string(text))
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return out, err
		}
	}
	for _, name := range []string{files.Private + "/ca.pem", files.Private + "/known_hosts"} {
		if _, err := os.Stat(filepath.Join(h.Dir, name)); errors.Is(err, os.ErrNotExist) {
			if err := os.Rename(filepath.Join(dir, name), filepath.Join(h.Dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return out, err
			}
		}
	}
	if theirs.IsOpen() {
		if err := h.Vault.Open(ctx, password); err != nil {
			return out, err
		}
	}
	return out, lost
}

// readIn does not follow a link to outside of dir.
func readIn(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(name)
}

// place moves the projects to the home: all of them, or none.
func (h *Home) place(from *Home, all []string) error {
	if err := os.MkdirAll(filepath.Join(h.Dir, projects), 0o700); err != nil {
		return err
	}
	for i, name := range all {
		if err := os.Rename(from.at(name), h.at(name)); err != nil {
			for _, back := range all[:i] {
				err = errors.Join(err, os.Rename(h.at(back), from.at(back)))
			}
			return err
		}
	}
	return nil
}

// sealedFor closes again, for the vault that takes the place of the one of here,
// what this server already has: the second step of its owner, its name and the
// login of a company.
func (h *Home) sealedFor(ctx context.Context, theirs *vault.Vault) (out store.Sealed, err error) {
	if theirs == nil || !theirs.IsOpen() || !h.Vault.IsOpen() {
		return out, nil
	}
	again := func(box *[]byte, about string) {
		if err != nil || len(*box) == 0 {
			return
		}
		var text []byte
		if text, err = h.Vault.Unseal(ctx, *box, about); err == nil {
			*box, err = theirs.Seal(ctx, text, about)
		}
	}
	owner, err := h.Store.Owner(ctx)
	if err != nil {
		return out, err
	}
	if x, e := h.Store.SecondStep(ctx, owner); e == nil {
		again(&x.Secret, aboutSecond+owner)
		out.Second = map[string][]byte{owner: x.Secret}
	} else if !errors.Is(e, store.ErrNotFound) {
		return out, e
	}
	if x, e := h.Store.HTTPS(ctx); e == nil {
		again(&x.Token, aboutToken)
		again(&x.Account, aboutAccount)
		again(&x.Certificate, aboutCertificate)
		out.HTTPS = x
	} else if !errors.Is(e, store.ErrNotFound) {
		return out, e
	}
	c, e := h.Store.Company(ctx)
	if e != nil {
		return out, e
	}
	again(&c.OIDCSecret, aboutOIDC)
	again(&c.LDAPPassword, aboutLDAP)
	out.Company = &c
	return out, err
}
