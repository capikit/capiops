package app

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/dnscert"
	"github.com/capikit/capiops/internal/store"
)

// dns is a DNS service and an authority that only exist here.
type dns struct {
	to, token string
	pointed   int
	issued    int
	life      time.Duration
	wrong     error // of the authority
}

func (d *dns) SetAddress(_ context.Context, ip string) error {
	if d.token != "good" {
		return errors.New("check the token")
	}
	d.to, d.pointed = ip, d.pointed+1
	return nil
}
func (d *dns) SetTXT(context.Context, string) error { return nil }
func (d *dns) ClearTXT(context.Context) error       { return nil }

func (d *dns) issue(_ context.Context, account []byte, name string, _ dnscert.Provider) ([]byte, error) {
	if d.wrong != nil {
		return nil, d.wrong
	}
	if len(account) == 0 {
		return nil, errors.New("no account")
	}
	d.issued++
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	t := &x509.Certificate{SerialNumber: big.NewInt(int64(d.issued)), Subject: pkix.Name{Organization: []string{"Somebody"}}, DNSNames: []string{name}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(d.life)}
	der, err := x509.CreateCertificate(rand.Reader, t, t, key.Public(), key)
	if err != nil {
		return nil, err
	}
	private, err := x509.MarshalECPrivateKey(key)
	return append(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: private}), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...), err
}

// namedServer is a server whose name is only in this program.
func namedServer(t *testing.T) (*Home, *dns) {
	t.Helper()
	t.Setenv("CAPIOPS_LISTEN", "0.0.0.0:7070")
	h, err := OpenHome(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	if err := h.Vault.Serve(t.Context()); err != nil {
		t.Fatal(err)
	}
	h.Central = true
	d := &dns{life: 90 * 24 * time.Hour}
	h.names.provider = func(_, token string) dnscert.Provider { d.token = token; return d }
	h.names.issue = d.issue
	h.names.address = func() net.IP { return net.ParseIP("192.0.2.5") }
	h.names.resolve = func(context.Context, string) ([]string, error) { return []string{d.to}, nil }
	return h, d
}

func (h *Home) serves(name string) bool {
	return h.Certificate(&tls.ClientHelloInfo{ServerName: name}) != nil
}

func TestHTTPS(t *testing.T) {
	h, d := namedServer(t)
	ctx := t.Context()
	state := func(want string) HTTPS {
		t.Helper()
		x, err := h.HTTPS(ctx)
		if err != nil || x.State != want {
			t.Fatalf("%+v %v, and not %s", x, err, want)
		}
		return x
	}
	state(HTTPSOff)
	for field, in := range map[string]NewHTTPS{
		"domain": {Domain: "a.b.duckdns.org", Token: "good"},
		"token":  {Domain: "home", Token: "bad"},
		"ip":     {Domain: "home", Token: "good", IP: "home"},
	} {
		if err := h.SetHTTPS(ctx, in); err == nil || ErrorOf(err).Field != field {
			t.Errorf("%s: %v", field, err)
		}
	}
	if err := h.SetHTTPS(ctx, NewHTTPS{Domain: "home"}); err == nil || ErrorOf(err).Field != "token" {
		t.Error(err)
	}
	if err := h.SetHTTPS(ctx, NewHTTPS{Domain: "Home", Token: " good "}); err != nil {
		t.Fatal(err)
	}
	if x := state(HTTPSPending); x.Domain != "home.duckdns.org" || x.IP != "192.0.2.5" || !x.AutoIP || x.URL != "https://home.duckdns.org:7070/" {
		t.Errorf("%+v", x)
	}
	if h.serves("home.duckdns.org") {
		t.Error("it has no certificate yet")
	}
	h.lookAtName(ctx)
	if x := state(HTTPSIssued); x.Issuer != "Somebody" || x.Resolves == nil || !*x.Resolves {
		t.Errorf("%+v", x)
	}
	if !h.serves("HOME.duckdns.org.") || h.serves("other.duckdns.org") || h.serves("") {
		t.Error("the certificate is only for its name")
	}

	// It follows the server, and only when it moves.
	h.names.address = func() net.IP { return net.ParseIP("192.0.2.6") }
	h.lookAtName(ctx)
	if d.to != "192.0.2.5" {
		t.Error("it looks all the time")
	}
	h.names.looked = time.Time{}
	h.lookAtName(ctx)
	if d.to != "192.0.2.6" || d.issued != 1 {
		t.Error(d.to, d.issued)
	}

	// Another address keeps the token and the certificate.
	if err := h.SetHTTPS(ctx, NewHTTPS{Domain: "home", IP: "192.0.2.7"}); err != nil {
		t.Fatal(err)
	}
	h.lookAtName(ctx)
	if x := state(HTTPSIssued); x.IP != "192.0.2.7" || x.AutoIP || d.issued != 1 {
		t.Errorf("%+v %d", x, d.issued)
	}

	// Another name has another certificate, and the one of before is not used.
	if err := h.SetHTTPS(ctx, NewHTTPS{Domain: "office"}); err != nil {
		t.Fatal(err)
	}
	h.lookAtName(ctx)
	if !h.serves("office.duckdns.org") || h.serves("home.duckdns.org") {
		t.Error("the name did not change")
	}
	if err := h.DeleteHTTPS(ctx); err != nil {
		t.Fatal(err)
	}
	h.lookAtName(ctx)
	if state(HTTPSOff); h.serves("office.duckdns.org") {
		t.Error("the name is still there")
	}
	if err := h.DeleteHTTPS(ctx); err == nil {
		t.Error("there was no name")
	}
	all, err := h.Store.Changes(ctx, store.WhichChanges{}, 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range all {
		if strings.Contains(c.Detail+c.Before+c.After+c.Target, "good") {
			t.Error("the token is in the audit", c)
		}
	}
}

// After a failure it waits longer each time, and a certificate that is still good
// goes on.
func TestHTTPSFails(t *testing.T) {
	h, d := namedServer(t)
	ctx := t.Context()
	d.wrong = errors.New("no")
	if err := h.SetHTTPS(ctx, NewHTTPS{Domain: "home", Token: "good"}); err != nil {
		t.Fatal(err)
	}
	h.lookAtName(ctx)
	x, err := h.HTTPS(ctx)
	if err != nil || x.State != HTTPSError || !strings.Contains(x.Error, "no") || x.NextTry == nil || time.Until(*x.NextTry) < 4*time.Minute {
		t.Fatalf("%+v %v", x, err)
	}
	d.wrong, h.names.looked = nil, time.Time{}
	if h.lookAtName(ctx); d.issued != 0 {
		t.Error("it did not wait")
	}
	d.life = time.Minute // so it is time for another one at once
	// Who saves it again does not wait.
	if err := h.SetHTTPS(ctx, NewHTTPS{Domain: "home"}); err != nil {
		t.Fatal(err)
	}
	h.lookAtName(ctx)
	d.wrong, h.names.looked = errors.New("not now"), time.Time{}
	h.lookAtName(ctx)
	if x, err := h.HTTPS(ctx); err != nil || x.State != HTTPSIssued || !strings.Contains(x.Error, "not now") || !h.serves("home.duckdns.org") {
		t.Errorf("%+v %v", x, err)
	}
}

func TestHTTPSIsOfAServer(t *testing.T) {
	h, err := OpenHome(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if _, err := h.HTTPS(t.Context()); err == nil || ErrorOf(err).Code != codeNotCentral {
		t.Error(err)
	}
	s, _ := namedServer(t)
	t.Setenv("CAPIOPS_LISTEN", "127.0.0.1:7070")
	if err := s.SetHTTPS(t.Context(), NewHTTPS{Domain: "home", Token: "good"}); err == nil || ErrorOf(err).Field != "ip" {
		t.Error("nobody would reach it", err)
	}
}
