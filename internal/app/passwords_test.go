package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestPassword(t *testing.T) {
	const password = "correct horse battery"
	one, two := encodeHash(password, make([]byte, saltSize)), encodeHash(password, []byte("another salt 123"))
	if one == two || !strings.HasPrefix(one, "$argon2id$v=19$m=19456,t=2,p=1$") || strings.Contains(one, password) {
		t.Error(one, two)
	}
	if !isPassword(one, password) || !isPassword(two, password) || isPassword(one, password+" ") || isPassword(one, "") {
		t.Error("the password is not checked well")
	}
	// What is not a whole hash is of no password.
	for _, bad := range []string{"", "x", "$argon2id$v=19$m=19456,t=2,p=1$$", "$argon2id$v=19$m=19456,t=0,p=1$YWFhYWFhYWE$YWFhYWFhYWFhYWFhYWFhYQ", "$argon2id$v=19$m=99999999,t=2,p=1$YWFhYWFhYWE$YWFhYWFhYWFhYWFhYWFhYQ", noPassword} {
		if isPassword(bad, "") || isPassword(bad, password) {
			t.Error(bad)
		}
	}
	for name, bad := range map[string]string{"short": "123456789", "long": strings.Repeat("x", 257), "administrator": "Administrator"} {
		var e FieldError
		if err := checkNewPassword(name, bad); !errors.As(err, &e) || e.Field != "password" {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := checkNewPassword("ana", "çççççççççç"); err != nil {
		t.Error(err)
	}
}

func TestCode(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		c := NewCode()
		if len(c) != 19 || seen[c] || strings.ContainsAny(c, "01OILU") || strings.Count(c, "-") != 3 {
			t.Fatal(c)
		}
		seen[c] = true
	}
	if string(hashCode("abcd-EFGH")) != string(hashCode(" ABCD efgh\n")) || string(hashCode("ABCD")) == string(hashCode("ABCE")) {
		t.Error("a code does not depend on how it is typed")
	}
}

// Only some hashes are made at once, and nobody waits forever.
func TestBusy(t *testing.T) {
	before := turnToHash
	turnToHash = 20 * time.Millisecond
	t.Cleanup(func() { turnToHash = before })
	h := &Home{hashes: make(chan struct{}, mostHashing)}
	for range mostHashing {
		h.hashes <- struct{}{}
	}
	if _, err := h.hashOf(t.Context(), "x"); !errors.Is(err, ErrBusy) {
		t.Error(err)
	}
	gone, stop := context.WithCancel(t.Context())
	stop()
	if _, err := h.isPassword(gone, "", "x"); err == nil {
		t.Error("who left still has a turn")
	}
	<-h.hashes
	if _, err := h.hashOf(t.Context(), "x"); err != nil {
		t.Error(err)
	}
}
