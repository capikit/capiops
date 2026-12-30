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
	w := Owner
	if u != nil {
		w = Who{Name: u.Name, Access: u.Access}
	}
	w.ReadOnly, w.Agent = k.ReadOnly, k.Agent
	return w, nil
}

// AddKey gives the caller one more key, that does what they do or only looks.
func (h *Home) AddKey(ctx context.Context, by Who, name string, readOnly bool) (token string, err error) {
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
	return token, h.Store.AddKey(ctx, k, Hash(token))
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
	return h.AddKey(ctx, Owner, firstKey, false)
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
func (h *Home) AddTerminalKey(ctx context.Context, by Who, computer string) (token string, err error) {
	for {
		name, err := h.freeName(ctx, by, "terminal", computer)
		if err != nil {
			return "", err
		}
		if token, err = h.AddKey(ctx, by, name, false); !errors.Is(err, ErrKeyTaken) {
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
