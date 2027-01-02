package app

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/capikit/capiops/internal/store"
)

// A user has a name that never changes, which is the one of the access, of the
// executions and of the audit. The full name is only how the pages call them, and
// the e-mail is another way to say who they are when they sign in. A name never
// has an @, so one is never taken for the other.

// longestFull is more than what most people have.
const longestFull = 100

// cleanFullName is in one line, and has nothing that is not seen.
func cleanFullName(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > longestFull {
		return "", Wrong("full_name", fmt.Errorf("the full name has at most %d letters", longestFull))
	}
	if strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return "", Wrong("full_name", errors.New("the full name has a letter that nobody can see"))
	}
	return s, nil
}

// cleanEmail only says whether it looks like one. Nobody proves that it is theirs,
// so it opens nothing by itself.
func cleanEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "", nil
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || strings.ContainsAny(s, "\"<> ") {
		return "", Wrong("email", errors.New("this is not an e-mail, like maria@example.com"))
	}
	if len(s) > longestTyped {
		return "", Wrong("email", fmt.Errorf("the e-mail has at most %d letters", longestTyped))
	}
	return s, nil
}

func cleanProfile(u *store.User) (err error) {
	if u.FullName, err = cleanFullName(u.FullName); err == nil {
		u.Email, err = cleanEmail(u.Email)
	}
	return err
}

// profileText is for the audit.
func profileText(u store.User) string {
	s := u.FullName
	if u.Email != "" {
		s += " <" + u.Email + ">"
	}
	return strings.TrimSpace(s)
}

// EditProfile is for the person, and for an admin of everything. Nobody changes the
// one of the owner for them.
func (h *Home) EditProfile(ctx context.Context, by Who, name string, p store.Profile) error {
	if by.Name != name && !by.Owner {
		if !by.Everywhere().Role.Includes(Admin) {
			return denied("only who it is about, or an admin of all projects, changes this")
		}
		if _, err := h.other(ctx, name, "changes this by themself"); err != nil {
			return err
		}
	}
	now, err := h.Store.User(ctx, name)
	if err != nil {
		return err
	}
	next := *now
	if p.FullName != nil {
		next.FullName = *p.FullName
	}
	if p.Email != nil {
		next.Email = *p.Email
	}
	if err := cleanProfile(&next); err != nil {
		return err
	}
	if next.FullName == now.FullName && next.Email == now.Email {
		return nil
	}
	if p.FullName != nil {
		p.FullName = &next.FullName
	}
	if p.Email != nil {
		p.Email = &next.Email
	}
	c := store.Change{Action: "user edit", Target: name, Before: profileText(*now), After: profileText(next)}
	return emailTaken(h.changing(ctx, c, func(ctx context.Context) error { return h.Store.SetProfile(ctx, name, p) }))
}

func emailTaken(err error) error {
	if errors.Is(err, store.ErrEmail) {
		return FieldError{"email", err}
	}
	return err
}

// Username is who somebody says that they are when they sign in, with their name
// or with their e-mail. When no user has the e-mail, it is what was typed.
func (h *Home) Username(ctx context.Context, typed string) (string, error) {
	typed = TypedName(typed)
	if !strings.Contains(typed, "@") || len(typed) > longestTyped {
		return typed, nil
	}
	name, err := h.Store.EmailOf(ctx, typed)
	if errors.Is(err, store.ErrNotFound) {
		return typed, nil
	}
	return name, err
}

// Names is how to call the users that somebody works with: the ones that are in
// one of their projects, or in all. The others stay with the name that is in the
// executions.
func (h *Home) Names(ctx context.Context, by Who) (map[string]string, error) {
	all, err := h.Store.Users(ctx)
	if err != nil {
		return nil, err
	}
	everything := by.Everywhere().Role != ""
	out := map[string]string{}
	for _, u := range all {
		if u.FullName == "" {
			continue
		}
		near := everything || u.Owner || u.Name == by.Name || slices.ContainsFunc(u.Access, func(a store.Access) bool {
			return a.Project == All || by.In(a.Project).Role != ""
		})
		if near {
			out[u.Name] = u.FullName
		}
	}
	return out, nil
}
