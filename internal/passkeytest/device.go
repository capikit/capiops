// Package passkeytest is a device with passkeys, for the tests: it answers as a
// phone does through the browser.
package passkeytest

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"
)

// Device has one passkey.
type Device struct {
	T *testing.T
	// Origin is the address of the page, as the browser sees it, and Domain the
	// name that the passkey is of.
	Origin, Domain string
	// Count is how many times it signed, and Seen whether it asked for the finger.
	Count uint32
	Seen  bool

	id, handle []byte
	key        *ecdsa.PrivateKey
}

func New(t *testing.T, origin, domain string) *Device {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	d := &Device{T: t, Origin: origin, Domain: domain, Seen: true, id: make([]byte, 16), key: key}
	_, _ = rand.Read(d.id)
	return d
}

var b64 = base64.RawURLEncoding

func (d *Device) client(kind, challenge string) []byte {
	b, _ := json.Marshal(map[string]any{"type": kind, "challenge": challenge, "origin": d.Origin, "crossOrigin": false})
	return b
}

func (d *Device) data(flags byte) []byte {
	of := sha256.Sum256([]byte(d.Domain))
	if flags |= 1; d.Seen {
		flags |= 4
	}
	d.Count++
	return binary.BigEndian.AppendUint32(append(of[:], flags), d.Count)
}

// options reads what the server sends, whole or only publicKey.
func (d *Device) options(in any) (challenge string, user []byte) {
	d.T.Helper()
	var o struct {
		PublicKey struct {
			Challenge string
			User      struct{ ID string }
		}
	}
	b, err := json.Marshal(in)
	if err == nil {
		err = json.Unmarshal(b, &o)
	}
	if err != nil || o.PublicKey.Challenge == "" {
		d.T.Fatalf("%s: %v", b, err)
	}
	user, _ = b64.DecodeString(o.PublicKey.User.ID)
	return o.PublicKey.Challenge, user
}

// Make answers for a new passkey.
func (d *Device) Make(options any) json.RawMessage {
	d.T.Helper()
	challenge, user := d.options(options)
	d.handle = user
	point, err := d.key.PublicKey.Bytes()
	if err != nil {
		d.T.Fatal(err)
	}
	data := append(d.data(0x40), make([]byte, 16)...) // of no known maker
	data = append(binary.BigEndian.AppendUint16(data, uint16(len(d.id))), d.id...)
	data = append(data, 0xa5, 1, 2, 3, 0x26, 0x20, 1, 0x21, 0x58, 32)
	data = append(append(data, point[1:33]...), 0x22, 0x58, 32)
	data = append(data, point[33:]...)
	var all bytes.Buffer
	all.WriteString("\xa3\x63fmt\x64none\x67attStmt\xa0\x68authData\x58")
	all.WriteByte(byte(len(data)))
	all.Write(data)
	return d.answer(map[string]string{"clientDataJSON": b64.EncodeToString(d.client("webauthn.create", challenge)), "attestationObject": b64.EncodeToString(all.Bytes())})
}

// Sign answers to sign in.
func (d *Device) Sign(options any) json.RawMessage {
	d.T.Helper()
	challenge, _ := d.options(options)
	data, client := d.data(0), d.client("webauthn.get", challenge)
	hash := sha256.Sum256(client)
	what := sha256.Sum256(append(bytes.Clone(data), hash[:]...))
	sign, err := ecdsa.SignASN1(rand.Reader, d.key, what[:])
	if err != nil {
		d.T.Fatal(err)
	}
	return d.answer(map[string]string{"clientDataJSON": b64.EncodeToString(client), "authenticatorData": b64.EncodeToString(data), "signature": b64.EncodeToString(sign), "userHandle": b64.EncodeToString(d.handle)})
}

func (d *Device) answer(response map[string]string) json.RawMessage {
	id := b64.EncodeToString(d.id)
	b, _ := json.Marshal(map[string]any{"id": id, "rawId": id, "type": "public-key", "response": response, "clientExtensionResults": map[string]any{}})
	return b
}
