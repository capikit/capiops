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
	"sync"
	"time"

	"github.com/capikit/capiops/internal/company"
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
	// longestTyped is for the name of a company, that can be an e-mail.
	longestTyped = 100
)

var (
	// ErrSignIn does not say what was wrong.
	ErrSignIn = errors.New("wrong username or password")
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
	if project.CheckVar(name) != nil {
		return Wrong("name", errors.New("the username has only lowercase letters, numbers and _, without spaces or accents, and does not begin with a number"))
	}
	if len(name) > longestName {
		return Wrong("name", fmt.Errorf("the username has at most %d letters", longestName))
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

// OwnerWaits is the name of an owner that never came in: a setup.yaml said who it
// is, and they did not use their code yet.
func (h *Home) OwnerWaits(ctx context.Context) (string, error) {
	name, err := h.Store.Owner(ctx)
	if err != nil || name == "" {
		return "", err
	}
	u, err := h.Store.User(ctx, name)
	if err != nil || u.HasPassword {
		return "", err
	}
	return name, nil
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
func (h *Home) Register(ctx context.Context, u store.User, code, password string) error {
	name := u.Name
	if needs, err := h.NeedsOwner(ctx); err != nil || !needs {
		return cmp.Or(err, store.ErrOwner)
	}
	if err := checkName(name); err != nil {
		return err
	}
	if err := cleanProfile(&u); err != nil {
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
		return h.Store.AddOwner(ctx, u, hash, hashCode(code))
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

// SignIn opens a session for a browser, and says who came in. What is wrong is
// never told, and takes the same time. Who proved the password is asked for the
// code, if they have a second step. Who has no password here can have one in the
// directory of the company.
//
// They can type their e-mail instead of the name. Nobody proves that an e-mail is
// theirs, so one that is here never closes the door of the directory for another
// person, who signs in there with the same one.
func (h *Home) SignIn(ctx context.Context, typed, password, code string) (who, session string, until time.Time, err error) {
	if needs, err := h.NeedsOwner(ctx); err != nil || needs {
		return "", "", until, cmp.Or(err, ErrRegister)
	}
	if typed == "" || len(typed) > longestTyped || len(password) > longest {
		return "", "", until, ErrSignIn
	}
	name, err := h.Username(ctx, typed)
	if err != nil {
		return "", "", until, err
	}
	_, hash, err := h.Store.UserPassword(ctx, name)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return "", "", until, err
	}
	if hash == "" {
		if c, kept, err := h.company(ctx); err != nil {
			return "", "", until, err
		} else if c.LDAP != nil {
			who, session, until, err = h.signInLDAP(ctx, c, kept, typed, password)
			if errors.Is(err, ErrSignIn) && name != typed { // the directory can know only the name
				return h.signInLDAP(ctx, c, kept, name, password)
			}
			return who, session, until, err
		}
	}
	is, err := h.isPassword(ctx, hash, password)
	if err != nil {
		return "", "", until, err
	}
	if !is && name != typed {
		if c, kept, err := h.company(ctx); err != nil {
			return "", "", until, err
		} else if c.LDAP != nil {
			return h.signInLDAP(ctx, c, kept, typed, password)
		}
	}
	if !is {
		return "", "", until, ErrSignIn
	}
	second, how, err := h.second(ctx, name, code)
	if err != nil {
		return "", "", until, err
	}
	session, until, err = h.openSession(ctx, name, how, stay, store.Proof{Password: hash, Second: second})
	if errors.Is(err, store.ErrSecond) {
		err = ErrSecondWrong
	}
	if err == nil {
		h.seconds.good(name)
	}
	return name, session, until, err
}

// wrongs counts the wrong tries of each person.
//
// Many directories close an account after 5 wrong passwords or more, for everything
// in the company, so here the tries end before that. They count for some time, often
// half an hour, so here it is longer. The browser where that person came in before
// has one more.
type wrongs struct {
	mu  sync.Mutex
	all map[string]wrong
	now int // the ones that are being tried
}

type wrong struct {
	n     int
	since time.Time
}

const (
	mostWrong  = 3
	wrongTime  = time.Hour // since the last one
	mostTrying = 8         // at the same time, of all
)

var errWrongs = &Error{Code: "rate_limited", Message: "too many wrong passwords: wait an hour, so that your account of the company does not close"}

// begin counts the try before it is made, so many at the same time do not go
// around the limit.
func (w *wrongs) begin(who string, most int, long time.Duration) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.all == nil {
		w.all = map[string]wrong{}
	}
	for k, x := range w.all {
		if time.Since(x.since) > long {
			delete(w.all, k)
		}
	}
	x := w.all[who]
	if x.n >= most {
		return false
	}
	w.all[who] = wrong{x.n + 1, time.Now()}
	return true
}

// good is for a right password, which also begins again in the directory.
func (w *wrongs) good(who string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.all, who)
}

func (w *wrongs) enter() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.now >= mostTrying {
		return false
	}
	w.now++
	return true
}

func (w *wrongs) leave() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.now--
}

func (h *Home) signInLDAP(ctx context.Context, c Company, kept store.Company, name, password string) (who, session string, until time.Time, err error) {
	if password == "" {
		return "", "", until, ErrSignIn
	}
	if !h.wrongs.enter() {
		return "", "", until, &Error{Code: "rate_limited", Message: "many people are signing in now: try again in a moment"}
	}
	defer h.wrongs.leave()
	account, err := h.Vault.Unseal(ctx, kept.LDAPPassword, aboutLDAP)
	if err != nil {
		return "", "", until, err
	}
	p, err := c.LDAP.Find(ctx, string(account), name)
	if err == nil {
		most := mostWrong
		if isKnown(ctx) {
			most++
		}
		if !h.wrongs.begin(p.Subject, most, wrongTime) {
			return "", "", until, errWrongs
		}
		if err = c.LDAP.Prove(ctx, p, password); err == nil {
			h.wrongs.good(p.Subject)
		}
	}
	if errors.Is(err, company.ErrNotThere) {
		return "", "", until, ErrSignIn
	}
	if err != nil {
		return "", "", until, h.offline("LDAP", err)
	}
	return h.come(ctx, c, kept.Settings, p)
}

// openSession is for who proved who they are. How says it in the audit, when it
// was not with a password.
func (h *Home) openSession(ctx context.Context, name, how string, long time.Duration, proof store.Proof) (session string, until time.Time, err error) {
	if h.out.has(outUser(name)) {
		return "", until, ErrSignIn
	}
	session, until = rand.Text(), time.Now().Add(long)
	err = h.changing(as(ctx, name), store.Change{Action: "sign in", Detail: how}, func(ctx context.Context) error {
		return h.Store.AddSession(ctx, Hash(session), name, proof, until)
	})
	if errors.Is(err, store.ErrNotFound) { // it changed meanwhile
		err = ErrSignIn
	}
	if err != nil {
		return "", until, err
	}
	return session, until, nil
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
	before, err := h.provePassword(ctx, name, current, "current")
	if err != nil {
		return err
	}
	hash, err := h.hashOf(ctx, password)
	if err != nil {
		return err
	}
	err = h.changing(ctx, store.Change{Action: "password change", Target: name}, func(ctx context.Context) error {
		return h.Store.ChangePassword(ctx, name, before, hash, session)
	})
	if errors.Is(err, store.ErrNotFound) {
		return notYours("current")
	}
	return err
}

func notYours(field string) error {
	return Wrong(field, errors.New("this is not your current password"))
}

// provePassword is for what a browser that was left open is not enough. It gives
// the hash, to be sure later that it is still the same. Field is where it was
// typed.
func (h *Home) provePassword(ctx context.Context, name, password, field string) (hash string, err error) {
	if _, hash, err = h.Store.UserPassword(ctx, name); err != nil {
		return "", err
	}
	if len(password) > longest {
		return "", notYours(field)
	}
	if is, err := h.isPassword(ctx, hash, password); err != nil || !is {
		return "", cmp.Or(err, notYours(field))
	}
	return hash, nil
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
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return ""
	}
	key := []byte(hash)
	if hash == "" { // of a company, where the name can be another
		if u, err := userName(name); err == nil {
			name = u
		}
		all, err := h.Store.Identities(ctx, name)
		if err != nil || name == "" || len(all) == 0 || len(all[0].Known) == 0 {
			return ""
		}
		key = all[0].Known
	}
	// The hash has a random salt that nobody sees, so this says nothing about the
	// password.
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("known browser of " + name))
	return hex.EncodeToString(mac.Sum(nil))
}
