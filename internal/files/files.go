// Package files changes the files of a project in a way that several programs
// can do at the same time.
package files

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
)

// Private is the folder, inside the project, of what the program keeps.
const Private = ".capiops"

// HomeDatabase is the file, inside Private of the directory with all projects,
// of the users and of the key that the master password opens.
const HomeDatabase = "home.db"

// ServerKey is the file, beside HomeDatabase, of what opens the vault of a server
// when systemd does not keep it. It never goes in a backup.
const ServerKey = "server.key"

// Database is the file, inside Private of a project, of its history and secrets.
const Database = "project.db"

// EditPrefix starts the folder, inside Private, of a copy that is in an editor.
const EditPrefix = "edit-"

// ModulePrefix starts the folder, inside Private, of a module on its way in or
// out of modules/.
const ModulePrefix = "module-"

// Lock makes who also wants to change a file of the project wait. The system
// opens the lock by itself when a program dies.
func Lock(dir string) (unlock func(), err error) {
	if err := os.MkdirAll(filepath.Join(dir, Private), 0o700); err != nil {
		return nil, err
	}
	l := flock.New(filepath.Join(dir, Private, "lock"), flock.SetPermissions(0o600))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if ok, err := l.TryLockContext(ctx, 20*time.Millisecond); err != nil || !ok {
		return nil, fmt.Errorf("another capiops is changing the files of this project: %w", err)
	}
	return func() { _ = l.Close() }, nil
}

// Replace writes a file in one move, so nobody ever reads half of it, not even
// after a power cut.
func Replace(root *os.Root, name string, data []byte, mode fs.FileMode) error {
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	if info, err := root.Stat(name); err == nil {
		mode = info.Mode().Perm()
	}
	tmp := path.Join(path.Dir(name), "."+path.Base(name)+"."+rand.Text())
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err = errors.Join(err, f.Sync(), f.Close()); err == nil {
		err = root.Rename(tmp, name)
	}
	if err != nil {
		return errors.Join(err, root.Remove(tmp))
	}
	return nil
}
