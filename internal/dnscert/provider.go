// Package dnscert gets a certificate that every browser trusts, for a server that
// the internet does not reach. Such a server cannot answer the questions of the
// authority, so the name is proved by DNS (ACME DNS-01): capiops writes a record
// in a DNS service where the admin has an account, and the authority reads it
// there. The name points to the private address of the server, which is all that
// a browser of the same network needs.
//
// It only knows how to do it. What is kept, and when it is done again, is of
// package app.
package dnscert

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// The DNS services that capiops can write to.
const (
	DuckDNS = "duckdns"
	DeSEC   = "desec"
)

const (
	duckDNSAt = "https://www.duckdns.org"
	deSECAt   = "https://desec.io"
)

// Provider writes the records of one name at a DNS service.
type Provider interface {
	// SetAddress points the name to ip.
	SetAddress(ctx context.Context, ip string) error
	// SetTXT publishes value at _acme-challenge.<name>; ClearTXT removes it.
	SetTXT(ctx context.Context, value string) error
	ClearTXT(ctx context.Context) error
}

var labelRE = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// FullName is the whole name of what an admin typed. Only one word is of DuckDNS:
// my-home is my-home.duckdns.org.
func FullName(name string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.TrimPrefix(strings.TrimPrefix(name, "https://"), "http://")
	name = strings.TrimSuffix(strings.TrimSuffix(name, "/"), ".")
	if name == "" {
		return "", errors.New("the name is required")
	}
	if !strings.Contains(name, ".") {
		name += ofDuckDNS
	}
	if len(name) > 253 {
		return "", errors.New("the name is too long")
	}
	for _, l := range strings.Split(name, ".") {
		if !labelRE.MatchString(l) {
			return "", errors.New("the name has only letters, digits, hyphens and dots, like my-home.duckdns.org")
		}
	}
	if home, is := strings.CutSuffix(name, ofDuckDNS); name == ofDuckDNS[1:] || is && strings.Contains(home, ".") {
		return "", errors.New("a name of DuckDNS is like my-home.duckdns.org")
	}
	return name, nil
}

const ofDuckDNS = ".duckdns.org"

// ServiceOf says where a whole name is: the name itself tells it. A domain of
// somebody is in deSEC, which is the one that takes it.
func ServiceOf(name string) string {
	if strings.HasSuffix(name, ofDuckDNS) {
		return DuckDNS
	}
	return DeSEC
}

// SiteOf is where the account of a whole name is.
func SiteOf(name string) string {
	if ServiceOf(name) == DuckDNS {
		return "duckdns.org"
	}
	return "desec.io"
}

// NewProvider builds the client of the DNS service of a whole name.
func NewProvider(domain, token string) Provider {
	client := &http.Client{Timeout: 30 * time.Second}
	if ServiceOf(domain) == DuckDNS {
		return &duckDNS{base: duckDNSAt, name: strings.TrimSuffix(domain, ofDuckDNS), token: token, c: client}
	}
	return &deSEC{base: deSECAt, zone: domain, token: token, c: client}
}

// netError describes a failed request without its address: DuckDNS takes
// the token in the query string, and it must not reach logs or the panel.
func netError(service string, err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	return fmt.Errorf("%s did not answer: %w", service, err)
}

// duckDNS speaks DuckDNS's update address. One name has one TXT record, and
// every name under it answers with the same address and TXT.
type duckDNS struct {
	base, name, token string
	c                 *http.Client
}

func (d *duckDNS) update(ctx context.Context, extra url.Values) error {
	q := url.Values{"domains": {d.name}, "token": {d.token}}
	for k, v := range extra {
		q[k] = v
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.base+"/update?"+q.Encode(), nil)
	if err != nil {
		return errors.New("DuckDNS: bad request")
	}
	res, err := d.c.Do(req)
	if err != nil {
		return netError("DuckDNS", err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
	if res.StatusCode != http.StatusOK || !bytes.HasPrefix(bytes.TrimSpace(body), []byte("OK")) {
		if res.StatusCode >= 500 {
			return fmt.Errorf("DuckDNS is not working right now (status %d); try again later", res.StatusCode)
		}
		return errors.New("DuckDNS refused the change: check the name and the token of your account")
	}
	return nil
}

// settle is how long to wait after DuckDNS's servers show a new TXT value:
// they do not all change at once, and the CA asks from several places.
func (d *duckDNS) settle() time.Duration { return 45 * time.Second }

func (d *duckDNS) SetAddress(ctx context.Context, ip string) error {
	return d.update(ctx, url.Values{"ip": {ip}})
}
func (d *duckDNS) SetTXT(ctx context.Context, value string) error {
	return d.update(ctx, url.Values{"txt": {value}})
}
func (d *duckDNS) ClearTXT(ctx context.Context) error {
	return d.update(ctx, url.Values{"txt": {""}, "clear": {"true"}})
}

// deSEC speaks desec.io's REST API. The name is a domain of the account
// (dedyn.io names are free).
type deSEC struct {
	base, zone, token string
	c                 *http.Client
}

type rrset struct {
	Subname string   `json:"subname"`
	Type    string   `json:"type"`
	TTL     int      `json:"ttl"`
	Records []string `json:"records"`
}

func (d *deSEC) put(ctx context.Context, sets []rrset) error {
	body, _ := json.Marshal(sets)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, d.base+"/api/v1/domains/"+url.PathEscape(d.zone)+"/rrsets/", bytes.NewReader(body))
	if err != nil {
		return errors.New("deSEC: bad request")
	}
	req.Header.Set("Authorization", "Token "+d.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := d.c.Do(req)
	if err != nil {
		return netError("deSEC", err)
	}
	defer res.Body.Close()
	msg, _ := io.ReadAll(io.LimitReader(res.Body, 600))
	switch {
	case res.StatusCode < 300:
		return nil
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return errors.New("deSEC refused the token: create one on desec.io and paste it again")
	case res.StatusCode == http.StatusNotFound:
		return fmt.Errorf("deSEC has no domain %s on this account", d.zone)
	case res.StatusCode == http.StatusTooManyRequests:
		return errors.New("deSEC is limiting requests for this domain; try again in a few minutes")
	case res.StatusCode >= 500:
		return fmt.Errorf("deSEC is not working right now (status %d); try again later", res.StatusCode)
	}
	return fmt.Errorf("deSEC refused the change (status %d): %s", res.StatusCode, strings.TrimSpace(string(msg)))
}

// deSEC's smallest TTL depends on the domain; an hour is accepted by all.
// The CA asks deSEC's own servers, so the TTL does not delay a certificate.
const desecTTL = 3600

func (d *deSEC) SetAddress(ctx context.Context, ip string) error {
	return d.put(ctx, []rrset{{"", "A", desecTTL, []string{ip}}})
}
func (d *deSEC) SetTXT(ctx context.Context, value string) error {
	return d.put(ctx, []rrset{{"_acme-challenge", "TXT", desecTTL, []string{`"` + value + `"`}}})
}
func (d *deSEC) ClearTXT(ctx context.Context) error {
	return d.put(ctx, []rrset{{"_acme-challenge", "TXT", desecTTL, []string{}}})
}
