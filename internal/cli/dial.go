package cli

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/api"
)

// dial is a client of a capiops on the network. There is no limit of time for
// the answer, because one of them follows a run.
func (x login) dial() *api.Client {
	t := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
		TLSHandshakeTimeout: 10 * time.Second,
		ForceAttemptHTTP2:   true,
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
	}
	if x.Certificate != "" {
		// Instead of the authorities and the name, only the one that a person
		// confirmed is good, as the known_hosts of ssh.
		t.TLSClientConfig.InsecureSkipVerify = true //nolint:gosec
		t.TLSClientConfig.VerifyConnection = func(s tls.ConnectionState) error { return isPinned(s.PeerCertificates, x.Certificate) }
	}
	return &api.Client{Base: x.Server, Token: x.Token, HTTP: &http.Client{
		Transport: t,
		// The key goes to this address and to no other.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// encrypted is the same address with https, when the server sends there who comes
// without it, as in a container, where nobody is on the same computer. Nothing of
// the person goes in the question. It follows to no other address.
func encrypted(ctx context.Context, server string) (string, error) {
	if !strings.HasPrefix(server, "http://") {
		return server, nil
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, server+"/", nil)
	if err != nil {
		return "", err
	}
	res, err := login{Server: server}.dial().HTTP.Do(r)
	if err != nil {
		return server, nil //nolint:nilerr // the next request says why
	}
	defer res.Body.Close()
	to, err := res.Location()
	if err != nil || to.Host == r.URL.Host && to.Scheme == "http" {
		return server, nil //nolint:nilerr // it sends nowhere else
	}
	if to.Scheme == "https" && to.Host == r.URL.Host {
		return "https://" + to.Host, nil
	}
	return "", fmt.Errorf("%s sends to another address. If that one is your server, write it: `cops login %s`", server, strconv.Quote(to.Scheme+"://"+to.Host))
}

func fingerprint(c *x509.Certificate) string {
	sum := sha256.Sum256(c.Raw)
	return hex.EncodeToString(sum[:])
}

// pinOf is what is kept of a chain that a person confirmed. The certificates of
// capiops change with the address and with time, but the authority that signs
// them is of only one capiops. Of any other server it is its own certificate.
func pinOf(chain []*x509.Certificate) string {
	if len(chain) == 2 && strings.HasPrefix(chain[1].Subject.CommonName, "capiops (") && chain[0].CheckSignatureFrom(chain[1]) == nil {
		return fingerprint(chain[1])
	}
	return fingerprint(chain[0])
}

var errCertificate = errors.New("the certificate of the server is not the one that you confirmed. If capiops was installed again there, sign in again with `cops login`. If not, somebody can be in the middle")

func isPinned(chain []*x509.Certificate, pin string) error {
	if len(chain) == 0 || pinOf(chain) != pin {
		return errCertificate
	}
	if now := time.Now(); now.After(chain[0].NotAfter) || now.Before(chain[0].NotBefore) {
		return errors.New("the certificate of the server is out of date, or the clock of this computer is wrong")
	}
	return nil
}

// unknownCertificate looks at the certificate of a server, before anything is
// sent. It gives nothing when this computer already trusts it.
func unknownCertificate(ctx context.Context, server string) ([]*x509.Certificate, error) {
	if !strings.HasPrefix(server, "https://") {
		return nil, nil
	}
	c := login{Server: server}.dial()
	var chain []*x509.Certificate
	t := c.HTTP.Transport.(*http.Transport)
	t.DisableKeepAlives = true
	err := c.Do(ctx, http.MethodGet, "/health", nil, nil)
	var bad *tls.CertificateVerificationError
	if !errors.As(err, &bad) {
		return nil, err
	}
	// Again, only to take the certificate, and stopping before any request.
	t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true, VerifyConnection: func(s tls.ConnectionState) error { //nolint:gosec
		chain = s.PeerCertificates
		return errCertificate
	}}
	if err := c.Do(ctx, http.MethodGet, "/health", nil, nil); len(chain) == 0 {
		return nil, err
	}
	return chain, nil
}

// trust gives the certificate to keep, after a person has compared it.
func trust(ctx context.Context, server, expected string) (string, error) {
	chain, err := unknownCertificate(ctx, server)
	if err != nil || chain == nil {
		return "", err
	}
	print := fingerprint(chain[0])
	if expected != "" {
		if strings.ToLower(strings.ReplaceAll(expected, ":", "")) != print {
			return "", fmt.Errorf("the certificate of %s is another one:\n%s", server, print)
		}
		return pinOf(chain), nil
	}
	if !interactive() {
		return "", fmt.Errorf("this computer does not know the certificate of %s. If it is this one, use --trust with it:\n%s", server, print)
	}
	ok, err := confirm("Is this your server?", "This computer does not know its certificate. Its fingerprint (SHA-256), which\n`sudo cops server status` shows there, is:\n\n"+print, "Yes, it is mine")
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errors.New("nothing was sent to it")
	}
	return pinOf(chain), nil
}
