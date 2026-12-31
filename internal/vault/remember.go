package vault

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
)

// The terminal starts capiops again for each command. So that it does not ask
// for the master password every time, the open vault can be remembered for some
// minutes, like sudo does. What is kept is the key of this vault, and not the
// password, which may be used somewhere else.

// keyName changes with the master password, so that a new one forgets it.
func (v *Vault) keyName(ctx context.Context) string {
	text, wrapped, err := v.store.VaultKey(ctx)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(append([]byte(text), wrapped...))
	return "capiops:" + hex.EncodeToString(sum[:16])
}

// Remember keeps an open vault for some minutes. When the system cannot do it,
// the password is only asked again.
func (v *Vault) Remember(ctx context.Context, minutes int) {
	name := v.keyName(ctx)
	v.mu.Lock()
	defer v.mu.Unlock()
	if name != "" && v.raw != nil && minutes > 0 {
		_ = hold(name, v.raw, minutes*60)
	}
}

// Recall opens the vault if it is remembered, and its time starts again. In a
// program that goes on, it also closes the one that is not remembered anymore.
func (v *Vault) Recall(ctx context.Context, minutes int) {
	name := v.keyName(ctx)
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.recalled {
		v.data, v.raw, v.recalled = nil, nil, false
	}
	if name == "" || v.data != nil || v.password != "" || minutes <= 0 {
		return
	}
	if raw := held(name, minutes*60); len(raw) == 32 {
		v.recalled = v.use(raw) == nil
	}
}

// Close closes it now, here and for every terminal, until somebody gives the
// master password again. The one of a server opens by itself, so it stays open.
func (v *Vault) Close(ctx context.Context) error {
	p, _, err := v.sealed(ctx)
	if err != nil {
		return err
	}
	if p.Server || v.key != "" {
		return ErrAlone
	}
	v.Forget(ctx)
	v.mu.Lock()
	defer v.mu.Unlock()
	v.data, v.raw, v.password, v.recalled = nil, nil, "", false
	return nil
}

// Forget closes it now, for every terminal.
func (v *Vault) Forget(ctx context.Context) {
	if name := v.keyName(ctx); name != "" {
		drop(name)
	}
}
