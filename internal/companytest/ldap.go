package companytest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"net"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	ber "github.com/go-asn1-ber/asn1-ber"
	"github.com/go-ldap/ldap/v3"
)

func signRSA(key *rsa.PrivateKey, text []byte) []byte {
	sum := sha256.Sum256(text)
	b, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		panic(err)
	}
	return b
}

// Entry is one of a directory. Password is empty for what does not sign in.
type Entry struct {
	DN, Password string
	Has          map[string][]string
}

// Directory answers the few things that capiops asks.
type Directory struct {
	Address string
	CA      string
	mu      sync.Mutex
	entries []Entry
	// Filters are the ones that came.
	Filters []string
	wrong   int
}

// Reader is the account that can search, with Secret.
const Reader = "cn=reader,dc=example,dc=com"

// NewDirectory listens with TLS from the beginning (ldaps).
func NewDirectory(t testing.TB, entries ...Entry) *Directory {
	t.Helper()
	// Only for its certificate.
	web := httptest.NewUnstartedServer(nil)
	web.StartTLS()
	defer web.Close()
	l, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: web.TLS.Certificates})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	p := Provider{Server: web}
	d := &Directory{Address: "ldaps://" + l.Addr().String(), CA: p.CA()}
	d.Set(entries...)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go d.serve(c)
		}
	}()
	return d
}

func (d *Directory) Set(entries ...Entry) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.entries = append([]Entry{{DN: "dc=example,dc=com"}, {DN: Reader, Password: Secret}}, entries...)
}

func (d *Directory) Asked() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return strings.Join(d.Filters, "\n")
}

// Wrong is how many wrong passwords came.
func (d *Directory) Wrong() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.wrong
}

func (d *Directory) serve(c net.Conn) {
	defer c.Close()
	reader := false
	for {
		in, err := ber.ReadPacket(c)
		if err != nil || len(in.Children) < 2 {
			return
		}
		id, op := in.Children[0].Value.(int64), in.Children[1]
		answer := func(tag ber.Tag, code int64, more ...*ber.Packet) {
			out := ber.Encode(ber.ClassUniversal, ber.TypeConstructed, ber.TagSequence, nil, "")
			out.AppendChild(ber.NewInteger(ber.ClassUniversal, ber.TypePrimitive, ber.TagInteger, id, ""))
			body := ber.Encode(ber.ClassApplication, ber.TypeConstructed, tag, nil, "")
			if more == nil {
				more = []*ber.Packet{ber.NewInteger(ber.ClassUniversal, ber.TypePrimitive, ber.TagEnumerated, code, ""), text(""), text("")}
			}
			for _, m := range more {
				body.AppendChild(m)
			}
			out.AppendChild(body)
			_, _ = c.Write(out.Bytes())
		}
		d.mu.Lock()
		switch op.Tag {
		case ldap.ApplicationBindRequest:
			dn, password := op.Children[1].Data.String(), op.Children[2].Data.String()
			code := int64(ldap.LDAPResultInvalidCredentials)
			if password == "" { // as the real ones: it says yes, to nobody
				code = ldap.LDAPResultSuccess
			}
			for _, e := range d.entries {
				if strings.EqualFold(e.DN, dn) && e.Password != "" && e.Password == password {
					code = ldap.LDAPResultSuccess
				}
			}
			if code != ldap.LDAPResultSuccess {
				d.wrong++
			}
			reader = code == ldap.LDAPResultSuccess && dn == Reader
			answer(ldap.ApplicationBindResponse, code)
		case ldap.ApplicationSearchRequest:
			if !reader {
				answer(ldap.ApplicationSearchResultDone, ldap.LDAPResultInsufficientAccessRights)
				break
			}
			base, scope, most := op.Children[0].Data.String(), op.Children[1].Value.(int64), op.Children[3].Value.(int64)
			filter, _ := ldap.DecompileFilter(op.Children[6])
			d.Filters = append(d.Filters, filter)
			code, n := int64(ldap.LDAPResultNoSuchObject), int64(0)
			for _, e := range d.entries {
				if strings.EqualFold(e.DN, base) {
					code = ldap.LDAPResultSuccess
				}
			}
			for _, e := range d.entries {
				if scope == ldap.ScopeBaseObject && !strings.EqualFold(e.DN, base) || scope != ldap.ScopeBaseObject && !e.is(op.Children[6]) {
					continue
				}
				if n++; most > 0 && n > most {
					code = ldap.LDAPResultSizeLimitExceeded
					break
				}
				all := ber.Encode(ber.ClassUniversal, ber.TypeConstructed, ber.TagSequence, nil, "")
				for name, values := range e.Has {
					one := ber.Encode(ber.ClassUniversal, ber.TypeConstructed, ber.TagSequence, nil, "")
					one.AppendChild(text(name))
					set := ber.Encode(ber.ClassUniversal, ber.TypeConstructed, ber.TagSet, nil, "")
					for _, v := range values {
						set.AppendChild(text(v))
					}
					one.AppendChild(set)
					all.AppendChild(one)
				}
				answer(ldap.ApplicationSearchResultEntry, 0, text(e.DN), all)
			}
			answer(ldap.ApplicationSearchResultDone, code)
		default:
			d.mu.Unlock()
			return
		}
		d.mu.Unlock()
	}
}

func text(s string) *ber.Packet {
	return ber.NewString(ber.ClassUniversal, ber.TypePrimitive, ber.TagOctetString, s, "")
}

// is knows only (a=b) and (|...).
func (e Entry) is(f *ber.Packet) bool {
	switch f.Tag {
	case ldap.FilterOr:
		for _, c := range f.Children {
			if e.is(c) {
				return true
			}
		}
	case ldap.FilterPresent:
		for name := range e.Has {
			if strings.EqualFold(name, f.Data.String()) {
				return true
			}
		}
	case ldap.FilterEqualityMatch:
		for name, values := range e.Has {
			for _, v := range values {
				if strings.EqualFold(name, f.Children[0].Data.String()) && strings.EqualFold(v, f.Children[1].Data.String()) {
					return true
				}
			}
		}
	}
	return false
}
