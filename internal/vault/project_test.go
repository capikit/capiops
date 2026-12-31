package vault

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
)

// What is written in the database cannot be moved from one secret to another, nor
// changed in the part that can be read.
func TestSealedInItsPlace(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	v := open(t, dir, "")
	if err := v.Create(ctx, "a long password"); err != nil {
		t.Fatal(err)
	}
	login := func(name, user, password string) {
		t.Helper()
		if err := v.Save(ctx, store.Secret{Name: name, Kind: secret.Login, Fields: map[string]string{"user": user}, UpdatedBy: "ana"}, map[string]string{"password": password}, nil); err != nil {
			t.Fatal(err)
		}
	}
	login("one", "ana", "first")
	login("two", "bob", "second")
	key := store.Secret{Name: "key", Kind: secret.SSHKey, Fields: map[string]string{"public_key": "ssh-ed25519 A"}}
	if err := v.Save(ctx, key, map[string]string{"private_key": "PRIVATE"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := v.Set(ctx, "text", "x", ""); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Get(ctx, "one.password"); err != nil || got != "first" {
		t.Fatalf("%q %v", got, err)
	}
	if got, err := v.Get(ctx, "one.user"); err != nil || got != "ana" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := v.Get(ctx, "one"); err == nil || !strings.Contains(err.Error(), "vault.one.password") {
		t.Error(err)
	}
	if _, err := v.Get(ctx, "key.private_key"); err == nil || !strings.Contains(err.Error(), "not for tasks") {
		t.Error(err)
	}

	db, err := sql.Open("sqlite", filepath.Join(dir, "one.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for change, ref := range map[string]string{
		"UPDATE secrets SET sealed = (SELECT sealed FROM secrets WHERE name = 'two') WHERE name = 'one'":  "one.password",
		`UPDATE secrets SET public = '{"user":"root"}' WHERE name = 'two'`:                                "two.password",
		"UPDATE secrets SET tasks = 1 WHERE name = 'key'":                                                 "key.private_key",
		`UPDATE secrets SET kind = 'text', hidden = '["value"]' WHERE name = 'two'`:                       "two",
		"UPDATE secrets SET sealed = (SELECT sealed FROM secrets WHERE name = 'one') WHERE name = 'text'": "text",
	} {
		if _, err := db.Exec(change); err != nil {
			t.Fatal(err)
		}
		if got, err := v.Get(ctx, ref); err == nil {
			t.Errorf("%s: it opened, with %q", change, got)
		}
	}
}

// Two people that change the same secret do not mix what each one wrote.
func TestSaveOverAnother(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	v := open(t, dir, "")
	if err := errors.Join(v.Create(ctx, "a long password"), v.Set(ctx, "a", "1", "ana")); err != nil {
		t.Fatal(err)
	}
	s, hidden, sealed, err := v.Reveal(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Set(ctx, "a", "2", "bob"); err != nil {
		t.Fatal(err)
	}
	if err := v.Save(ctx, *s, hidden, sealed); !errors.Is(err, store.ErrSecretChanged) {
		t.Error(err)
	}
	if err := v.Save(ctx, *s, hidden, nil); !errors.Is(err, store.ErrSecretChanged) {
		t.Error(err)
	}
	now, _, _, err := v.Reveal(ctx, "a")
	if err != nil || now.CreatedBy != "ana" || now.UpdatedBy != "bob" || now.Created == nil {
		t.Errorf("%+v %v", now, err)
	}
}

// A secret of before there were kinds is a text: it opens, and works the same.
func TestSecretOfBefore(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	v := open(t, dir, "")
	if err := errors.Join(v.Create(ctx, "a long password"), v.Set(ctx, "old", "as it was", "ana")); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "one.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, column := range []string{"kind", "public", "hidden", "tasks", "description", "created", "created_by", "updated_by", "used", "expires"} {
		if _, err := db.Exec("ALTER TABLE secrets DROP COLUMN " + column); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("DELETE FROM bun_migrations WHERE name = '20261231000050'"); err != nil {
		t.Fatal(err)
	}
	again := v.Vault.Of(project(t, dir, "one"))
	if got, err := again.Get(ctx, "old"); err != nil || got != "as it was" {
		t.Fatalf("%q %v", got, err)
	}
	s, _, _, err := again.Reveal(ctx, "old")
	if err != nil || s.Kind != secret.Text || s.Created != nil || s.CreatedBy != "" || s.Updated.IsZero() {
		t.Errorf("%+v %v", s, err)
	}
	if err := again.Set(ctx, "old", "another", "bob"); err != nil {
		t.Error(err)
	}
}
