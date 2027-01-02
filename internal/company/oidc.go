package company

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/url"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Trip is a browser that went to the provider. What is in it comes back with the
// browser, or proves that the answer is the one of this trip.
type Trip struct {
	State, Nonce, Verifier, Redirect string
}

// Provider is its name in what is kept.
func (o *OIDC) Provider() string { return "oidc " + o.Issuer }

// Try finds out whether there is a provider there.
func (o *OIDC) Try(ctx context.Context) error {
	_, err := o.provider(ctx)
	return err
}

// Go gives the address where the browser goes. redirect is where it comes back.
func (o *OIDC) Go(ctx context.Context, redirect string) (to string, t Trip, err error) {
	p, err := o.provider(ctx)
	if err != nil {
		return "", t, err
	}
	t = Trip{rand.Text(), rand.Text(), oauth2.GenerateVerifier(), redirect}
	return o.config(p, "", redirect).AuthCodeURL(t.State, oidc.Nonce(t.Nonce), oauth2.S256ChallengeOption(t.Verifier)), t, nil
}

func (o *OIDC) provider(ctx context.Context) (*oidc.Provider, error) {
	c, err := strictClient(o.CA)
	if err != nil {
		return nil, err
	}
	p, err := oidc.NewProvider(oidc.ClientContext(ctx, c), o.Issuer)
	if err != nil {
		return nil, err
	}
	var more struct {
		Keys string `json:"jwks_uri"`
	}
	if err := p.Claims(&more); err != nil {
		return nil, err
	}
	all := []string{p.Endpoint().AuthURL, p.Endpoint().TokenURL, more.Keys}
	if info := p.UserInfoEndpoint(); info != "" {
		all = append(all, info)
	}
	for _, at := range all {
		if u, err := url.Parse(at); err != nil || u.Scheme != "https" {
			return nil, errors.New("it gives an address without https://")
		}
	}
	return p, nil
}

func (o *OIDC) config(p *oidc.Provider, secret, redirect string) *oauth2.Config {
	return &oauth2.Config{ClientID: o.Client, ClientSecret: secret, Endpoint: p.Endpoint(), RedirectURL: redirect, Scopes: []string{oidc.ScopeOpenID, "profile", "email"}}
}

// Who changes the code for what the provider signed about the person.
func (o *OIDC) Who(ctx context.Context, secret, code string, t Trip) (out Person, err error) {
	web, err := strictClient(o.CA)
	if err != nil {
		return out, err
	}
	ctx = oidc.ClientContext(ctx, web)
	p, err := o.provider(ctx)
	if err != nil {
		return out, err
	}
	conf := o.config(p, secret, t.Redirect)
	token, err := conf.Exchange(ctx, code, oauth2.VerifierOption(t.Verifier))
	if err != nil {
		// Without the body, which can have more than the reason.
		if r := (*oauth2.RetrieveError)(nil); errors.As(err, &r) {
			return out, fmt.Errorf("it refused the code: %s %s", cmp.Or(r.ErrorCode, r.Response.Status), oneLine(r.ErrorDescription))
		}
		return out, err
	}
	raw, _ := token.Extra("id_token").(string)
	id, err := p.VerifierContext(ctx, &oidc.Config{ClientID: o.Client}).Verify(ctx, raw)
	if err != nil {
		return out, err
	}
	if id.Nonce == "" || subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(t.Nonce)) != 1 {
		return out, errors.New("the answer is of another request")
	}
	if id.Subject == "" {
		return out, errors.New("the answer does not say who it is about")
	}
	claims := map[string]any{}
	if err := id.Claims(&claims); err != nil {
		return out, err
	}
	// Some providers say these only when they are asked again.
	if nameIn(claims) == "" || claims[o.GroupsClaim] == nil {
		if info, err := p.UserInfo(ctx, conf.TokenSource(ctx, token)); err == nil && info.Subject == id.Subject {
			more := map[string]any{}
			if err := info.Claims(&more); err != nil {
				return out, err
			}
			for k, v := range more {
				if claims[k] == nil {
					claims[k] = v
				}
			}
		}
	}
	return Person{Provider: o.Provider(), Subject: id.Subject, Name: nameIn(claims), FullName: textIn(claims, "name"), Email: emailIn(claims), Groups: textsIn(claims[o.GroupsClaim]), How: "with OpenID Connect"}, nil
}

func textIn(claims map[string]any, key string) string {
	s, _ := claims[key].(string)
	return s
}

// emailIn leaves out the one that the provider knows that nobody proved.
func emailIn(claims map[string]any) string {
	if proved, said := claims["email_verified"].(bool); said && !proved {
		return ""
	}
	return textIn(claims, "email")
}

func nameIn(claims map[string]any) string {
	for _, k := range []string{"preferred_username", "email"} {
		if s, _ := claims[k].(string); s != "" {
			return s
		}
	}
	return ""
}

// textsIn is for a claim that is one text, or a list of them.
func textsIn(v any) (out []string) {
	switch v := v.(type) {
	case string:
		return []string{v}
	case []any:
		for _, x := range v {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}
