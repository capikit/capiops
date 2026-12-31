// Package app is what capiops does: the home, with all projects, and one open
// project, with its files, its database and its runs. The API is a thin layer
// over it.
package app

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// App is one open project. The home opens it.
type App struct {
	Name  string
	Dir   string
	Vault *vault.Project
	Store *store.Store

	home *Home
	file fs.FileInfo // the database that is open
	ctx  context.Context
	runs sync.WaitGroup

	hosting sync.Mutex // while a step changes the hosts

	mu      sync.Mutex
	outputs map[int64]string           // by event, of the runs of this program that could not be sealed
	traces  map[int64][2][]string      // by event. They are never saved
	began   map[int64]map[string]Began // the step that each host is at, by run of this program
	seen    *remote.Identity           // the last one that was asked for
	stops   map[int64]func()           // each one stops a run of this program
	news    atomic.Int64               // grows with what is saved about the runs of this program

	stuck map[string]error // by schedule, why its time could not be taken. Only RunSchedules uses it
}

func (a *App) close() error {
	a.runs.Wait()
	return a.Store.Close()
}

// Project reads the files again, because they are edited outside.
func (a *App) Project() (*project.Project, error) { return project.Load(a.Dir) }

// sockets is where the open connections are: in memory, when the system has a
// place for that, and with the data when it has not.
func (h *Home) sockets() string {
	if run := os.Getenv("XDG_RUNTIME_DIR"); filepath.IsAbs(run) {
		return filepath.Join(run, "capiops")
	}
	return filepath.Join(h.Dir, files.Private, "ssh")
}

// knownHosts has the servers that were confirmed in the web interface.
func (h *Home) knownHosts() string { return filepath.Join(h.Dir, files.Private, "known_hosts") }

func (a *App) secret(ctx context.Context) project.Secrets {
	return func(name string) (string, error) { return a.Vault.Get(ctx, name) }
}

// CanSeal says whether outputs can be saved. Having no vault, or a closed one,
// is fine; a wrong password is an error.
func (a *App) canSeal(ctx context.Context) (bool, error) {
	st, err := a.Vault.Status(ctx)
	if err != nil && !errors.Is(err, vault.ErrNoVault) {
		return false, err
	}
	return st.Open, nil
}
