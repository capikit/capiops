package vault

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/capikit/capiops/internal/store"
)

// A server has to work when nobody is there, also after it starts again. So its
// vault has no master password: it opens with a random key of that computer.
// systemd keeps the key encrypted and gives it only to the service. Without
// systemd, as in a container, it is in a file that only the server reads.
//
// The key never goes in a backup, whose password closes the vault again.

// Credential is the name that systemd gives to the key.
const Credential = "capiops.server_key"

// EnvCredentials is where systemd says that it is.
const EnvCredentials = "CREDENTIALS_DIRECTORY"

// NewServerKey is one that nobody guesses.
func NewServerKey() string { return rand.Text() + rand.Text() }

// serverKey is empty where there is no server.
func serverKey(file string) (string, error) {
	paths := []string{file}
	if dir := os.Getenv(EnvCredentials); dir != "" {
		paths = []string{filepath.Join(dir, Credential), file}
		_ = os.Unsetenv(EnvCredentials) // it is not for the programs of the tasks
	}
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("the key of the server: %w", err)
		}
		if key := strings.TrimSpace(string(b)); len(key) == len(NewServerKey()) {
			return key, nil
		}
		return "", fmt.Errorf("the key of the server, in %s, is not whole", path)
	}
	return "", nil
}

// Serve makes the vault of a server ready: it makes the key and the vault the
// first time, and opens it. One that still has a master password waits for it
// once more, and from then on opens alone too.
func (v *Vault) Serve(ctx context.Context) error {
	p, _, err := v.sealed(ctx)
	if err != nil && !errors.Is(err, ErrNoVault) {
		return err
	}
	if v.key == "" && !p.Server {
		if v.key, err = makeKey(v.keyFile); err != nil {
			return err
		}
	}
	if err = v.Create(ctx, ""); errors.Is(err, ErrExists) {
		_, err = v.cipher(ctx)
	}
	switch {
	case errors.Is(err, ErrLocked):
		return nil
	case errors.Is(err, ErrServer): // this is the server, and the key is lost
		return ErrKey
	}
	return err
}

func makeKey(path string) (key string, err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	key = NewServerKey()
	_, err = f.WriteString(key + "\n")
	return key, errors.Join(err, f.Sync(), f.Close())
}

// With is this vault for who has the password of a backup: the one of a server
// as it is, or another one, opened by it.
func (v *Vault) With(ctx context.Context, password string) (*Vault, error) {
	p, _, err := v.sealed(ctx)
	if err != nil {
		return nil, err
	}
	if p.Server {
		return v, nil
	}
	return OpenWith(ctx, v.store, password)
}

// CloseFor closes the copy of the vault of a server with a password, for a
// backup. Any other vault goes as it is.
func (v *Vault) CloseFor(ctx context.Context, to *store.Home, password string) error {
	p, _, err := v.sealed(ctx)
	if errors.Is(err, ErrNoVault) || err == nil && !p.Server {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := v.cipher(ctx); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return (&Vault{store: to}).save(ctx, password, v.raw, true)
}
