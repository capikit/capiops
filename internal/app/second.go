package app

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image/png"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/store"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/pquerna/otp/totp"
)

// The second step is a code of an app in the phone, that changes each 30 seconds,
// after the password (TOTP, RFC 6238). Who has only the password stays outside. It
// is optional, and a passkey does not need it. For the day without the phone there
// are reserve codes, each one good once.

const (
	period       = 30 // seconds
	reserveCodes = 10
	// After some wrong codes, whoever typed them, there is one try each time. Who
	// types them knows the password already.
	mostSecond = 5
	eachSecond = 5 * time.Minute
)

const aboutSecond = "second step of "

var (
	// ErrSecond asks for the code: the password is right.
	ErrSecond = errors.New("type the code of the app in your phone, or a reserve code")
	// ErrSecondWrong does not say if it was good some time ago.
	ErrSecondWrong = errors.New("this code is not good now. The one of the app changes each 30 seconds, and each code works only once")
	ErrSecondMany  = errors.New("too many wrong codes: wait 5 minutes before another one")
)

// SecondStep is what a person sees of theirs.
type SecondStep struct {
	On    bool       `json:"on"`
	Since *time.Time `json:"since,omitempty"`
	// Codes are the reserve ones that were not used.
	Codes int `json:"codes"`
}

// NewSecond is what goes in the app of the phone. It is shown only once.
type NewSecond struct {
	Secret string `json:"secret"`
	// QR is the same in a picture, for the camera: an address with data.
	QR string `json:"qr"`
}

func (h *Home) SecondStep(ctx context.Context, user string) (SecondStep, error) {
	x, err := h.Store.SecondStep(ctx, user)
	if errors.Is(err, store.ErrNotFound) {
		return SecondStep{}, nil
	}
	return SecondStep{On: err == nil, Since: &x.Created, Codes: x.Codes}, err
}

func waitingSecond(session []byte) string { return "second step " + hex.EncodeToString(session) }

// BeginSecondStep makes the secret. Nothing changes until a code of the phone
// comes back: who could not read it does not stay outside.
func (h *Home) BeginSecondStep(ctx context.Context, user string, session []byte, password, server string) (out NewSecond, err error) {
	hash, err := h.provePassword(ctx, user, password, "password")
	if err != nil {
		return out, err
	}
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "capiops " + server, AccountName: user, Period: period})
	if err != nil {
		return out, err
	}
	img, err := key.Image(240, 240)
	if err != nil {
		return out, err
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return out, err
	}
	h.devices.add(waiting{data: webauthn.SessionData{Challenge: waitingSecond(session)}, user: user, password: hash, session: session, secret: key.Secret()})
	return NewSecond{Secret: key.Secret(), QR: "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())}, nil
}

// StartSecondStep turns it on with the first code of the phone, and gives the
// reserve codes, that nobody sees again.
func (h *Home) StartSecondStep(ctx context.Context, user string, session []byte, code string) ([]string, error) {
	at := waitingSecond(session)
	w, ok := h.devices.take(at)
	if !ok || w.user != user {
		return nil, Invalid(errors.New("this took too long: begin again"))
	}
	moment := momentOf(w.secret, code, time.Now())
	if moment == 0 {
		h.devices.add(w) // they can type it again
		return nil, Wrong("code", errors.New("this is not the code of now. See if the clock of the phone is right, and type the newest one"))
	}
	secret, err := h.Vault.Seal(ctx, []byte(w.secret), aboutSecond+user)
	if err != nil {
		return nil, err
	}
	codes, hashes := newReserve()
	err = h.changing(ctx, store.Change{Action: "second step on", Target: user}, func(ctx context.Context) error {
		return h.Store.SetSecondStep(ctx, user, w.password, secret, moment, hashes)
	})
	if errors.Is(err, store.ErrNotFound) {
		return nil, Invalid(errors.New("your password changed meanwhile: begin again"))
	}
	if err != nil {
		return nil, err
	}
	return codes, nil
}

func newReserve() (codes []string, hashes [][]byte) {
	for range reserveCodes {
		c := NewCode()[:3*codeGroup+2]
		codes, hashes = append(codes, c), append(hashes, hashCode(c))
	}
	return codes, hashes
}

// NewReserveCodes end the ones of before.
func (h *Home) NewReserveCodes(ctx context.Context, user, password string) ([]string, error) {
	if _, err := h.provePassword(ctx, user, password, "password"); err != nil {
		return nil, err
	}
	codes, hashes := newReserve()
	err := h.changing(ctx, store.Change{Action: "second step codes", Target: user}, func(ctx context.Context) error {
		return h.Store.SetReserveCodes(ctx, user, hashes)
	})
	if err != nil {
		return nil, err
	}
	return codes, nil
}

func (h *Home) StopSecondStep(ctx context.Context, user, password string) error {
	if _, err := h.provePassword(ctx, user, password, "password"); err != nil {
		return err
	}
	err := h.changing(ctx, store.Change{Action: "second step off", Target: user}, func(ctx context.Context) error {
		return h.Store.DeleteSecondStep(ctx, user)
	})
	if errors.Is(err, store.ErrNotFound) { // it was off
		return nil
	}
	return err
}

// momentOf is when a code of the phone is good, or 0. The clocks can be a little
// different, so the one before and the one after are good too.
func momentOf(secret, code string, now time.Time) (moment int64) {
	code = strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' {
			return -1
		}
		return r
	}, code)
	for d := range int64(3) {
		m := now.Unix()/period + d - 1
		want, err := totp.GenerateCode(secret, time.Unix(m*period, 0))
		if err == nil && subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			moment = m
		}
	}
	return moment
}

// second looks at the code of who already proved the password. Without a second
// step it is nil.
func (h *Home) second(ctx context.Context, user, code string) (out *store.Second, how string, err error) {
	x, err := h.Store.SecondStep(ctx, user)
	if errors.Is(err, store.ErrNotFound) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	if code = strings.TrimSpace(code); code == "" {
		return nil, "", ErrSecond
	}
	secret, err := h.Vault.Unseal(ctx, x.Secret, aboutSecond+user)
	if err != nil {
		return nil, "", fmt.Errorf("the second step of %s: %w", user, err)
	}
	// Who knows the password and tries codes does not close the door for the person,
	// who has a count of their own where they came in before.
	if isKnown(ctx) {
		if !h.seconds.begin(user, mostSecond, eachSecond) {
			return nil, "", ErrSecondMany
		}
	} else if err := h.Store.TrySecondStep(ctx, user, mostSecond, eachSecond); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			err = ErrSecondMany
		}
		return nil, "", err
	}
	if m := momentOf(string(secret), code, time.Now()); m != 0 {
		return &store.Second{Moment: m}, "with a code of the phone", nil
	}
	// The store knows if it is one of theirs, when it is used.
	return &store.Second{Reserve: hashCode(code)}, fmt.Sprintf("with a reserve code, %d left", max(x.Codes-1, 0)), nil
}
