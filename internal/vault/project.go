package vault

import (
	"context"
	"crypto/cipher"
	"errors"
	"fmt"
	"sync"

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

func (p *Project) Set(ctx context.Context, name, value string) error {
	b, err := p.Seal(ctx, []byte(value), "secret:"+name)
	if err != nil {
		return err
	}
	return p.store.SetSecret(ctx, name, b)
}

func (p *Project) Get(ctx context.Context, name string) (string, error) {
	b, err := p.store.Secret(ctx, name)
	if errors.Is(err, store.ErrNotFound) {
		return "", fmt.Errorf("the secret %q is not in the vault: save it with `cops vault set %s`", name, name)
	}
	if err != nil {
		return "", err
	}
	value, err := p.Unseal(ctx, b, "secret:"+name)
	return string(value), err
}
