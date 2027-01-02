package app

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/store"
	"github.com/pquerna/otp/totp"
)

// codeAt is what the phone shows some moments from now.
func codeAt(t *testing.T, secret string, moments int) string {
	t.Helper()
	c, err := totp.GenerateCode(secret, time.Now().Add(time.Duration(moments)*period*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// early waits when the moment is about to change, so that a test is all in one.
func early() {
	if left := period - time.Now().Unix()%period; left < 3 {
		time.Sleep(time.Duration(left) * time.Second)
	}
}

func newSecondCase(t *testing.T) (c *passCase, secret string, codes []string) {
	t.Helper()
	early()
	c = newPassCase(t)
	if err := c.h.Vault.Create(t.Context(), "correct horse battery one"); err != nil {
		t.Fatal(err)
	}
	x, err := c.h.BeginSecondStep(t.Context(), "ana", c.session, passWord, "ops.example.com")
	if err != nil || !strings.HasPrefix(x.QR, "data:image/png;base64,") {
		t.Fatal(err)
	}
	if _, err := c.h.StartSecondStep(t.Context(), "ana", c.session, "000"); ErrorOf(err).Field != "code" {
		t.Fatal(err)
	}
	if err := c.with(""); err != nil {
		t.Fatal("it is not on yet: ", err)
	}
	if codes, err = c.h.StartSecondStep(t.Context(), "ana", c.session, codeAt(t, x.Secret, -1)); err != nil || len(codes) != reserveCodes {
		t.Fatal(codes, err)
	}
	return c, x.Secret, codes
}

func (c *passCase) with(code string) error {
	c.Helper()
	_, session, _, err := c.h.SignIn(c.Context(), "ana", passWord, code)
	if (session == "") != (err != nil) {
		c.Errorf("%q %v", session, err)
	}
	return err
}

func TestSecondStep(t *testing.T) {
	c, secret, codes := newSecondCase(t)
	ctx := t.Context()
	if err := c.with(""); !errors.Is(err, ErrSecond) {
		t.Error(err)
	}
	// Without the password nobody hears that there is a second step.
	if _, _, _, err := c.h.SignIn(ctx, "ana", "not hers", codeAt(t, secret, 0)); !errors.Is(err, ErrSignIn) {
		t.Error(err)
	}
	if err := c.with(codeAt(t, secret, -1)); !errors.Is(err, ErrSecondWrong) {
		t.Error("the one that turned it on was good again", err)
	}
	now := codeAt(t, secret, 0)
	if err := c.with(now[:3] + " " + now[3:]); err != nil {
		t.Error(err)
	}
	if err := c.with(now); !errors.Is(err, ErrSecondWrong) {
		t.Error("twice", err)
	}
	if err := c.with(strings.ToLower(codes[3])); err != nil {
		t.Error(err)
	}
	if err := c.with(codes[3]); !errors.Is(err, ErrSecondWrong) {
		t.Error("twice", err)
	}
	x, err := c.h.SecondStep(ctx, "ana")
	if err != nil || !x.On || x.Codes != reserveCodes-1 {
		t.Errorf("%+v %v", x, err)
	}
	// What is kept opens nothing by itself.
	kept, err := c.h.Store.SecondStep(ctx, "ana")
	if err != nil || strings.Contains(string(kept.Secret), secret) {
		t.Error("the secret is not closed", err)
	}
	other, err := c.h.NewReserveCodes(ctx, "ana", passWord)
	if err != nil || slices.Contains(other, codes[0]) {
		t.Fatal(err)
	}
	if err := c.with(codes[0]); !errors.Is(err, ErrSecondWrong) {
		t.Error("one of before", err)
	}
	if err := c.with(other[0]); err != nil {
		t.Error(err)
	}
	// A passkey is two things already.
	d := c.device()
	if err := c.add(d); err != nil {
		t.Fatal(err)
	}
	if err := c.in(c.ask(d)); err != nil {
		t.Error(err)
	}
	if err := c.h.StopSecondStep(ctx, "ana", "not hers"); ErrorOf(err).Field != "password" {
		t.Error(err)
	}
	if err := c.h.StopSecondStep(ctx, "ana", passWord); err != nil {
		t.Fatal(err)
	}
	if err := c.with(""); err != nil {
		t.Error(err)
	}
}

// Who has the password cannot try all the codes, and after a while the person
// comes in again.
func TestSecondStepHasALimit(t *testing.T) {
	c, _, codes := newSecondCase(t)
	for range mostSecond {
		if err := c.with("000000"); !errors.Is(err, ErrSecondWrong) {
			t.Fatal(err)
		}
	}
	if err := c.with(codes[0]); !errors.Is(err, ErrSecondMany) {
		t.Error(err)
	}
	// In the browser where she came in before, nobody took her tries.
	for n := range mostSecond + 1 {
		_, _, _, err := c.h.SignIn(Asking(t.Context(), Asker{Known: true}), "ana", passWord, "000000")
		if want := map[bool]error{true: ErrSecondWrong, false: ErrSecondMany}[n < mostSecond]; !errors.Is(err, want) {
			t.Error(n, err)
		}
	}
	c.h.seconds.good("ana")
	if _, _, _, err := c.h.SignIn(Asking(t.Context(), Asker{Known: true}), "ana", passWord, codes[0]); err != nil {
		t.Error(err)
	}
	for range mostSecond {
		_ = c.with("000000")
	}
	if err := c.h.Store.TrySecondStep(t.Context(), "ana", mostSecond, -time.Second); err != nil {
		t.Error("after the time there is one try", err)
	}
	// The passkey and the code of the server are not held by this.
	if err := c.h.Store.AddSession(t.Context(), []byte("x"), "ana", store.Proof{Password: "other"}, time.Now().Add(time.Hour)); !errors.Is(err, store.ErrNotFound) {
		t.Error(err)
	}
}

func TestCodeEndsSecondStep(t *testing.T) {
	c, _, _ := newSecondCase(t)
	_, code, err := c.h.OwnerCode(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.h.Accept(t.Context(), "ana", code, passWord); err != nil {
		t.Fatal(err)
	}
	if err := c.with(""); err != nil {
		t.Error(err)
	}
}

// Two at the same time with the same code: only one comes in.
func TestSecondStepAtTheSameTime(t *testing.T) {
	c, secret, _ := newSecondCase(t)
	now, done := codeAt(t, secret, 0), make(chan error)
	for range 4 {
		go func() {
			_, _, _, err := c.h.SignIn(c.Context(), "ana", passWord, now)
			done <- err
		}()
	}
	in := 0
	for range 4 {
		if <-done == nil {
			in++
		}
	}
	if in != 1 {
		t.Error(in)
	}
}
