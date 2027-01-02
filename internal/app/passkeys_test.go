package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/passkeytest"
	"github.com/capikit/capiops/internal/store"
)

const (
	passName   = "ops.example.com"
	passOrigin = "https://ops.example.com:7070"
	passWord   = "a good password"
)

type passCase struct {
	*testing.T
	h       *Home
	session []byte
}

func newPassCase(t *testing.T) *passCase {
	t.Helper()
	h, _ := newHome(t)
	_, code, err := h.OwnerCode(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Register(t.Context(), store.User{Name: "ana"}, code, passWord); err != nil {
		t.Fatal(err)
	}
	return &passCase{t, h, []byte("her browser")}
}

func (c *passCase) device() *passkeytest.Device { return passkeytest.New(c.T, passOrigin, passName) }

func (c *passCase) begin(d *passkeytest.Device) json.RawMessage {
	c.Helper()
	o, err := c.h.BeginPasskey(c.Context(), "ana", c.session, passWord, passOrigin)
	if err != nil {
		c.Fatal(err)
	}
	return d.Make(o)
}

func (c *passCase) add(d *passkeytest.Device) error {
	c.Helper()
	return c.h.AddPasskey(c.Context(), "ana", c.session, "My phone", passOrigin, c.begin(d))
}

func (c *passCase) ask(d *passkeytest.Device) json.RawMessage {
	c.Helper()
	o, err := c.h.AskPasskey(passOrigin)
	if err != nil {
		c.Fatal(err)
	}
	return d.Sign(o)
}

func (c *passCase) in(answer []byte) error {
	c.Helper()
	name, session, _, err := c.h.SignInPasskey(c.Context(), passOrigin, answer)
	if err != nil {
		if session != "" {
			c.Error("a session with an error")
		}
		return err
	}
	who, err := c.h.WhoIn(c.Context(), Hash(session))
	if err != nil || name != "ana" || who.Name != "ana" {
		c.Errorf("%s %+v %v", name, who, err)
	}
	return nil
}

func TestPasskey(t *testing.T) {
	c := newPassCase(t)
	d := c.device()
	if err := c.add(d); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := c.in(c.ask(d)); err != nil {
			t.Fatal(err)
		}
	}
	all, err := c.h.Passkeys(t.Context(), "ana")
	if err != nil || len(all) != 1 || all[0].Name != "My phone" || all[0].Domain != passName || all[0].Used == nil {
		t.Fatalf("%+v %v", all, err)
	}
	// Another device of hers is known by the same handle.
	other := c.device()
	if err := c.add(other); err != nil {
		t.Fatal(err)
	}
	mine, _ := c.h.Store.Passkeys(t.Context(), "ana")
	if len(mine) != 2 || !bytes.Equal(mine[0].Handle, mine[1].Handle) {
		t.Errorf("%+v", mine)
	}
	if err := c.h.DeletePasskey(t.Context(), "maria", all[0].ID); !errors.Is(err, store.ErrNotFound) {
		t.Error("deleted the one of another person", err)
	}
	if err := c.h.DeletePasskey(t.Context(), "ana", all[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := c.in(c.ask(d)); !errors.Is(err, ErrPasskey) {
		t.Error(err)
	}
	if err := c.in(c.ask(other)); err != nil {
		t.Error(err)
	}
}

func TestPasskeyRefused(t *testing.T) {
	c := newPassCase(t)
	d := c.device()
	if err := c.add(d); err != nil {
		t.Fatal(err)
	}
	refused := func(what string, err error) {
		t.Helper()
		if !errors.Is(err, ErrPasskey) {
			t.Errorf("%s: %v", what, err)
		}
	}
	answer := c.ask(d)
	if err := c.in(answer); err != nil {
		t.Fatal(err)
	}
	refused("the same answer again", c.in(answer))
	refused("garbage", c.in([]byte(`{}`)))
	refused("who nobody knows", c.in(c.ask(c.device())))

	d.Seen = false
	refused("without the finger", c.in(c.ask(d)))
	d.Seen = true
	d.Count = 0
	refused("a copy of the device", c.in(c.ask(d)))
	d.Count = 100
	d.Origin = "https://ops.example.com.evil.example"
	refused("a page that looks like this one", c.in(c.ask(d)))
	d.Origin = passOrigin

	// An answer of another address of the same server.
	o, err := c.h.AskPasskey("https://other.example.com")
	if err != nil {
		t.Fatal(err)
	}
	refused("another name", c.in(d.Sign(o)))

	answer = c.ask(d)
	c.h.strangers.mu.Lock()
	for k, w := range c.h.strangers.all {
		w.ends = time.Now().Add(-time.Second)
		c.h.strangers.all[k] = w
	}
	c.h.strangers.mu.Unlock()
	refused("too late", c.in(answer))

	// The number of a new passkey does not open the door.
	made, err := c.h.BeginPasskey(t.Context(), "ana", c.session, passWord, passOrigin)
	if err != nil {
		t.Fatal(err)
	}
	refused("the number of another thing", c.in(d.Sign(made)))
	if err := c.in(c.ask(d)); err != nil {
		t.Error(err)
	}
}

func TestPasskeyIsOfWhoAsked(t *testing.T) {
	c, ctx := newPassCase(t), t.Context()
	if _, err := c.h.BeginPasskey(ctx, "ana", c.session, "not hers", passOrigin); ErrorOf(err).Field != "password" {
		t.Error(err)
	}
	for _, origin := range []string{"https://10.0.0.2:7070", "https://[::1]", "http://ops.example.com", ""} {
		if _, err := c.h.BeginPasskey(ctx, "ana", c.session, passWord, origin); err == nil || PasskeysIn(origin) {
			t.Error(origin, err)
		}
		if _, err := c.h.AskPasskey(origin); err == nil {
			t.Error(origin)
		}
	}
	d := c.device()
	if err := c.h.AddPasskey(ctx, "ana", []byte("another browser"), "x", passOrigin, c.begin(d)); err == nil {
		t.Error("another browser finished it")
	}
	if err := c.h.AddPasskey(ctx, "maria", c.session, "x", passOrigin, c.begin(d)); err == nil {
		t.Error("another person finished it")
	}
	for _, name := range []string{"", " ", "a\nb", string(make([]byte, 61))} {
		if err := c.h.AddPasskey(ctx, "ana", c.session, name, passOrigin, c.begin(d)); ErrorOf(err).Field != "name" {
			t.Errorf("%q: %v", name, err)
		}
	}
	// The password changed while the device was thinking.
	answer := c.begin(d)
	if err := c.h.ChangeOwnPassword(ctx, "ana", c.session, passWord, "another good one"); err != nil {
		t.Fatal(err)
	}
	if err := c.h.AddPasskey(ctx, "ana", c.session, "x", passOrigin, answer); err == nil {
		t.Error("with the password of before")
	}
	if all, _ := c.h.Passkeys(ctx, "ana"); len(all) != 0 {
		t.Errorf("%+v", all)
	}
}

// Who uses a code starts over: a passkey that somebody else added does not stay.
func TestCodeEndsPasskeys(t *testing.T) {
	c, ctx := newPassCase(t), t.Context()
	d := c.device()
	if err := c.add(d); err != nil {
		t.Fatal(err)
	}
	_, code, err := c.h.OwnerCode(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.in(c.ask(d)); err != nil {
		t.Error("the code was not used yet", err)
	}
	if err := c.h.Accept(ctx, "ana", code, "another good one"); err != nil {
		t.Fatal(err)
	}
	if err := c.in(c.ask(d)); !errors.Is(err, ErrPasskey) {
		t.Error(err)
	}
}

// Who is outside asks as much as they want, and who is in does not lose their place.
func TestDevicesHaveALimit(t *testing.T) {
	c := newPassCase(t)
	d := passkeytest.New(t, passOrigin, "ops.example.com")
	made, err := c.h.BeginPasskey(t.Context(), "ana", c.session, passWord, passOrigin)
	if err != nil {
		t.Fatal(err)
	}
	for range mostDevices + 5 {
		if _, err := c.h.AskPasskey(passOrigin); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(c.h.strangers.all); n != mostDevices {
		t.Error(n)
	}
	if err := c.h.AddPasskey(t.Context(), "ana", c.session, "phone", passOrigin, d.Make(made)); err != nil {
		t.Error(err)
	}
}
