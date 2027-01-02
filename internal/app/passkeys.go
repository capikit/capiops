package app

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/capikit/capiops/internal/store"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// A passkey is a key that stays in a device: a phone, a computer, a security key.
// The device asks for the finger, the face or its PIN, and signs a number that the
// server has just chosen. The browser only does it in the address where the passkey
// was made, so another site that looks like this one gets nothing.
//
// It takes the place of the password and of the code of a phone: it is already two
// things, the device and who opens it.

const (
	passkeyTime  = 5 * time.Minute // to answer the device
	mostDevices  = 1000            // that wait for a device at the same time
	mostPasskeys = 20              // of a user
	longestLabel = 60
)

var (
	// ErrPasskey does not say what was wrong.
	ErrPasskey = errors.New("this passkey does not open this server. Sign in with your password")
	errName    = errors.New("a passkey needs the server to have a name, like my-home.duckdns.org: it does not work in an address of numbers")
)

// Passkey is what a person sees of one of theirs.
type Passkey struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Domain is the only name of the server where it works.
	Domain  string     `json:"domain"`
	Created time.Time  `json:"created"`
	Used    *time.Time `json:"used,omitempty"`
}

// waiting is who was asked to use a device.
type waiting struct {
	data webauthn.SessionData
	ends time.Time
	// To add one: of whom, in which browser, with which password.
	user, password string
	session        []byte
	secret         string // of a second step
	trip           *trip  // to the provider of a company
}

// devices are the numbers that were chosen and not signed yet. Each one is good
// only once. They are only in memory: after a restart the person asks again.
type devices struct {
	mu  sync.Mutex
	all map[string]waiting
}

func (d *devices) add(w waiting) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.all == nil {
		d.all = map[string]waiting{}
	}
	now, oldest := time.Now(), ""
	for c, x := range d.all {
		if now.After(x.ends) {
			delete(d.all, c)
		} else if oldest == "" || x.ends.Before(d.all[oldest].ends) {
			oldest = c
		}
	}
	// Nobody is refused because others ask too much.
	if len(d.all) >= mostDevices {
		delete(d.all, oldest)
	}
	w.ends = now.Add(passkeyTime)
	d.all[w.data.Challenge] = w
}

func (d *devices) take(challenge string) (waiting, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	w, ok := d.all[challenge]
	delete(d.all, challenge)
	return w, ok && time.Now().Before(w.ends)
}

// passkeyUser is how the library sees a person.
type passkeyUser struct {
	name   string
	handle []byte
	has    []webauthn.Credential
}

func (u passkeyUser) WebAuthnID() []byte                         { return u.handle }
func (u passkeyUser) WebAuthnName() string                       { return u.name }
func (u passkeyUser) WebAuthnDisplayName() string                { return u.name }
func (u passkeyUser) WebAuthnCredentials() []webauthn.Credential { return u.has }

// PasskeysIn says whether the address of a page can have passkeys: the browsers
// want https and a name.
func PasskeysIn(origin string) bool {
	_, err := relying(origin)
	return err == nil
}

// relying is this server, in the address of the page of who asks. The browser says
// that address, and signs it with the number.
func relying(origin string) (*webauthn.WebAuthn, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || net.ParseIP(u.Hostname()) != nil {
		return nil, Invalid(errName)
	}
	w, err := webauthn.New(&webauthn.Config{
		RPID: strings.ToLower(u.Hostname()), RPDisplayName: "capiops", RPOrigins: []string{u.Scheme + "://" + strings.ToLower(u.Host)},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey: protocol.ResidentKeyRequirementRequired, RequireResidentKey: protocol.ResidentKeyRequired(),
			UserVerification: protocol.VerificationRequired,
		},
	})
	if err != nil {
		return nil, Invalid(errName)
	}
	return w, nil
}

// HasPasskeys says whether anybody has one, for the page to offer it.
func (h *Home) HasPasskeys(ctx context.Context) (bool, error) { return h.Store.HasPasskeys(ctx) }

func (h *Home) Passkeys(ctx context.Context, user string) ([]Passkey, error) {
	all, err := h.Store.Passkeys(ctx, user)
	out := make([]Passkey, len(all))
	for i, p := range all {
		out[i] = Passkey{ID: base64.RawURLEncoding.EncodeToString(p.ID), Name: p.Name, Domain: p.Domain, Created: p.Created, Used: p.Used}
	}
	return out, err
}

// BeginPasskey gives what the browser asks the device, to make a new one. It is for
// who is signed in with session and knows their password: who finds a browser that
// was left open cannot stay in with this.
func (h *Home) BeginPasskey(ctx context.Context, user string, session []byte, password, origin string) (*protocol.CredentialCreation, error) {
	rp, err := relying(origin)
	if err != nil {
		return nil, err
	}
	hash, err := h.provePassword(ctx, user, password, "password")
	if err != nil {
		return nil, err
	}
	all, err := h.Store.Passkeys(ctx, user)
	if err != nil {
		return nil, err
	}
	if len(all) >= mostPasskeys {
		return nil, Invalid(fmt.Errorf("you have %d passkeys already: delete one that you do not use", len(all)))
	}
	u := passkeyUser{name: user}
	var has []protocol.CredentialDescriptor
	for _, p := range all {
		u.handle = p.Handle
		if p.Domain == rp.Config.RPID {
			has = append(has, protocol.CredentialDescriptor{Type: protocol.PublicKeyCredentialType, CredentialID: p.ID})
		}
	}
	if u.handle == nil {
		u.handle = make([]byte, 32)
		if _, err := rand.Read(u.handle); err != nil {
			return nil, err
		}
	}
	options, data, err := rp.BeginRegistration(u, webauthn.WithExclusions(has))
	if err != nil {
		return nil, err
	}
	h.devices.add(waiting{data: *data, user: user, password: hash, session: session})
	return options, nil
}

// AddPasskey keeps what the device answered.
func (h *Home) AddPasskey(ctx context.Context, user string, session []byte, name, origin string, answer []byte) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > longestLabel || oneLine(name) != name {
		return Wrong("name", fmt.Errorf("the name of a passkey has from 1 to %d letters", longestLabel))
	}
	rp, err := relying(origin)
	if err != nil {
		return err
	}
	again := Invalid(errors.New("the device did not finish in time, or its answer is not good: try again"))
	parsed, err := protocol.ParseCredentialCreationResponseBytes(answer)
	if err != nil {
		return again
	}
	w, ok := h.devices.take(parsed.Response.CollectedClientData.Challenge)
	if !ok || w.user != user || !bytes.Equal(w.session, session) || w.data.RelyingPartyID != rp.Config.RPID {
		return again
	}
	got, err := rp.CreateCredential(passkeyUser{name: user, handle: w.data.UserID}, w.data, parsed)
	if err != nil {
		return again
	}
	if _, err := h.Store.Passkey(ctx, got.ID); err == nil {
		return Invalid(errors.New("this passkey is here already"))
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	credential, err := json.Marshal(got)
	if err != nil {
		return err
	}
	err = h.changing(ctx, store.Change{Action: "passkey add", Target: name, Detail: "for " + rp.Config.RPID}, func(ctx context.Context) error {
		return h.Store.AddPasskey(ctx, store.Passkey{ID: got.ID, User: user, Name: name, Domain: rp.Config.RPID, Handle: w.data.UserID, Credential: string(credential)}, w.password)
	})
	if errors.Is(err, store.ErrNotFound) { // the password changed meanwhile
		return again
	}
	return err
}

func (h *Home) DeletePasskey(ctx context.Context, user, id string) error {
	raw, err := base64.RawURLEncoding.DecodeString(id)
	if err != nil {
		return store.ErrNotFound
	}
	p, err := h.Store.Passkey(ctx, raw)
	if err != nil || p.User != user {
		return cmp.Or(err, store.ErrNotFound)
	}
	return h.changing(ctx, store.Change{Action: "passkey delete", Target: p.Name}, func(ctx context.Context) error {
		return h.Store.DeletePasskey(ctx, user, raw)
	})
}

// AskPasskey gives what the browser asks the device, to sign in. It does not say
// who has one here.
func (h *Home) AskPasskey(origin string) (*protocol.CredentialAssertion, error) {
	rp, err := relying(origin)
	if err != nil {
		return nil, err
	}
	options, data, err := rp.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, err
	}
	h.strangers.add(waiting{data: *data})
	return options, nil
}

// SignInPasskey opens a session with what the device answered. Name is also who it
// was of when that is known and it was refused.
func (h *Home) SignInPasskey(ctx context.Context, origin string, answer []byte) (name, session string, until time.Time, err error) {
	rp, err := relying(origin)
	if err != nil {
		return "", "", until, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(answer)
	if err != nil {
		return "", "", until, ErrPasskey
	}
	w, ok := h.strangers.take(parsed.Response.CollectedClientData.Challenge)
	if !ok || w.user != "" || w.data.RelyingPartyID != rp.Config.RPID {
		return "", "", until, ErrPasskey
	}
	var p store.Passkey
	var broken error
	got, err := rp.ValidateDiscoverableLogin(func(id, handle []byte) (webauthn.User, error) {
		if p, broken = h.Store.Passkey(ctx, id); broken != nil {
			return nil, broken
		}
		var c webauthn.Credential
		if broken = json.Unmarshal([]byte(p.Credential), &c); broken != nil {
			return nil, broken
		}
		if p.Domain != rp.Config.RPID || !bytes.Equal(p.Handle, handle) {
			return nil, ErrPasskey
		}
		return passkeyUser{name: p.User, handle: p.Handle, has: []webauthn.Credential{c}}, nil
	}, w.data, parsed)
	if broken != nil && !errors.Is(broken, store.ErrNotFound) {
		return p.User, "", until, broken
	}
	// A device that counts less than before is a copy of another one.
	if err != nil || got.Authenticator.CloneWarning {
		return p.User, "", until, ErrPasskey
	}
	credential, err := json.Marshal(got)
	if err != nil {
		return p.User, "", until, err
	}
	p.Credential = string(credential)
	session, until, err = h.openSession(ctx, p.User, "with the passkey "+p.Name, stay, store.Proof{Passkey: &p})
	if errors.Is(err, ErrSignIn) {
		err = ErrPasskey
	}
	return p.User, session, until, err
}
