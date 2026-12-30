// Package store keeps what the program remembers in SQLite files, using bun.
// Home is of the directory with all projects: who can come in, and the key that
// the master password opens. Store is of one project: its sealed secrets and
// every run, step by step, as it happens. All interfaces read from here, so none
// of them can be behind the others.
//
// One file per resource, named after its table, holds the type of its row and
// its queries. The rows are apart from what the rest of the program sees. The
// schema lives in package migrations; schema_test.go fails when a row and the
// database disagree.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
	"github.com/uptrace/bun/migrate"

	"github.com/capikit/capiops/internal/store/migrations"
)

// ErrNotFound means there is no such row.
var ErrNotFound = errors.New("not found")

// file is what both databases have.
type file struct{ db *bun.DB }

type (
	Home  struct{ file }
	Store struct{ file }
)

func OpenHome(path string) (*Home, error) {
	f, err := open(path, migrations.Home)
	return &Home{f}, err
}

func Open(path string) (*Store, error) {
	f, err := open(path, migrations.Project)
	return &Store{f}, err
}

func open(path string, schema *migrate.Migrations) (none file, err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return none, err
	}
	// Created here so that only its owner can read it from the start.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return none, err
	}
	if err := f.Close(); err != nil {
		return none, err
	}
	// Two commands can start together, and only one creates the database.
	lock := flock.New(path + ".lock")
	if err := lock.Lock(); err != nil {
		return none, err
	}
	defer func() { _ = lock.Unlock() }()
	// More than one program uses the file at once: the web interface and the terminal.
	q := url.Values{"_pragma": {"busy_timeout(10000)", "journal_mode(WAL)", "synchronous(NORMAL)", "foreign_keys(1)"}, "_txlock": {"immediate"}}
	db, err := sql.Open(sqliteshim.ShimName, (&url.URL{Scheme: "file", Path: path, RawQuery: q.Encode()}).String())
	if err != nil {
		return none, err
	}
	s := file{bun.NewDB(db, sqlitedialect.New())}
	if err := s.migrate(context.Background(), schema); err != nil {
		_ = db.Close()
		return none, fmt.Errorf("database %s: %w", path, err)
	}
	return s, nil
}

// Copy writes the whole database, as it is now, to a new file. Others can go on
// using it meanwhile. Only its owner can read it, like the one it comes from.
func (s file) Copy(ctx context.Context, path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "VACUUM INTO ?", path)
	return err
}

func (s file) Close() error { return s.db.Close() }

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// one is for a change of a row that has to exist.
func one(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrNotFound)
	}
	return nil
}

// Times are kept in milliseconds.
func now() int64 { return time.Now().UnixMilli() }
