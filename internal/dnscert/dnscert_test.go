package dnscert

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeProvider keeps what is written in the DNS service.
type fakeProvider struct {
	mu  sync.Mutex
	txt string
}

func (p *fakeProvider) SetAddress(context.Context, string) error { return nil }
func (p *fakeProvider) SetTXT(_ context.Context, v string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.txt = v
	return nil
}
func (p *fakeProvider) ClearTXT(ctx context.Context) error { return p.SetTXT(ctx, "") }
func (p *fakeProvider) current() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.txt
}

// fakeCA is a tiny authority, whose orders need a proof by DNS: it is good only
// while the provider has a TXT value that was not used before.
type fakeCA struct {
	srv    *httptest.Server
	dns    *fakeProvider
	caKey  *ecdsa.PrivateKey
	caCert *x509.Certificate
	mu     sync.Mutex
	valid  map[string]bool
	seen   map[string]bool
	issued []byte
	orders int
}

func newFakeCA(t *testing.T, dns *fakeProvider) *fakeCA {
	t.Helper()
	f := &fakeCA{dns: dns, valid: map[string]bool{}, seen: map[string]bool{}}
	f.caKey, _ = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Fake Test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour), IsCA: true,
		BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &f.caKey.PublicKey, f.caKey)
	if err != nil {
		t.Fatal(err)
	}
	f.caCert, _ = x509.ParseCertificate(der)
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeCA) serve(w http.ResponseWriter, r *http.Request) {
	base := f.srv.URL
	w.Header().Set("Replay-Nonce", base64.RawURLEncoding.EncodeToString([]byte(time.Now().String())))
	payload := func() []byte {
		var jws struct{ Payload string }
		_ = json.NewDecoder(r.Body).Decode(&jws)
		b, _ := base64.RawURLEncoding.DecodeString(jws.Payload)
		return b
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	orderJSON := func() string {
		status := "pending"
		if f.valid["1"] {
			status = "ready"
		}
		return `{"status":"` + status + `","authorizations":["` + base + `/authz/1"],"finalize":"` + base + `/finalize"}`
	}
	p := r.URL.Path
	switch {
	case p == "/dir":
		_ = json.NewEncoder(w).Encode(map[string]string{"newNonce": base + "/nonce", "newAccount": base + "/acct", "newOrder": base + "/order"})
	case p == "/nonce":
	case p == "/acct":
		w.Header().Set("Location", base+"/acct/1")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"status":"valid"}`)
	case p == "/order":
		f.orders++
		f.valid = map[string]bool{}
		w.Header().Set("Location", base+"/order/1")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, orderJSON())
	case p == "/order/1":
		io.WriteString(w, orderJSON())
	case strings.HasPrefix(p, "/authz/"):
		id := strings.TrimPrefix(p, "/authz/")
		status := "pending"
		if f.valid[id] {
			status = "valid"
		}
		fmt.Fprintf(w, `{"status":%q,"identifier":{"type":"dns","value":"home.example.org"},"challenges":[{"type":"http-01","url":"%s/x","token":"h"},{"type":"dns-01","url":"%s/chal/%s","token":"tok%s-%d","status":%q}]}`,
			status, base, base, id, id, f.orders, status)
	case strings.HasPrefix(p, "/chal/"):
		id := strings.TrimPrefix(p, "/chal/")
		txt := f.dns.current()
		if txt == "" || f.seen[txt] {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusForbidden)
			io.WriteString(w, `{"type":"urn:ietf:params:acme:error:dns","detail":"no fresh TXT record"}`)
			return
		}
		f.seen[txt], f.valid[id] = true, true
		fmt.Fprintf(w, `{"type":"dns-01","url":"%s/chal/%s","token":"tok%s","status":"valid"}`, base, id, id)
	case p == "/finalize":
		var req struct{ CSR string }
		_ = json.Unmarshal(payload(), &req)
		der, _ := base64.RawURLEncoding.DecodeString(req.CSR)
		csr, err := x509.ParseCertificateRequest(der)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		leaf := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: csr.DNSNames[0]},
			DNSNames: csr.DNSNames, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(90 * 24 * time.Hour),
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, KeyUsage: x509.KeyUsageDigitalSignature}
		ld, err := x509.CreateCertificate(rand.Reader, leaf, f.caCert, csr.PublicKey, f.caKey)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		f.issued = append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ld}),
			pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: f.caCert.Raw})...)
		w.Header().Set("Location", base+"/order/1")
		io.WriteString(w, `{"status":"valid","certificate":"`+base+`/cert"}`)
	case p == "/cert":
		w.Header().Set("Content-Type", "application/pem-certificate-chain")
		w.Write(f.issued)
	default:
		http.NotFound(w, r)
	}
}

func TestIssue(t *testing.T) {
	dns := &fakeProvider{}
	ca := newFakeCA(t, dns)
	i := Issuer{Directory: ca.srv.URL + "/dir", Seen: func(_ context.Context, name, value string) error {
		if name != "_acme-challenge.home.example.org" || dns.current() != value {
			t.Errorf("%s %s", name, value)
		}
		return nil
	}}
	account, err := NewAccount()
	if err != nil {
		t.Fatal(err)
	}
	for range 2 { // and a renewal
		text, err := i.Issue(t.Context(), account, "home.example.org", dns)
		if err != nil {
			t.Fatal(err)
		}
		c, err := Parse(text)
		if err != nil || c.Leaf.VerifyHostname("home.example.org") != nil || len(c.Certificate) != 2 {
			t.Error(err)
		}
	}
	if dns.current() != "" {
		t.Error("the proof stayed in the DNS service")
	}
	i.Seen = func(context.Context, string, string) error { return dns.ClearTXT(t.Context()) }
	if _, err := i.Issue(t.Context(), account, "home.example.org", dns); err == nil || Short(err) != "no fresh TXT record" {
		t.Error(err)
	}
	if _, err := i.Issue(t.Context(), []byte("x"), "home.example.org", dns); err == nil {
		t.Error("an account that is not one")
	}
}

func TestFullName(t *testing.T) {
	for _, x := range [][3]string{
		{" My-Home ", "my-home.duckdns.org", DuckDNS}, {"https://my-home.duckdns.org/", "my-home.duckdns.org", DuckDNS},
		{"home.dedyn.io", "home.dedyn.io", DeSEC}, {"infra.example.com.", "infra.example.com", DeSEC},
		{"a.b.duckdns.org", "", ""}, {"duckdns.org", "", ""}, {"", "", ""}, {"a&token=b", "", ""}, {"-a", "", ""}, {"a/b.example.com", "", ""}, {"a..b", "", ""},
	} {
		got, err := FullName(x[0])
		if got != x[1] || (err == nil) != (x[1] != "") || got != "" && ServiceOf(got) != x[2] {
			t.Errorf("%v: %q %v", x, got, err)
		}
	}
}

// DuckDNS takes the token in the address of the request, and no error has it.
func TestTokenIsNotTold(t *testing.T) {
	said := "OK"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("token") != "secret" || r.FormValue("domains") != "home" {
			t.Error(r.URL)
		}
		_, _ = io.WriteString(w, said)
	}))
	d := &duckDNS{base: s.URL, name: "home", token: "secret", c: http.DefaultClient}
	if err := d.SetAddress(t.Context(), "192.0.2.1"); err != nil {
		t.Error(err)
	}
	said = "KO"
	if err := d.SetAddress(t.Context(), "192.0.2.1"); err == nil || !strings.Contains(err.Error(), "check the name and the token") {
		t.Error(err)
	}
	s.Close()
	if err := d.SetTXT(t.Context(), "x"); err == nil || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "token=") {
		t.Error(err)
	}
}

func TestDeSEC(t *testing.T) {
	var got []string
	code := http.StatusOK
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, r.Method+" "+r.URL.Path+" "+r.Header.Get("Authorization")+" "+string(b))
		w.WriteHeader(code)
	}))
	defer s.Close()
	d := &deSEC{base: s.URL, zone: "home.dedyn.io", token: "secret", c: http.DefaultClient}
	if err := errors.Join(d.SetAddress(t.Context(), "192.0.2.1"), d.SetTXT(t.Context(), "x"), d.ClearTXT(t.Context())); err != nil {
		t.Error(err)
	}
	if len(got) != 3 || !strings.HasPrefix(got[0], `PUT /api/v1/domains/home.dedyn.io/rrsets/ Token secret [{"subname":"","type":"A"`) || !strings.Contains(got[1], `["\"x\""]`) {
		t.Error(got)
	}
	for c, want := range map[int]string{401: "refused the token", 404: "no domain home.dedyn.io", 429: "limiting", 503: "not working right now", 400: "status 400"} {
		code = c
		if err := d.SetAddress(t.Context(), "192.0.2.1"); err == nil || !strings.Contains(err.Error(), want) {
			t.Error(c, err)
		}
	}
}
