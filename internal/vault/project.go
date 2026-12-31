package vault

import (
	"context"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
)

const aboutProject = "project-key"

// Project seals what is of one project. It is open while the vault is.
type Project struct {
	*Vault
	store *store.Store

	mu   sync.Mutex
	data cipher.AEAD
}

func (v *Vault) Of(s *store.Store) *Project { return &Project{Vault: v, store: s} }

// cipher makes the key of the project the first time that it is needed.
func (p *Project) cipher(ctx context.Context) (cipher.AEAD, error) {
	home, err := p.Vault.cipher(ctx)
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.data != nil {
		return p.data, nil
	}
	wrapped, err := p.store.Key(ctx)
	if errors.Is(err, store.ErrNotFound) {
		if err := p.store.SetKey(ctx, seal(home, random(32), aboutProject), false); err != nil {
			return nil, err
		}
		wrapped, err = p.store.Key(ctx) // another program can have been the first
	}
	if err != nil {
		return nil, err
	}
	raw, err := unseal(home, wrapped, aboutProject)
	if err != nil {
		return nil, errors.New("the secrets of this project are of another vault: bring it with `cops backup` and `cops restore`, instead of copying the directory")
	}
	p.data, err = aead(raw)
	return p.data, err
}

// MoveTo makes another vault open the project, instead of this one.
func (p *Project) MoveTo(ctx context.Context, to *Vault) error {
	wrapped, err := p.store.Key(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	from, err := p.Vault.cipher(ctx)
	if err != nil {
		return err
	}
	other, err := to.cipher(ctx)
	if err != nil {
		return err
	}
	raw, err := unseal(from, wrapped, aboutProject)
	if err != nil {
		return err
	}
	return p.store.SetKey(ctx, seal(other, raw, aboutProject), true)
}

// Seal closes a value. about binds it to its place: moved to another row of the
// database, it does not open.
func (p *Project) Seal(ctx context.Context, value []byte, about string) ([]byte, error) {
	c, err := p.cipher(ctx)
	if err != nil {
		return nil, err
	}
	return seal(c, value, about), nil
}

func (p *Project) Unseal(ctx context.Context, sealed []byte, about string) ([]byte, error) {
	c, err := p.cipher(ctx)
	if err != nil {
		return nil, err
	}
	return unseal(c, sealed, about)
}

// about binds a secret to its row: its name and, for all but a text, what is
// written of it in the clear. Changed in the database, or put in the place of
// another, it does not open.
func about(s store.Secret) (string, error) {
	if s.Kind == secret.Text { // as it was before there were kinds
		return "secret:" + s.Name, nil
	}
	open, err := json.Marshal([]any{s.Kind, s.Fields, s.Hidden, s.Tasks}) // a map goes in order
	return "secret:" + s.Name + "\x00" + string(open), err
}

// Save keeps a secret, whole. before is what Reveal gave, or nil for a new one.
func (p *Project) Save(ctx context.Context, s store.Secret, hidden map[string]string, before []byte) error {
	s.Hidden = slices.Sorted(maps.Keys(hidden))
	text := []byte(hidden[secret.Value])
	if s.Kind != secret.Text {
		var err error
		if text, err = json.Marshal(hidden); err != nil {
			return err
		}
	}
	bound, err := about(s)
	if err != nil {
		return err
	}
	sealed, err := p.Seal(ctx, text, bound)
	if err != nil {
		return err
	}
	return p.store.SetSecret(ctx, s, sealed, before)
}

// Reveal gives one with its secret fields. sealed is for Save, and also changes
// each time that a field does.
func (p *Project) Reveal(ctx context.Context, name string) (s *store.Secret, hidden map[string]string, sealed []byte, err error) {
	s, sealed, err = p.store.Secret(ctx, name)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil, nil, missing(name)
	}
	if err != nil {
		return nil, nil, nil, err
	}
	bound, err := about(*s)
	if err != nil {
		return nil, nil, nil, err
	}
	text, err := p.Unseal(ctx, sealed, bound)
	if err != nil {
		return nil, nil, nil, err
	}
	if s.Kind == secret.Text {
		return s, map[string]string{secret.Value: string(text)}, sealed, nil
	}
	if err := json.Unmarshal(text, &hidden); err != nil {
		return nil, nil, nil, fmt.Errorf("the secret %q is damaged", name) // and not what it has
	}
	return s, hidden, sealed, nil
}

func missing(name string) error {
	return fmt.Errorf("the secret %q is not in the vault: save it with `cops vault set %s`", name, name)
}

// Set keeps one text, new or in the place of another secret.
func (p *Project) Set(ctx context.Context, name, value, by string) error {
	_, sealed, err := p.store.Secret(ctx, name)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	return p.Save(ctx, store.Secret{Name: name, Kind: secret.Text, UpdatedBy: by}, map[string]string{secret.Value: value}, sealed)
}

// Get gives what a task asked for: a name and, for some kinds, a field.
func (p *Project) Get(ctx context.Context, ref string) (string, error) {
	name, field := secret.Split(ref)
	s, _, err := p.store.Secret(ctx, name)
	if errors.Is(err, store.ErrNotFound) {
		return "", missing(name)
	}
	if err != nil {
		return "", err
	}
	// What is wrong with the words is known without opening it.
	if field, err = s.About().Refer(field); err != nil {
		return "", err
	}
	s, hidden, _, err := p.Reveal(ctx, name) // also for what is not secret: only then is it sure
	if err != nil {
		return "", err
	}
	if v, ok := hidden[field]; ok {
		return v, nil
	}
	return s.Fields[field], nil
}
