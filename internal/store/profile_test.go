package store

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestEmailIsOfOne(t *testing.T) {
	s := homeAt(t, filepath.Join(t.TempDir(), "home.db"))
	ctx := t.Context()
	add := func(name, email string) error {
		_, err := s.AddUser(ctx, User{Name: name, Email: email}, []byte(name), time.Now().Add(time.Hour))
		return err
	}
	// Many can have none.
	if err := errors.Join(add("ana", "ana@example.com"), add("joao", ""), add("rita", "")); err != nil {
		t.Fatal(err)
	}
	if err := add("maria", "ana@example.com"); !errors.Is(err, ErrEmail) {
		t.Fatal(err)
	}
	if _, err := s.User(ctx, "maria"); !errors.Is(err, ErrNotFound) {
		t.Fatal("half of a user stayed:", err)
	}
	if err := s.SetProfile(ctx, "joao", Profile{Email: new("ana@example.com")}); !errors.Is(err, ErrEmail) {
		t.Fatal(err)
	}
	// Their own again is no problem, and what was not said stays.
	if err := s.SetProfile(ctx, "ana", Profile{FullName: new("Ana Souza"), Email: new("ana@example.com")}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetProfile(ctx, "ana", Profile{FullName: new("Ana S.")}); err != nil {
		t.Fatal(err)
	}
	u, err := s.User(ctx, "ana")
	if err != nil || u.FullName != "Ana S." || u.Email != "ana@example.com" {
		t.Fatalf("%+v %v", u, err)
	}
	if name, err := s.EmailOf(ctx, "ana@example.com"); err != nil || name != "ana" {
		t.Fatal(name, err)
	}
	if _, err := s.EmailOf(ctx, ""); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	// From the company, an e-mail that is taken does not close the door.
	if err := s.SetCompany(ctx, Company{Settings: "{}"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCompanyUser(ctx, User{Name: "bia", FullName: "Bia", Email: "ana@example.com"}, Identity{Provider: "x", Subject: "1", User: "bia", Known: []byte("k"), Settings: "{}"}); err != nil {
		t.Fatal(err)
	}
	if u, err := s.User(ctx, "bia"); err != nil || u.Email != "" || u.FullName != "Bia" {
		t.Fatalf("%+v %v", u, err)
	}
}
