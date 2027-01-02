// Package lan opens a port that is safe on a local network: always with TLS, and
// with certificates made here.
package lan

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/capikit/capiops/internal/files"
)

const caFile = files.Private + "/ca.pem"

// CA is the certificate that a phone can trust, one for each project. It is
// limited to private addresses: even stolen, it cannot pretend to be a site of
// the internet.
type CA struct {
	Cert *x509.Certificate
	key  *ecdsa.PrivateKey
	dir  string

	mu     sync.Mutex
	leaves map[string]*tls.Certificate // by address
}

var private = []string{
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10", "169.254.0.0/16", "127.0.0.0/8",
	"fc00::/7", "fe80::/10", "::1/128",
}

// OpenCA reads the one of the project, or makes it.
func OpenCA(dir string) (*CA, error) {
	unlock, err := files.Lock(dir)
	if err != nil {
		return nil, err
	}
	defer unlock()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	text, err := root.ReadFile(caFile)
	if errors.Is(err, fs.ErrNotExist) {
		if text, err = newCA(filepath.Base(dir)); err == nil {
			err = files.Replace(root, caFile, text, 0o600)
		}
	}
	if err != nil {
		return nil, err
	}
	ca, err := parse(text)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", caFile, err)
	}
	ca.dir = dir
	return ca, nil
}

func newCA(project string) ([]byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	t := template("capiops (" + project + ")")
	t.NotAfter = time.Now().AddDate(10, 0, 0)
	t.IsCA, t.MaxPathLenZero = true, true
	t.KeyUsage = x509.KeyUsageCertSign
	t.PermittedDNSDomainsCritical = true
	t.PermittedDNSDomains = []string{"localhost"}
	for _, r := range private {
		_, n, err := net.ParseCIDR(r)
		if err != nil {
			return nil, err
		}
		t.PermittedIPRanges = append(t.PermittedIPRanges, n)
	}
	cert, err := x509.CreateCertificate(rand.Reader, t, t, key.Public(), key)
	if err != nil {
		return nil, err
	}
	private, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}
	return append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: private})...), nil
}

func parse(text []byte) (*CA, error) {
	pair, err := tls.X509KeyPair(text, text)
	if err != nil {
		return nil, err
	}
	key, ok := pair.PrivateKey.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("this is not the key that capiops creates")
	}
	return &CA{Cert: pair.Leaf, key: key, leaves: map[string]*tls.Certificate{}}, nil
}

func template(name string) *x509.Certificate {
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	return &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: name},
		NotBefore: time.Now().Add(-24 * time.Hour), BasicConstraintsValid: true, // the clock of a phone can be a bit behind
	}
}

// Fingerprint is how a browser shows the certificate of an address, for who
// wants to compare it before going on.
func (ca *CA) Fingerprint(ip net.IP) (string, error) {
	c, err := ca.at(ip)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(c.Leaf.Raw)
	return hex.EncodeToString(sum[:]), nil
}

// certificate is for the address that the other side reached, so it is right
// also after this computer gets another one.
func (ca *CA) certificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	host, _, err := net.SplitHostPort(hello.Conn.LocalAddr().String())
	if err != nil {
		return nil, err
	}
	host, _, _ = strings.Cut(host, "%") // fe80::1%wlan0
	ip := net.ParseIP(host)
	if ip == nil {
		return nil, fmt.Errorf("unexpected address: %s", host)
	}
	return ca.at(ip)
}

func (ca *CA) at(ip net.IP) (*tls.Certificate, error) {
	host := ip.String()
	ca.mu.Lock()
	defer ca.mu.Unlock()
	if c := ca.leaves[host]; c != nil && time.Until(c.Leaf.NotAfter) > 24*time.Hour {
		return c, nil
	}
	c, err := ca.leaf(ip)
	if err != nil {
		return nil, err
	}
	ca.leaves[host] = c
	return c, nil
}

// leaf reads the certificate of an address, or makes it. It is kept, so that a
// phone that already accepted it does not have to do it at every start.
func (ca *CA) leaf(ip net.IP) (*tls.Certificate, error) {
	unlock, err := files.Lock(ca.dir)
	if err != nil {
		return nil, err
	}
	defer unlock()
	root, err := os.OpenRoot(ca.dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	name := files.Private + "/cert-" + strings.ReplaceAll(ip.String(), ":", "-") + ".pem"
	if text, err := root.ReadFile(name); err == nil {
		c, err := tls.X509KeyPair(text, text)
		if err == nil && c.Leaf.CheckSignatureFrom(ca.Cert) == nil && len(c.Leaf.DNSNames) == len(namesOf(ip)) && time.Until(c.Leaf.NotAfter) > 7*24*time.Hour {
			return &c, nil
		}
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	t := template("capiops " + ip.String())
	t.NotAfter = time.Now().AddDate(1, 0, 0) // iPhones refuse more than 398 days
	t.KeyUsage = x509.KeyUsageDigitalSignature
	t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	t.IPAddresses, t.DNSNames = []net.IP{ip}, namesOf(ip)
	der, err := x509.CreateCertificate(rand.Reader, t, ca.Cert, key.Public(), ca.key)
	if err != nil {
		return nil, err
	}
	private, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}
	var text []byte
	for _, b := range []*pem.Block{{Type: "CERTIFICATE", Bytes: der}, {Type: "CERTIFICATE", Bytes: ca.Cert.Raw}, {Type: "PRIVATE KEY", Bytes: private}} {
		text = append(text, pem.EncodeToMemory(b)...)
	}
	if err := files.Replace(root, name, text, 0o600); err != nil {
		return nil, err
	}
	c, err := tls.X509KeyPair(text, text)
	return &c, err
}

// namesOf is localhost for the address that only this computer reaches, also by a
// tunnel of SSH.
func namesOf(ip net.IP) []string {
	if ip.IsLoopback() {
		return []string{"localhost"}
	}
	return nil
}
