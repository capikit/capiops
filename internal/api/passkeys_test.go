package api

import (
	"net/http"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/passkeytest"
)

// namedOrigin is the address of a page of a server with a name.
const namedOrigin = "https://ops.example.com:7070"

// named is a browser in that address, with a proxy in front of the server.
type named struct{ jar http.CookieJar }

func (n named) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("X-Requested-With", "capiops")
	r.Header.Set("Origin", namedOrigin)
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	at := *r.URL
	at.Scheme = "https"
	for _, c := range n.jar.Cookies(&at) {
		r.AddCookie(c)
	}
	res, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		n.jar.SetCookies(&at, res.Cookies())
	}
	return res, err
}

func inName(c *Client) { c.HTTP.Transport = named{c.HTTP.Transport.(page).jar} }

func TestPasskeyRoutes(t *testing.T) {
	c := newSignCase(t)
	registered(t, c.h)
	ctx, p := t.Context(), c.in("ana", goodPassword)
	inName(p)
	d := passkeytest.New(t, namedOrigin, "ops.example.com")
	var options map[string]any
	if err := p.Do(ctx, http.MethodPost, "/auth/passkeys/begin", Password{"not hers"}, &options); code(err) != "invalid" {
		t.Error(err)
	}
	if err := p.Do(ctx, http.MethodPost, "/auth/passkeys/begin", Password{goodPassword}, &options); err != nil {
		t.Fatal(err)
	}
	if err := p.Do(ctx, http.MethodPost, "/auth/passkeys", NewPasskey{"phone", d.Make(options)}, nil); err != nil {
		t.Fatal(err)
	}

	// Another browser, that nobody came in with.
	other := c.page()
	inName(other)
	if err := c.post(other, "/auth/passkey", PasskeyAnswer{d.Sign(options)}); code(err) != "wrong_passkey" {
		t.Error(err)
	}
	if err := other.Do(ctx, http.MethodPost, "/auth/passkey/begin", nil, &options); err != nil {
		t.Fatal(err)
	}
	var me app.Me
	if err := other.Do(ctx, http.MethodPost, "/auth/passkey", PasskeyAnswer{d.Sign(options)}, &me); err != nil || me.Name != "ana" {
		t.Fatal(me, err)
	}
	if me, err := c.me(other); err != nil || me.Name != "ana" {
		t.Error(me, err)
	}

	// A key never changes how its person comes in, and sees only what is hers.
	key, err := c.h.AddKey(ctx, app.Who{Name: "ana", Owner: true}, "laptop", false)
	if err != nil {
		t.Fatal(err)
	}
	laptop := as(c.srv.URL, key)
	if err := c.post(laptop, "/auth/passkeys/begin", Password{goodPassword}); code(err) != "forbidden" {
		t.Error(err)
	}
	var all []app.Passkey
	if err := laptop.Do(ctx, http.MethodGet, "/auth/passkeys", nil, &all); err != nil || len(all) != 1 {
		t.Fatal(all, err)
	}
	if err := laptop.Do(ctx, http.MethodDelete, "/auth/passkeys/"+all[0].ID, nil, nil); code(err) != "forbidden" {
		t.Error(err)
	}
	// And an address of numbers has none.
	if err := c.post(c.page(), "/auth/passkey/begin", nil); code(err) != "invalid" {
		t.Error(err)
	}
}
