package secret

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// The smallest and the largest RSA key that is taken.
const (
	leastRSA = 2048
	mostRSA  = 16384
	// mostRounds is how much work the password of a key can ask for. The usual is
	// 16 or 24, and one made on purpose could keep the program busy for years.
	mostRounds = 2048
)

// Key is a private SSH key that is open.
type Key struct {
	Private any // as agent.AddedKey takes it
	Public  ssh.PublicKey
}

// ErrLocked is for a key with a password that nobody gave.
var ErrLocked = errors.New("this key has a password: give it too, in the field password")

var errKeyPassword = errors.New("the password of the key is not right")

// OpenKey reads a private SSH key, with its password when it has one.
func OpenKey(text, password string) (Key, error) {
	var none Key
	block, _ := pem.Decode([]byte(text))
	if block == nil || !strings.HasSuffix(block.Type, "PRIVATE KEY") {
		return none, notPrivate(text, block)
	}
	switch block.Type {
	case "DSA PRIVATE KEY":
		return none, errDSA
	case "ENCRYPTED PRIVATE KEY":
		return none, errors.New("a key with a password in this format (PKCS#8) cannot be read. This changes the file to the usual one: ssh-keygen -p -f FILE")
	}
	if err := checkRounds(block); err != nil {
		return none, err
	}
	private, err := ssh.ParseRawPrivateKey([]byte(text))
	var locked *ssh.PassphraseMissingError
	if errors.As(err, &locked) {
		if password == "" {
			return none, ErrLocked
		}
		private, err = ssh.ParseRawPrivateKeyWithPassphrase([]byte(text), []byte(password))
		if err != nil { // what the library says could have a piece of the key
			return none, errKeyPassword
		}
	} else if err == nil && password != "" {
		return none, errors.New("this key has no password, and one was given")
	}
	if err != nil {
		return none, errors.New("this is not a private SSH key that can be used: it is damaged, or of a type that is not known. Use one of ssh-keygen: ed25519, ecdsa or rsa")
	}
	switch k := private.(type) {
	case *ed25519.PrivateKey, ed25519.PrivateKey, *ecdsa.PrivateKey:
	case *rsa.PrivateKey:
		if err := checkRSA(k); err != nil {
			return none, err
		}
	default:
		if strings.Contains(fmt.Sprintf("%T", private), "dsa.") {
			return none, errDSA
		}
		return none, errors.New("this type of key is not known. Use ed25519, ecdsa or rsa")
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		return none, errors.New("this key cannot be used for SSH. Use ed25519, ecdsa or rsa")
	}
	return Key{Private: private, Public: signer.PublicKey()}, nil
}

var errDSA = errors.New("this is a DSA key, which is not safe anymore and the servers refuse. Make another: capiops can generate one")

func checkRSA(k *rsa.PrivateKey) error {
	switch bits := k.N.BitLen(); {
	case bits < leastRSA:
		return fmt.Errorf("this RSA key has %d bits, which is not safe anymore: it needs at least %d. Make another: capiops can generate one", bits, leastRSA)
	case bits > mostRSA:
		return fmt.Errorf("this RSA key has %d bits, and the most is %d", bits, mostRSA)
	}
	if err := k.Validate(); err != nil {
		return errors.New("this RSA key is damaged")
	}
	return nil
}

// notPrivate says what was pasted in the place of a private key.
func notPrivate(text string, block *pem.Block) error {
	text = strings.TrimSpace(text)
	_, _, _, _, err := ssh.ParseAuthorizedKey([]byte(text))
	switch {
	case err == nil, block != nil && strings.HasSuffix(block.Type, "PUBLIC KEY"), strings.HasPrefix(text, "---- BEGIN SSH2 PUBLIC KEY"):
		return errors.New("this is the public key. The private one is in the file with the same name, without .pub, and starts with -----BEGIN")
	case strings.HasPrefix(text, "PuTTY-User-Key-File"):
		return errors.New("this is a .ppk file. Export the key in the format of OpenSSH, in the program that made it, and use that one")
	}
	return errors.New("this is not a private SSH key: give the whole file, from the line -----BEGIN to the line -----END")
}

// checkRounds looks at the header of a key of OpenSSH, before its password is
// tried.
func checkRounds(block *pem.Block) error {
	const magic = "openssh-key-v1\x00"
	if block.Type != "OPENSSH PRIVATE KEY" || !bytes.HasPrefix(block.Bytes, []byte(magic)) {
		return nil // who reads it says what is wrong
	}
	var head struct {
		Cipher, KDF, Options string
		Rest                 []byte `ssh:"rest"`
	}
	var options struct {
		Salt   string
		Rounds uint32
	}
	if ssh.Unmarshal(block.Bytes[len(magic):], &head) != nil || head.KDF != "bcrypt" {
		return nil
	}
	if ssh.Unmarshal([]byte(head.Options), &options) == nil && options.Rounds > mostRounds {
		return fmt.Errorf("the password of this key asks for %d rounds of work, and the most is %d", options.Rounds, mostRounds)
	}
	return nil
}

// sshKey completes the content of an SSH key.
func (c *Content) sshKey() error {
	text := strings.ReplaceAll(c.Secret[PrivateKey], "\r\n", "\n")
	text = strings.TrimSpace(text) + "\n" // ssh does not take one without its last line
	k, err := OpenKey(text, c.Secret[Password])
	if err != nil {
		return err
	}
	c.Secret[PrivateKey] = text
	c.Public[PublicKey] = strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k.Public)))
	c.Public[Fingerprint] = ssh.FingerprintSHA256(k.Public)
	return nil
}

// NewKey makes one, that nobody has seen.
func NewKey() (string, error) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", err
	}
	block, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(block)), nil
}

// NewPassword makes one, with 130 bits.
func NewPassword() string { return rand.Text() }

// IsPrivateKey says whether a text has one inside, of any kind.
func IsPrivateKey(text string) bool {
	return strings.Contains(text, "PRIVATE KEY-----") || strings.Contains(text, "PuTTY-User-Key-File")
}

// certificate checks one with its key, and reads until when it is good.
func (c *Content) certificate() error {
	for _, part := range []map[string]string{c.Public, c.Secret} {
		for name, text := range part {
			part[name] = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n")) + "\n"
		}
	}
	all, err := certificates(c.Public[string(Certificate)])
	if err != nil {
		return fmt.Errorf("the certificate: %w", err)
	}
	if c.Public[Chain] != "" {
		if _, err := certificates(c.Public[Chain]); err != nil {
			return fmt.Errorf("the chain: %w", err)
		}
	}
	key := c.Secret[PrivateKey]
	block, _ := pem.Decode([]byte(key))
	switch {
	case block == nil || !strings.HasSuffix(block.Type, "PRIVATE KEY"):
		return errors.New("the private key of the certificate is not in PEM: it starts with -----BEGIN PRIVATE KEY-----, or RSA or EC in the middle") // private-check: ignore
	case block.Type == "ENCRYPTED PRIVATE KEY" || block.Headers["Proc-Type"] != "":
		return errors.New("the private key of the certificate has a password. Save it without one: the vault encrypts it already")
	}
	pair, err := tls.X509KeyPair([]byte(c.Public[string(Certificate)]), []byte(key))
	if err != nil {
		return errors.New("the private key is not the one of this certificate, or it is damaged")
	}
	if k, ok := pair.PrivateKey.(*rsa.PrivateKey); ok {
		if err := checkRSA(k); err != nil {
			return err
		}
	}
	c.Expires = &all[0].NotAfter
	return nil
}

func certificates(text string) (out []*x509.Certificate, err error) {
	rest := []byte(text)
	for {
		var block *pem.Block
		if block, rest = pem.Decode(rest); block == nil {
			break
		}
		if block.Type != "CERTIFICATE" { // it can be a key, and this part is not secret
			return nil, fmt.Errorf("only certificates go here, and this has a %s", strings.ToLower(block.Type))
		}
		one, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, errors.New("it is damaged")
		}
		out = append(out, one)
	}
	if len(out) == 0 || IsPrivateKey(text) {
		return nil, errors.New("it is not in PEM: it starts with -----BEGIN CERTIFICATE-----")
	}
	return out, nil
}

// Soon is how long before its end a secret asks for attention.
const Soon = 30 * 24 * time.Hour

// Ends says how one with an end is, in a few words, and nothing when it is far.
func Ends(at *time.Time, now time.Time) string {
	if at == nil || at.Sub(now) > Soon {
		return ""
	}
	day := at.Local().Format("2006-01-02")
	if !at.After(now) {
		return "expired on " + day
	}
	return "expires on " + day
}
