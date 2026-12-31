package secret

import (
	"crypto/dsa" //nolint:staticcheck // it is what is refused
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func pemOf(t *testing.T, kind string, der []byte, err error) string {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}))
}

func openSSH(t *testing.T, key any, password string) string {
	t.Helper()
	var (
		b   *pem.Block
		err error
	)
	if password == "" {
		b, err = ssh.MarshalPrivateKey(key, "")
	} else {
		b, err = ssh.MarshalPrivateKeyWithPassphrase(key, "", []byte(password))
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(b))
}

func TestSSHKey(t *testing.T) {
	_, ed, _ := ed25519.GenerateKey(rand.Reader)
	ec, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	big2, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GODEBUG", "rsa1024min=0")
	small, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	ecDER, ecErr := x509.MarshalECPrivateKey(ec)
	pk8, pk8Err := x509.MarshalPKCS8PrivateKey(ed)
	signer, _ := ssh.NewSignerFromKey(ed)
	public := string(ssh.MarshalAuthorizedKey(signer.PublicKey()))

	for name, one := range map[string]struct{ key, password string }{
		"openssh":               {openSSH(t, ed, ""), ""},
		"openssh, password":     {openSSH(t, ed, "a password"), "a password"},
		"openssh, of windows":   {strings.ReplaceAll(openSSH(t, ed, ""), "\n", "\r\n"), ""},
		"without the last line": {strings.TrimSpace(openSSH(t, ed, "")), ""},
		"ecdsa in PEM":          {pemOf(t, "EC PRIVATE KEY", ecDER, ecErr), ""},
		"rsa in PEM":            {pemOf(t, "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(big2), nil), ""},
		"PKCS8":                 {pemOf(t, "PRIVATE KEY", pk8, pk8Err), ""},
	} {
		c, err := Check(SSHKey, map[string]string{PrivateKey: one.key, Password: one.password, User: "deploy"})
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !strings.HasPrefix(c.Public[Fingerprint], "SHA256:") || c.Public[PublicKey] == "" || c.Public[User] != "deploy" || !strings.HasSuffix(c.Secret[PrivateKey], "-----\n") {
			t.Errorf("%s: %v", name, c.Public)
		}
		if _, there := c.Public[PrivateKey]; there {
			t.Errorf("%s: the private key is with what can be shown", name)
		}
	}

	old := dsa.PrivateKey{}
	old.P, old.Q, old.G, old.Y, old.X = big.NewInt(23), big.NewInt(11), big.NewInt(4), big.NewInt(8), big.NewInt(7)
	oldDER, oldErr := asn1.Marshal([]*big.Int{big.NewInt(0), old.P, old.Q, old.G, old.Y, old.X})
	for name, one := range map[string]struct{ key, password, want string }{
		"public":           {public, "", "this is the public key"},
		"public in PEM":    {pemOf(t, "PUBLIC KEY", []byte("x"), nil), "", "this is the public key"},
		"no password":      {openSSH(t, ed, "a password"), "", "this key has a password"},
		"wrong password":   {openSSH(t, ed, "a password"), "another", "password of the key is not right"},
		"useless password": {openSSH(t, ed, ""), "a password", "has no password"},
		"small":            {pemOf(t, "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(small), nil), "", "1024 bits"},
		"dsa":              {pemOf(t, "DSA PRIVATE KEY", oldDER, oldErr), "", "DSA"},
		"another program":  {"PuTTY-User-Key-File-3: ssh-ed25519\n", "", ".ppk"},
		"anything":         {"hello", "", "whole file"},
		"damaged":          {strings.Replace(openSSH(t, ed, ""), "b3Bl", "AAAA", 1), "", "damaged"},
		"too much work":    {rounds(t, openSSH(t, ed, "a password")), "a password", "rounds"},
	} {
		_, err := Check(SSHKey, map[string]string{PrivateKey: one.key, Password: one.password})
		if err == nil || !strings.Contains(err.Error(), one.want) {
			t.Errorf("%s: %v, and not %q", name, err, one.want)
		}
		if err != nil && one.password != "" && strings.Contains(err.Error(), one.password) {
			t.Errorf("%s: the error has the password", name)
		}
	}

	made, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	if c, err := Check(SSHKey, map[string]string{PrivateKey: made}); err != nil || !strings.HasPrefix(c.Public[PublicKey], "ssh-ed25519 ") {
		t.Errorf("the one that is generated: %v, %v", c.Public, err)
	}
}

// rounds writes a key whose password asks for the work of years.
func rounds(t *testing.T, key string) string {
	t.Helper()
	b, _ := pem.Decode([]byte(key))
	at := strings.Index(string(b.Bytes), "bcrypt") + len("bcrypt") + 4 + 4 + 16
	copy(b.Bytes[at:], []byte{0xff, 0xff, 0xff, 0xff})
	return string(pem.EncodeToMemory(b))
}

func certificateOf(t *testing.T, key *ecdsa.PrivateKey, until time.Time) string {
	t.Helper()
	one := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "example.com"}, NotBefore: time.Unix(0, 0), NotAfter: until}
	der, err := x509.CreateCertificate(rand.Reader, one, one, key.Public(), key)
	return pemOf(t, "CERTIFICATE", der, err)
}

func TestCertificate(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, err := x509.MarshalECPrivateKey(key)
	private := pemOf(t, "EC PRIVATE KEY", der, err)
	until := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	good := certificateOf(t, key, until)

	c, err := Check(Certificate, map[string]string{"certificate": good, PrivateKey: private, Chain: certificateOf(t, other, until)})
	if err != nil {
		t.Fatal(err)
	}
	if c.Expires == nil || !c.Expires.Equal(until) || c.Secret[PrivateKey] == "" || c.Public[PrivateKey] != "" {
		t.Errorf("%v %v", c.Expires, c.Public)
	}
	for name, one := range map[string]struct {
		all  map[string]string
		want string
	}{
		"another key":           {map[string]string{"certificate": certificateOf(t, other, until), PrivateKey: private}, "not the one of this certificate"},
		"a key in what is seen": {map[string]string{"certificate": good + private, PrivateKey: private}, "only certificates go here"},
		"a key in the chain":    {map[string]string{"certificate": good, Chain: private, PrivateKey: private}, "only certificates go here"},
		"no key":                {map[string]string{"certificate": good}, "needs the field private_key"},
		"not one":               {map[string]string{"certificate": "x", PrivateKey: private}, "not in PEM"},
	} {
		if _, err := Check(Certificate, one.all); err == nil || !strings.Contains(err.Error(), one.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCheck(t *testing.T) {
	for name, one := range map[string]struct {
		kind Kind
		all  map[string]string
		want string
	}{
		"kind":         {"other", nil, "unknown kind"},
		"empty":        {Text, map[string]string{Value: ""}, "empty"},
		"huge":         {Text, map[string]string{Value: strings.Repeat("x", Most+1)}, "too big"},
		"field":        {Login, map[string]string{User: "a", Password: "b", "x": "c"}, `no field "x"`},
		"made":         {SSHKey, map[string]string{PublicKey: "x"}, `no field "public_key"`},
		"no user":      {Login, map[string]string{Password: "b"}, "needs the field user"},
		"strange user": {Login, map[string]string{User: "a\x1b[2J", Password: "b"}, "one short line"},
		"strange name": {Fields, map[string]string{"a.b\n": "x"}, "lowercase letters"},
		"none":         {Fields, nil, "from 1 to"},
	} {
		if _, err := Check(one.kind, one.all); err == nil || !strings.Contains(err.Error(), one.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestRefer(t *testing.T) {
	key := About{Name: "production", Kind: SSHKey, Public: map[string]string{User: "deploy", PublicKey: "ssh-ed25519 A", Fingerprint: "SHA256:x"}, Has: []string{PrivateKey}}
	open := key
	open.Tasks = true
	for _, one := range []struct {
		about       About
		field, want string // want is the field, or a part of the error
		bad         bool
	}{
		{About{Name: "a", Kind: Text, Has: []string{Value}}, "", Value, false},
		{About{Name: "a", Kind: Text, Has: []string{Value}}, "user", `no field "user". It has: ${{ vault.a }}`, true},
		{About{Name: "a", Kind: Login, Public: map[string]string{User: "x"}, Has: []string{Password}}, "", "${{ vault.a.user }}, ${{ vault.a.password }}", true},
		{About{Name: "a", Kind: Login, Public: map[string]string{User: "x"}, Has: []string{Password}}, Password, Password, false},
		{About{Name: "a", Kind: Fields, Has: []string{Value, "b"}}, "", "more than one field", true},
		{key, PublicKey, PublicKey, false},
		{key, PrivateKey, "not for tasks", true},
		{open, PrivateKey, PrivateKey, false},
	} {
		got, err := one.about.Refer(one.field)
		if (err != nil) != one.bad || !one.bad && got != one.want || one.bad && !strings.Contains(err.Error(), one.want) {
			t.Errorf("%s.%s: %q, %v", one.about.Name, one.field, got, err)
		}
	}
}
