package app

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
)

// How people come in to a server: with a name and a password. The first password
// of each one is chosen with a code, that is good once and for a short time. The
// code of the owner is only shown in the server itself, and the one of the others
// is given by an admin. Nobody ever knows the password of another person.
//
// A session is of a user, and not of a password. So there can be other ways to
// sign in, as with an identity provider: a user without a password is normal.

const (
	// SetupTime is how long the code of the owner is good.
	SetupTime = time.Hour
	// InviteTime is the same, for the others.
	InviteTime = 3 * 24 * time.Hour
	// mostTries is how many wrong codes are too many, from anywhere.
	mostTries = 10
	// longestName is more than what fits in a line.
	longestName = 40
)

var (
	// ErrSignIn does not say what was wrong.
	ErrSignIn = errors.New("wrong name or password")
	// ErrCode also does not say if there was a code, or a user.
	ErrCode = errors.New("this code does not work. A code is good only once and for a limited time: ask for another one")
	// ErrRegister is for who signs in before there is an administrator.
	ErrRegister = errors.New("this server has no administrator yet: register one first")
)

// FieldError is about one of the fields that somebody filled in.
type FieldError struct {
	Field string
	error
}

func (e FieldError) Unwrap() error { return e.error }

// Wrong is Invalid, with the field.
func Wrong(field string, err error) error { return FieldError{field, Invalid(err)} }

func checkName(name string) error {
	if err := project.CheckVar(name); err != nil {
		return Wrong("name", fmt.Errorf("the name of a user: %w", err))
	}
	if len(name) > longestName {
		return Wrong("name", fmt.Errorf("the name of a user has at most %d letters", longestName))
	}
	return nil
}

// TypedName is a name as it was typed in a phone, that begins with a big letter.
func TypedName(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// NeedsOwner says whether nobody registered as the administrator yet.
func (h *Home) NeedsOwner(ctx context.Context) (bool, error) {
	name, err := h.Store.Owner(ctx)
	return name == "", err
}

// OwnerCode is for who is in the server itself, which already has the keys of
// everything. It registers the owner or, when there is one, whose name it gives,
// lets them choose another password. The one before is not good anymore.
func (h *Home) OwnerCode(ctx context.Context) (owner, code string, err error) {
	if owner, err = h.Store.Owner(ctx); err != nil {
		return "", "", err
	}
	c := store.Change{Action: "server setup", Target: owner, Detail: "a code to register the administrator"}
	if owner != "" {
		c.Detail = "a code for another password"
	}
	code = NewCode()
	err = h.changing(ctx, c, func(ctx context.Context) error {
		return h.Store.SetOwnerCode(ctx, owner, hashCode(code), time.Now().Add(SetupTime))
	})
	if err != nil {
		return "", "", err
	}
	return owner, code, nil
}

// as is ctx for what somebody does by proving, with it, who they are.
func as(ctx context.Context, name string) context.Context {
	return Asking(ctx, Asker{Name: name, Address: askerOf(ctx).Address})
}

// Register makes the owner, only once.
func (h *Home) Register(ctx context.Context, name, code, password string) error {
	if needs, err := h.NeedsOwner(ctx); err != nil || !needs {
		return cmp.Or(err, store.ErrOwner)
	}
	if err := checkName(name); err != nil {
		return err
	}
	if err := checkNewPassword(name, password); err != nil {
		return err
	}
	hash, err := h.withCode(ctx, "", code, password)
	if err != nil {
		return err
	}
	err = h.changing(as(ctx, name), store.Change{Action: "owner register", Target: name}, func(ctx context.Context) error {
		return h.Store.AddOwner(ctx, name, hash, hashCode(code))
	})
	switch {
	case errors.Is(err, store.ErrNotFound): // used or changed just now
		return ErrCode
	case errors.Is(err, store.ErrName):
		return FieldError{"name", ErrTaken}
	}
	return err
}

// Accept chooses the password of who was invited, or of the owner that lost it.
func (h *Home) Accept(ctx context.Context, name, code, password string) error {
	if needs, err := h.NeedsOwner(ctx); err != nil || needs {
		return cmp.Or(err, ErrRegister)
	}
	if err := checkNewPassword(name, password); err != nil {
		return err
	}
	if name == "" || len(name) > longestName || h.out.has(outUser(name)) {
		return ErrCode
	}
	hash, err := h.withCode(ctx, name, code, password)
	if err != nil {
		return err
	}
	err = h.changing(as(ctx, name), store.Change{Action: "invitation accept", Target: name}, func(ctx context.Context) error {
		return h.Store.SetPassword(ctx, name, hash, hashCode(code))
	})
	if errors.Is(err, store.ErrNotFound) {
		return ErrCode
	}
	return err
}

// withCode only makes the hash, which is slow, for who has the code.
func (h *Home) withCode(ctx context.Context, user, code, password string) (hash string, err error) {
	err = h.Store.TryCode(ctx, user, hashCode(code), mostTries)
	if errors.Is(err, store.ErrNotFound) {
		return "", ErrCode
	}
	if err != nil {
		return "", err
	}
	return h.hashOf(ctx, password)
}

// SignIn opens a session for a browser. What is wrong is never told, and takes
// the same time.
func (h *Home) SignIn(ctx context.Context, name, password string) (session string, until time.Time, err error) {
	if needs, err := h.NeedsOwner(ctx); err != nil || needs {
		return "", until, cmp.Or(err, ErrRegister)
	}
	if name == "" || len(name) > longestName || len(password) > longest {
		return "", until, ErrSignIn
	}
	_, hash, err := h.Store.UserPassword(ctx, name)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return "", until, err
	}
	is, err := h.isPassword(ctx, hash, password)
	if err != nil {
		return "", until, err
	}
	if !is || h.out.has(outUser(name)) {
		return "", until, ErrSignIn
	}
	session, until = rand.Text(), time.Now().Add(stay)
	err = h.changing(as(ctx, name), store.Change{Action: "sign in"}, func(ctx context.Context) error {
		return h.Store.AddSession(ctx, Hash(session), name, hash, until)
	})
	if errors.Is(err, store.ErrNotFound) { // the password changed meanwhile
		return "", until, ErrSignIn
	}
	return session, until, err
}

// WhoIn is who opened the session with this hash.
func (h *Home) WhoIn(ctx context.Context, session []byte) (Who, error) {
	u, err := h.Store.SessionUser(ctx, session)
	if err != nil {
		return Who{}, err
	}
	if h.out.has(outUser(u.Name)) {
		return Who{}, store.ErrNotFound
	}
	return whoIs(*u), nil
}

// ChangeOwnPassword is for who has the current one, and is signed in with session.
// The other browsers of that person have to sign in again.
func (h *Home) ChangeOwnPassword(ctx context.Context, name string, session []byte, current, password string) error {
	if err := checkNewPassword(name, password); err != nil {
		return err
	}
	_, before, err := h.Store.UserPassword(ctx, name)
	if err != nil {
		return err
	}
	wrong := Wrong("current", errors.New("this is not your current password"))
	if len(current) > longest {
		return wrong
	}
	if is, err := h.isPassword(ctx, before, current); err != nil || !is {
		return cmp.Or(err, wrong)
	}
	hash, err := h.hashOf(ctx, password)
	if err != nil {
		return err
	}
	err = h.changing(ctx, store.Change{Action: "password change", Target: name}, func(ctx context.Context) error {
		return h.Store.ChangePassword(ctx, name, before, hash, session)
	})
	if errors.Is(err, store.ErrNotFound) {
		return wrong
	}
	return err
}

// unknown is who the audit says that was refused, when no user has the name that
// was typed. The name itself is not written: it can be a password, typed in the
// wrong place.
const unknown = "unknown user"

// Refused writes that somebody could not come in. Who calls it does not do it all
// the time, or anybody could fill the audit.
func (h *Home) Refused(ctx context.Context, action, name string) error {
	if _, err := h.Store.User(ctx, name); errors.Is(err, store.ErrNotFound) {
		name = unknown
	} else if err != nil {
		return err
	}
	return h.changed(as(ctx, name), store.Change{Action: action})
}

// EndSession is for the hash of one.
func (h *Home) EndSession(ctx context.Context, session []byte) error {
	return h.Store.DeleteSession(ctx, session)
}

// KnownBrowser is what a browser where somebody signed in can show later. It opens
// nothing, and is not good anymore after a change of password. Empty is for who
// has none.
func (h *Home) KnownBrowser(ctx context.Context, name string) string {
	_, hash, err := h.Store.UserPassword(ctx, name)
	if err != nil || hash == "" {
		return ""
	}
	// The hash has a random salt that nobody sees, so this says nothing about the
	// password.
	mac := hmac.New(sha256.New, []byte(hash))
	mac.Write([]byte("known browser of " + name))
	return hex.EncodeToString(mac.Sum(nil))
}
