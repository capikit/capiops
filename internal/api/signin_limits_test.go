package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// What a page says of its address is kept while somebody is away to sign in, so it
// cannot be as long as they want.
func TestLongOrigin(t *testing.T) {
	ask := func(host string) error {
		r := httptest.NewRequest(http.MethodPost, "https://"+host+"/api/v1/auth/company/begin", nil)
		r.Header.Set("Origin", "https://"+host)
		r.Header.Set("X-Requested-With", "capiops")
		return forPassword(r)
	}
	if err := ask("ops.example.com:7070"); err != nil {
		t.Error(err)
	}
	if err := ask(strings.Repeat("a", 400) + ".example.com"); err == nil {
		t.Error("it was taken")
	}
}

// Behind a proxy everybody has the same address: who asks one way in a lot closes
// neither the others nor the passwords.
func TestEachWayInHasItsLimit(t *testing.T) {
	s := &server{signs: newSigns()}
	at := func(path string) *http.Request {
		return httptest.NewRequest(http.MethodPost, "https://ops.example.com"+root+path, nil)
	}
	n := 0
	for s.mayBegin(at("/auth/passkey/begin")) {
		n++
	}
	if n < 100 || n > 110 {
		t.Error(n)
	}
	if !s.mayBegin(at("/auth/company/begin")) || !s.signs.allow(at("/auth/login"), "ana", false) {
		t.Error("another way in was closed")
	}
}
