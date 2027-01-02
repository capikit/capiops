package app

import (
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/store"
)

func TestCleanProfile(t *testing.T) {
	u := store.User{FullName: "  José   da Silva ", Email: " Ze@Example.com "}
	if err := cleanProfile(&u); err != nil || u.FullName != "José da Silva" || u.Email != "ze@example.com" {
		t.Fatalf("%+v %v", u, err)
	}
	if err := cleanProfile(&store.User{}); err != nil {
		t.Fatal(err)
	}
	for field, all := range map[string][]string{
		"full_name": {strings.Repeat("a", 101), "Ana\u202eSouza", "Ana\u200bSouza"},
		"email":     {"ana", "ana@", "@example.com", "a na@example.com", "Ana <ana@example.com>", "<ana@example.com>", strings.Repeat("a", 100) + "@example.com"},
	} {
		for _, bad := range all {
			u := store.User{FullName: bad}
			if field == "email" {
				u = store.User{Email: bad}
			}
			var e FieldError
			if err := cleanProfile(&u); !errors.As(err, &e) || e.Field != field {
				t.Errorf("%q: %v", bad, err)
			}
		}
	}
}

func TestWhoEditsAProfile(t *testing.T) {
	c := newPassCase(t)
	ctx := t.Context()
	in := func(project, role string) []store.Access { return []store.Access{{Project: project, Role: role}} }
	for _, u := range []store.User{{Name: "boss", Access: in(All, "admin")}, {Name: "maria", FullName: "Maria Silva", Email: "maria@example.com", Access: in(All, "viewer")}} {
		if _, err := c.h.AddUser(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	who := func(name string) Who {
		u, err := c.h.Store.User(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		return whoIs(*u)
	}
	edit := func(by Who, name, full string) bool {
		return c.h.EditProfile(ctx, by, name, store.Profile{FullName: &full}) == nil
	}
	for _, x := range []struct {
		by   Who
		name string
		can  bool
	}{{who("maria"), "maria", true}, {who("maria"), "boss", false}, {who("boss"), "maria", true}, {who("boss"), "ana", false}, {who("ana"), "ana", true}, {who("ana"), "maria", true}, {Owner, "ana", true}, {Owner, "nobody", false}} {
		if can := edit(x.by, x.name, "Somebody"); can != x.can {
			t.Errorf("%s edits %s: %v", x.by.Name, x.name, can)
		}
	}
	// What was not said stays.
	if u, err := c.h.Store.User(ctx, "maria"); err != nil || u.Email != "maria@example.com" {
		t.Errorf("%+v %v", u, err)
	}
	var e FieldError
	if err := c.h.EditProfile(ctx, who("boss"), "boss", store.Profile{Email: new("MARIA@example.com")}); !errors.As(err, &e) || e.Field != "email" || ErrorOf(err).Code != "exists" {
		t.Error(err)
	}
}

// Who is in one project does not know who is in the others.
func TestNamesAreOfWhoIsNear(t *testing.T) {
	h, _ := newHome(t)
	ctx := t.Context()
	for name, project := range map[string]string{"ana": "shop", "bia": "shop", "caio": "bank", "davi": All} {
		u := store.User{Name: name, FullName: "Full " + name, Access: []store.Access{{Project: project, Role: "viewer"}}}
		if _, err := h.Store.AddUser(ctx, u, []byte(name), time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	near := func(project string) map[string]string {
		out, err := h.Names(ctx, Who{Name: "ana", Access: []store.Access{{Project: project, Role: "viewer"}}})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if got := near("shop"); !maps.Equal(got, map[string]string{"ana": "Full ana", "bia": "Full bia", "davi": "Full davi"}) {
		t.Error(got)
	}
	if got := near(All); len(got) != 4 {
		t.Error(got)
	}
}

// An e-mail is not proved, so who wrote the one of another person does not keep
// them out.
func TestEmailDoesNotCloseTheDirectory(t *testing.T) {
	c, _ := newLDAPCase(t)
	ctx := t.Context()
	if err := c.h.EditProfile(ctx, Owner, "ana", store.Profile{Email: new("rita@example.com")}); err != nil {
		t.Fatal(err)
	}
	if who, _, _, err := c.h.SignIn(ctx, "rita@example.com", "password of rita", ""); err != nil || who != "rita" {
		t.Error(who, err)
	}
	if _, _, _, err := c.h.SignIn(ctx, "rita@example.com", "of nobody", ""); !errors.Is(err, ErrSignIn) {
		t.Error(err)
	}
	// The directory says how they are called, and then the e-mail is good here too,
	// also when the directory itself only looks for the names.
	for _, typed := range []string{"maria", "maria@example.com"} {
		if who, _, _, err := c.h.SignIn(ctx, typed, "password of maria", ""); err != nil || who != "maria" {
			t.Error(typed, who, err)
		}
	}
	if u, err := c.h.Store.User(ctx, "maria"); err != nil || u.FullName != "Maria Silva" || u.Email != "maria@example.com" {
		t.Errorf("%+v %v", u, err)
	}
}
