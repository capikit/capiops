package app

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/company"
	"github.com/go-webauthn/webauthn/webauthn"
)

// CompanyPath is the page where the provider sends the browser back. An admin
// writes it there, after the address of this server.
const CompanyPath = "/auth/callback"

// trip is a browser that went to the provider and did not come back yet.
type trip struct {
	company.Trip
	browser        []byte // the hash of what only that browser has
	issuer, client string
}

var errTrip = Invalid(errors.New("this took too long, or began in another browser: begin again"))

// GoCompany gives the address of the provider where the browser goes, and what
// only that browser keeps until it comes back. With a user, it is to connect them,
// who is signed in with session and knows the password.
func (h *Home) GoCompany(ctx context.Context, origin, user string, session []byte, password string) (to, browser string, err error) {
	c, _, err := h.company(ctx)
	if err != nil {
		return "", "", err
	}
	if c.OIDC == nil {
		return "", "", Invalid(errors.New("this server has no login of a company"))
	}
	at, err := url.Parse(origin)
	if err != nil || at.Scheme != "https" || at.Host == "" {
		return "", "", Invalid(errors.New("open this page with https://"))
	}
	hash := ""
	if user != "" {
		if hash, err = h.provePassword(ctx, user, password, "password"); err != nil {
			return "", "", err
		}
	}
	to, t, err := c.OIDC.Go(ctx, "https://"+strings.ToLower(at.Host)+CompanyPath)
	if err != nil {
		return "", "", h.offline("OpenID Connect", err)
	}
	browser = rand.Text()
	place := &h.trips
	if user != "" {
		place = &h.devices
	}
	place.add(waiting{data: webauthn.SessionData{Challenge: "trip " + t.State}, user: user, password: hash, session: session,
		trip: &trip{t, Hash(browser), c.OIDC.Issuer, c.OIDC.Client}})
	return to, browser, nil
}

// BackCompany is when the browser came back with a code. It opens a session or, when
// the trip was to connect somebody, who has to be still signed in with session, it
// connects them and there is no new one.
func (h *Home) BackCompany(ctx context.Context, state, code, browser string, user string, session []byte) (name, opened string, until time.Time, err error) {
	w, ok := h.trips.take("trip " + state)
	if !ok {
		w, ok = h.devices.take("trip " + state)
	}
	if !ok || w.trip == nil || subtle.ConstantTimeCompare(w.trip.browser, Hash(browser)) != 1 {
		return "", "", until, errTrip
	}
	if w.user != "" && (w.user != user || subtle.ConstantTimeCompare(w.session, session) != 1) {
		return "", "", until, errTrip
	}
	c, kept, err := h.company(ctx)
	if err != nil {
		return "", "", until, err
	}
	// An admin changed it meanwhile.
	if c.OIDC == nil || c.OIDC.Issuer != w.trip.issuer || c.OIDC.Client != w.trip.client {
		return "", "", until, errTrip
	}
	secret := []byte{}
	if kept.OIDCSecret != nil {
		if secret, err = h.Vault.Unseal(ctx, kept.OIDCSecret, aboutOIDC); err != nil {
			return "", "", until, err
		}
	}
	who, err := c.OIDC.Who(ctx, string(secret), code, w.trip.Trip)
	if err != nil {
		return "", "", until, h.offline("OpenID Connect", err)
	}
	if w.user != "" {
		return w.user, "", until, h.connect(as(ctx, w.user), w.user, w.password, kept.Settings, who)
	}
	return h.come(ctx, c, kept.Settings, who)
}
