package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
)

// KeyPrefix says where a key is from. The others of the family have cbx_ and
// cfl_.
const KeyPrefix = "cops_"

// firstKey is the name of the key that goes in the link of a user.
const firstKey = "link"

const ownerLink = "server link"

// ErrKeyTaken is for the name of a key that exists.
var ErrKeyTaken = errors.New("there is already a key with this name")

func NewToken() string { return KeyPrefix + rand.Text() }

// Hash is what is kept of a token. It is random and long, so its hash needs no
// salt and can be searched.
func Hash(token string) []byte { h := sha256.Sum256([]byte(token)); return h[:] }

func newKey(user, name string, readOnly bool) (token string, k store.Key) {
	token = NewToken()
	return token, store.Key{User: user, Name: name, Prefix: token[:len(KeyPrefix)+4], ReadOnly: readOnly}
}

// WhoHas is who has the key with this hash.
func (h *Home) WhoHas(ctx context.Context, hash []byte) (Who, error) {
	k, u, err := h.Store.KeyByHash(ctx, hash)
	if err != nil {
		return Who{}, err
	}
	if h.out.has(outKey(k.ID)) || u != nil && h.out.has(outUser(u.Name)) {
		return Who{}, store.ErrNotFound
	}
	w := Owner
	if u != nil {
		w = Who{Name: u.Name, Access: u.Access}
	}
	w.ReadOnly, w.Agent = k.ReadOnly, k.Agent
	return w, nil
}

// AddKey gives the caller one more key, that does what they do or only looks.
func (h *Home) AddKey(ctx context.Context, by Who, name string, readOnly bool) (token string, err error) {
	return h.addKey(ctx, by, name, readOnly, store.Change{Action: "key create"})
}

func (h *Home) addKey(ctx context.Context, by Who, name string, readOnly bool, c store.Change) (token string, err error) {
	if err := project.CheckVar(name); err != nil {
		return "", Invalid(fmt.Errorf("the name of a key: %w", err))
	}
	have, err := h.Store.Keys(ctx, by.Name)
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(have, func(k store.Key) bool { return k.Name == name }) {
		return "", ErrKeyTaken
	}
	token, k := newKey(by.Name, name, readOnly)
	if c.Action != ownerLink { // that is always the same one
		c.Target = name
	}
	c.Detail = strings.TrimPrefix(c.Detail+", "+aboutKey(k), ", ")
	err = h.changing(ctx, c, func(ctx context.Context) error { return h.Store.AddKey(ctx, k, Hash(token)) })
	if err != nil {
		return "", err
	}
	return token, nil
}

// aboutKey is only what the list of keys shows.
func aboutKey(k store.Key) string {
	about := "starts with " + k.Prefix
	if k.ReadOnly {
		about += ", read-only"
	}
	return about
}

// DeleteKey ends one of the caller, by its id.
func (h *Home) DeleteKey(ctx context.Context, by Who, id int64) error {
	have, err := h.Store.Keys(ctx, by.Name)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(have, func(k store.Key) bool { return k.ID == id })
	if i < 0 {
		return store.ErrNotFound
	}
	c := store.Change{Action: "key delete", Target: have[i].Name, Detail: aboutKey(have[i])}
	return h.takingBack(ctx, c, outKey(id), func(ctx context.Context) error { return h.Store.DeleteKey(ctx, by.Name, id) })
}

// OwnerLink gives the owner of a server another key to come in, and the one
// before it stops working.
func (h *Home) OwnerLink(ctx context.Context) (token string, err error) {
	have, err := h.Store.Keys(ctx, "")
	if err != nil {
		return "", err
	}
	for _, k := range have {
		if k.Name == firstKey {
			if err := h.Store.DeleteKey(ctx, "", k.ID); err != nil {
				return "", err
			}
		}
	}
	return h.addKey(ctx, Owner, firstKey, false, store.Change{Action: ownerLink})
}

const (
	stay    = 30 * 24 * time.Hour
	stayNow = 7 * 24 * time.Hour
)

// SignIn opens a session for a browser, with the hash of a key that is good. It
// ends before when the key is taken back.
func (h *Home) SignIn(ctx context.Context, key []byte, long bool) (session string, until time.Time, err error) {
	until = time.Now().Add(stayNow)
	if long {
		until = time.Now().Add(stay)
	}
	session = rand.Text()
	return session, until, h.Store.AddSession(ctx, Hash(session), key, until)
}

var notInKey = regexp.MustCompile(`[^a-z0-9_]+`)

// AddTerminalKey is AddKey for a terminal that came in through the browser. The
// computer says its name, so it never takes the place of another key.
func (h *Home) AddTerminalKey(ctx context.Context, by Who, computer, address string) (token string, err error) {
	c := store.Change{Action: "terminal allow", Detail: fmt.Sprintf("it says that it is %q, at %s", computer, address)}
	for {
		name, err := h.freeName(ctx, by, "terminal", computer)
		if err != nil {
			return "", err
		}
		if token, err = h.addKey(ctx, by, name, false, c); !errors.Is(err, ErrKeyTaken) {
			return token, err
		}
	}
}

// freeName is one that no key of the caller has, made of what somebody else says.
func (h *Home) freeName(ctx context.Context, by Who, kind, said string) (string, error) {
	have, err := h.Store.Keys(ctx, by.Name)
	if err != nil {
		return "", err
	}
	name := kind + "_" + strings.Trim(notInKey.ReplaceAllString(strings.ToLower(said), "_"), "_")
	name = strings.TrimRight(name[:min(len(name), 40)], "_")
	for n := 1; ; n++ {
		one := name
		if n > 1 {
			one = fmt.Sprintf("%s_%d", name, n)
		}
		if !slices.ContainsFunc(have, func(k store.Key) bool { return k.Name == one }) {
			return one, nil
		}
	}
}
