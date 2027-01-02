// Package company asks a company who somebody is: a provider of OpenID Connect, or a
// directory with LDAP. It only knows how to ask. Who that person is here, and what
// they can do, is of package app.
package company

import (
	"cmp"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// wait is how long the other side has for each answer.
const wait = 15 * time.Second

var attribute = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*$`)

// Person is somebody of the company, who proved it there.
type Person struct {
	// Provider and Subject say who it is, and never change. The name can.
	Provider, Subject, Name string
	// FullName and Email are what the company says, if it does.
	FullName, Email string
	Groups          []string
	How             string
	DN              string // only of a directory
}

// OIDC is a provider of OpenID Connect.
type OIDC struct {
	// Title is what the button says: Sign in with Title.
	Title  string `yaml:"title,omitempty" json:"title,omitempty"`
	Issuer string `yaml:"issuer" json:"issuer"`
	Client string `yaml:"client" json:"client"`
	// GroupsClaim is where the provider says the groups. It is groups in most.
	GroupsClaim string `yaml:"groups_claim,omitempty" json:"groups_claim,omitempty"`
	// CA is the certificate of who signs the one of the provider, in PEM, when it is
	// of the company itself.
	CA string `yaml:"ca,omitempty" json:"ca,omitempty"`
}

// LDAP is a directory.
type LDAP struct {
	Address string `yaml:"address" json:"address"`
	// Account is who can search in it, as in cn=reader,dc=example,dc=com.
	Account string `yaml:"account" json:"account"`
	Base    string `yaml:"base" json:"base"`
	// Login is the attribute that people type as their name: uid in most, and
	// sAMAccountName in Active Directory.
	Login string `yaml:"login,omitempty" json:"login,omitempty"`
	CA    string `yaml:"ca,omitempty" json:"ca,omitempty"`
}

func (o *OIDC) Check() error {
	u, err := url.Parse(strings.TrimSpace(o.Issuer))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("issuer is the address of the provider, with https://, as in https://keycloak.example.com/realms/company")
	}
	o.Issuer, o.Client = strings.TrimSpace(o.Issuer), strings.TrimSpace(o.Client)
	if o.Client == "" {
		return errors.New("client is the name that the provider gave to capiops (client ID)")
	}
	o.Title, o.GroupsClaim = cmp.Or(oneLine(strings.TrimSpace(o.Title)), u.Hostname()), cmp.Or(strings.TrimSpace(o.GroupsClaim), "groups")
	if len([]rune(o.Title)) > 40 {
		return errors.New("title has at most 40 letters: it goes in a button")
	}
	_, err = trusting(o.CA)
	return err
}

func (l *LDAP) Check() error {
	l.Address, l.Account, l.Base = strings.TrimSpace(l.Address), strings.TrimSpace(l.Account), strings.TrimSpace(l.Base)
	u, err := url.Parse(l.Address)
	if err != nil || u.Scheme != "ldaps" && u.Scheme != "ldap" || u.Hostname() == "" || u.User != nil || strings.Trim(u.Path, "/") != "" {
		return errors.New("address is the one of the directory, as in ldaps://ldap.example.com")
	}
	if l.Account == "" || l.Base == "" {
		return errors.New("account is who can search in the directory, as in cn=reader,dc=example,dc=com, and base is where the people are, as in dc=example,dc=com")
	}
	if l.Login = cmp.Or(strings.TrimSpace(l.Login), "uid"); !attribute.MatchString(l.Login) {
		return errors.New("login is the attribute with the name that people type, as uid or sAMAccountName")
	}
	_, err = trusting(l.CA)
	return err
}

// trusting is TLS with the authorities of this computer, and the one of the
// company.
func trusting(ca string) (*tls.Config, error) {
	conf := &tls.Config{MinVersion: tls.VersionTLS12}
	if strings.TrimSpace(ca) == "" {
		return conf, nil
	}
	pool, err := x509.SystemCertPool()
	if err != nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM([]byte(ca)) {
		return nil, errors.New("ca is a certificate in PEM, that begins with -----BEGIN CERTIFICATE-----")
	}
	conf.RootCAs = pool
	return conf, nil
}

// strictClient is for what has secrets in it: it does not follow to another place.
func strictClient(ca string) (*http.Client, error) {
	conf, err := trusting(ca)
	if err != nil {
		return nil, err
	}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.TLSClientConfig = conf
	t.DisableKeepAlives = true
	return &http.Client{Timeout: wait, Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, nil
}

// oneLine is for what another program wrote, that goes to a log or to a page.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
