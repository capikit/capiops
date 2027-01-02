package dnscert

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/acme"
)

const directory = acme.LetsEncryptURL

// Issuer is the authority that signs the certificates.
type Issuer struct {
	// Directory is its address. Empty is the one of Let's Encrypt.
	Directory string
	// Seen waits until everybody sees a record. Replaced in tests.
	Seen func(ctx context.Context, name, value string) error
}

// NewAccount is the key by which the authority knows this server.
func NewAccount() ([]byte, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalECPrivateKey(k)
	return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), err
}

// Issue asks for one certificate, proving the name by the TXT record. It gives
// the private key and the chain, as text.
func (i Issuer) Issue(ctx context.Context, account []byte, name string, p Provider) ([]byte, error) {
	b, _ := pem.Decode(account)
	if b == nil {
		return nil, errors.New("the key of the account is not whole")
	}
	key, err := x509.ParseECPrivateKey(b.Bytes)
	if err != nil {
		return nil, fmt.Errorf("the key of the account: %w", err)
	}
	if i.Directory == "" {
		i.Directory = directory
	}
	if i.Seen == nil {
		i.Seen = waitTXT
	}
	client := &acme.Client{Key: key, DirectoryURL: i.Directory, UserAgent: "capiops"}
	// The admin accepts the agreement of the authority by turning this on: the
	// web interface, the command and the guide say so.
	if _, err := client.Register(ctx, &acme.Account{}, acme.AcceptTOS); err != nil && !errors.Is(err, acme.ErrAccountAlreadyExists) {
		return nil, fmt.Errorf("the account: %w", err)
	}
	order, err := client.AuthorizeOrder(ctx, acme.DomainIDs(name))
	if err != nil {
		return nil, fmt.Errorf("the order: %w", err)
	}
	for _, u := range order.AuthzURLs {
		if err := i.authorize(ctx, client, u, name, p); err != nil {
			return nil, err
		}
	}
	if order, err = client.WaitOrder(ctx, order.URI); err != nil {
		return nil, fmt.Errorf("the order: %w", err)
	}
	certKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	csr, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{DNSNames: []string{name}}, certKey)
	if err != nil {
		return nil, err
	}
	chain, _, err := client.CreateOrderCert(ctx, order.FinalizeURL, csr, true)
	if err != nil {
		return nil, fmt.Errorf("the certificate: %w", err)
	}
	der, err := x509.MarshalECPrivateKey(certKey)
	if err != nil {
		return nil, err
	}
	bundle := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})
	for _, der := range chain {
		bundle = append(bundle, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	}
	cert, err := Parse(bundle)
	if err != nil {
		return nil, err
	}
	if err := cert.Leaf.VerifyHostname(name); err != nil {
		return nil, fmt.Errorf("the certificate that came is not for %s", name)
	}
	return bundle, nil
}

func (i Issuer) authorize(ctx context.Context, client *acme.Client, at, name string, p Provider) (err error) {
	z, err := client.GetAuthorization(ctx, at)
	if err != nil {
		return fmt.Errorf("the authorization: %w", err)
	}
	if z.Status == acme.StatusValid {
		return nil
	}
	var chal *acme.Challenge
	for _, c := range z.Challenges {
		if c.Type == "dns-01" {
			chal = c
		}
	}
	if chal == nil {
		return errors.New("the authority does not take a proof by DNS for this name")
	}
	value, err := client.DNS01ChallengeRecord(chal.Token)
	if err != nil {
		return err
	}
	if err := p.SetTXT(ctx, value); err != nil {
		return err
	}
	defer func() {
		// A record that stays does no harm, and the next one takes its place.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		_ = p.ClearTXT(ctx)
	}()
	if err := i.Seen(ctx, "_acme-challenge."+name, value); err != nil {
		return err
	}
	// Some services take a while to answer the same in all of their servers.
	if s, ok := p.(interface{ settle() time.Duration }); ok {
		if err := sleep(ctx, s.settle()); err != nil {
			return err
		}
	}
	if _, err := client.Accept(ctx, chal); err != nil {
		return fmt.Errorf("the proof: %w", err)
	}
	if _, err := client.WaitAuthorization(ctx, z.URI); err != nil {
		return fmt.Errorf("the authority could not confirm the name: %w", err)
	}
	return nil
}

// Short is what went wrong, in one line for a person.
func Short(err error) string {
	var ae *acme.Error
	if errors.As(err, &ae) && ae.Detail != "" {
		return ae.Detail
	}
	var ze *acme.AuthorizationError
	if errors.As(err, &ze) && len(ze.Errors) > 0 {
		return ze.Errors[0].Error()
	}
	return err.Error()
}

// Parse reads what Issue gives: the private key, and then the chain.
func Parse(data []byte) (*tls.Certificate, error) {
	kb, rest := pem.Decode(data)
	if kb == nil || !strings.Contains(kb.Type, "PRIVATE KEY") {
		return nil, errors.New("stored certificate: no private key")
	}
	cert, err := tls.X509KeyPair(rest, pem.EncodeToMemory(kb))
	if err != nil {
		return nil, err
	}
	if cert.Leaf == nil {
		if cert.Leaf, err = x509.ParseCertificate(cert.Certificate[0]); err != nil {
			return nil, err
		}
	}
	return &cert, nil
}

// waitTXT waits until the DNS service's own servers answer fqdn with value.
// The CA asks those servers directly, so nothing else needs to have seen the
// record. When none of them can be asked from here (a network that only
// lets DNS through its own resolver), it waits a little and lets the CA be
// the judge.
func waitTXT(ctx context.Context, fqdn, value string) error {
	servers := authoritative(ctx, fqdn)
	deadline := time.Now().Add(3 * time.Minute)
	blind := time.Now().Add(40 * time.Second)
	steady := 0
	for {
		seen, reached := 0, 0
		for _, ns := range servers {
			r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return (&net.Dialer{Timeout: 4 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ns, "53"))
			}}
			qctx, cancel := context.WithTimeout(ctx, 6*time.Second)
			txts, err := r.LookupTXT(qctx, fqdn)
			cancel()
			var de *net.DNSError
			if err != nil && !(errors.As(err, &de) && de.IsNotFound) {
				continue // this server did not answer
			}
			reached++
			for _, t := range txts {
				if t == value {
					seen++
					break
				}
			}
		}
		// One answer is not enough: a service with several servers behind
		// one name can show the new value and then an old one again. The
		// value has to be there three times in a row.
		if reached > 0 && seen == reached {
			if steady++; steady >= 3 {
				return nil
			}
		} else {
			steady = 0
		}
		if (reached == 0 && time.Now().After(blind)) || time.Now().After(deadline) {
			return nil
		}
		if err := sleep(ctx, 5*time.Second); err != nil {
			return err
		}
	}
}

// authoritative finds the name servers of the zone fqdn is in.
func authoritative(ctx context.Context, fqdn string) []string {
	for zone := fqdn; strings.Contains(zone, "."); zone = zone[strings.Index(zone, ".")+1:] {
		qctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		ns, err := net.DefaultResolver.LookupNS(qctx, zone)
		cancel()
		if err == nil && len(ns) > 0 {
			out := make([]string, 0, len(ns))
			for _, n := range ns {
				out = append(out, strings.TrimSuffix(n.Host, "."))
			}
			return out
		}
	}
	return nil
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
