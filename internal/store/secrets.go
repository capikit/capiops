package store

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/capikit/capiops/internal/secret"
	"github.com/uptrace/bun"
)

type secretRow struct {
	bun.BaseModel `bun:"table:secrets"`
	Name          string            `bun:",pk"`
	Sealed        []byte            `bun:",notnull"`
	Updated       int64             `bun:",notnull"`
	Kind          secret.Kind       `bun:",notnull"`
	Public        map[string]string `bun:",notnull,type:text"`
	Hidden        []string          `bun:",notnull,type:text"`
	Tasks         bool              `bun:",notnull"`
	Description   string            `bun:",notnull"`
	Created       *int64            `bun:","`
	CreatedBy     string            `bun:",notnull"`
	UpdatedBy     string            `bun:",notnull"`
	Used          *int64            `bun:","`
	Expires       *int64            `bun:","`
}

// Secret is what can be known of one: never a secret field.
type Secret struct {
	Name        string      `json:"name"`
	Kind        secret.Kind `json:"kind"`
	Description string      `json:"description,omitempty"`
	// Fields are the ones that are not secret, with their values, and Hidden the
	// names of the ones that are.
	Fields map[string]string `json:"fields"`
	Hidden []string          `json:"hidden"`
	// Tasks is, of an SSH key, that the tasks can also use what is secret in it.
	Tasks bool `json:"tasks,omitempty"`
	// Who made it, and who changed it last, to read. Empty when it is not known.
	Created   *time.Time `json:"created,omitempty"`
	CreatedBy string     `json:"created_by,omitempty"`
	Updated   time.Time  `json:"updated"`
	UpdatedBy string     `json:"updated_by,omitempty"`
	Used      *time.Time `json:"used,omitempty"` // the last time, more or less
	Expires   *time.Time `json:"expires,omitempty"`
}

// About is what the files of a project need to know of it.
func (s Secret) About() secret.About {
	return secret.About{Name: s.Name, Kind: s.Kind, Public: s.Fields, Has: s.Hidden, Tasks: s.Tasks}
}

func secretOf(r secretRow) Secret {
	return Secret{Name: r.Name, Kind: r.Kind, Description: r.Description, Fields: r.Public, Hidden: r.Hidden, Tasks: r.Tasks,
		Created: timeOf(r.Created), CreatedBy: r.CreatedBy, Updated: time.UnixMilli(r.Updated), UpdatedBy: r.UpdatedBy, Used: timeOf(r.Used), Expires: timeOf(r.Expires)}
}

func (s *Store) Secrets(ctx context.Context) ([]Secret, error) {
	var rows []secretRow
	if err := s.db.NewSelect().Model(&rows).ExcludeColumn("sealed").Order("name").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]Secret, len(rows))
	for i, r := range rows {
		out[i] = secretOf(r)
	}
	return out, nil
}

func (s *Store) Secret(ctx context.Context, name string) (one *Secret, sealed []byte, err error) {
	r := secretRow{Name: name}
	if err := s.db.NewSelect().Model(&r).WherePK().Scan(ctx); err != nil {
		return nil, nil, notFound(err)
	}
	out := secretOf(r)
	return &out, r.Sealed, nil
}

// ErrSecretChanged is that somebody else changed it between the reading and the
// writing.
var ErrSecretChanged = errors.New("somebody else changed this secret just now: look at it again, and try once more")

// SetSecret writes one whole. before is how it was sealed when it was read, or
// nil for a new one: what is sealed goes with the rest of the row, so half of a
// change never stays.
func (s *Store) SetSecret(ctx context.Context, x Secret, sealed, before []byte) error {
	r := &secretRow{Name: x.Name, Sealed: sealed, Updated: now(), Kind: x.Kind, Public: x.Fields, Hidden: append([]string{}, x.Hidden...), Tasks: x.Tasks,
		Description: x.Description, UpdatedBy: x.UpdatedBy}
	if r.Public == nil {
		r.Public = map[string]string{}
	}
	slices.Sort(r.Hidden)
	if x.Expires != nil {
		at := x.Expires.UnixMilli()
		r.Expires = &at
	}
	var err error
	if before == nil {
		r.Created, r.CreatedBy = &r.Updated, x.UpdatedBy
		err = one(s.db.NewInsert().Model(r).On("CONFLICT (name) DO NOTHING").Exec(ctx))
	} else {
		err = one(s.db.NewUpdate().Model(r).ExcludeColumn("created", "created_by", "used").WherePK().Where("sealed = ?", before).Exec(ctx))
	}
	if errors.Is(err, ErrNotFound) {
		return ErrSecretChanged
	}
	return err
}

func (s *Store) DeleteSecret(ctx context.Context, name string) error {
	return one(s.db.NewDelete().Model(&secretRow{Name: name}).WherePK().Exec(ctx))
}

// usedEvery is how old the last use has to be to write another one.
const usedEvery = time.Hour

// UseSecrets writes down that they were used now, more or less.
func (s *Store) UseSecrets(ctx context.Context, names []string) error {
	if len(names) == 0 {
		return nil
	}
	at := now()
	_, err := s.db.NewUpdate().Model((*secretRow)(nil)).Set("used = ?", at).
		Where("name IN (?)", bun.List(names)).Where("used IS NULL OR used < ?", at-usedEvery.Milliseconds()).Exec(ctx)
	return err
}
