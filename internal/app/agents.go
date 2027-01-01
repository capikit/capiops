package app

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/store"
)

// An AI agent comes in to a server through the browser, as a terminal does, but
// its key ends soon: with it comes another secret that renews both.

const (
	AgentTime   = time.Hour
	agentUnused = 30 * 24 * time.Hour
	// renewPrefix is of what renews a key, and never opens anything.
	renewPrefix = "cir_"
)

// ErrAgent is for one that has to ask the person again.
var ErrAgent = errors.New("this agent has to come in again")

// AgentKeys are what an agent takes.
type AgentKeys struct{ Key, Renew string }

// MostOfAgents is the most that an agent can do in this server, and empty if
// none comes in.
func (h *Home) MostOfAgents() (Role, error) {
	conf, err := config.Load(config.Home, h.Conf)
	if err != nil {
		return "", err
	}
	if most := conf.GetString(config.Agents); most != config.Off {
		return Role(most), nil
	}
	return "", nil
}

func renewal(grant string) (token string) {
	return renewPrefix + grant + "." + rand.Text() + rand.Text()
}

func agentKey(user, name string, readOnly bool) (token string, k store.Key) {
	token, k = newKey(user, name, readOnly)
	ends := time.Now().Add(AgentTime)
	k.Agent, k.Expires = true, &ends
	return token, k
}

// LetAgentIn gives an agent a key that does what the person does, or only looks.
func (h *Home) LetAgentIn(ctx context.Context, by Who, grant string, a store.Agent, readOnly bool) (AgentKeys, error) {
	name, err := h.freeName(ctx, by, "agent", a.Name)
	if err != nil {
		return AgentKeys{}, err
	}
	token, k := agentKey(by.Name, name, readOnly || by.ReadOnly)
	renew := renewal(grant)
	return AgentKeys{token, renew}, h.Store.AddGrant(ctx, store.Grant{ID: grant, Client: a.ID, RefreshHash: Hash(renew), Expires: time.Now().Add(agentUnused)}, k, Hash(token))
}

// RenewAgent changes both secrets. An old one that comes back was stolen, or
// the new one was, and nobody can know which: all of it ends.
func (h *Home) RenewAgent(ctx context.Context, client, renew string) (AgentKeys, error) {
	rest, ok := strings.CutPrefix(renew, renewPrefix)
	id, _, whole := strings.Cut(rest, ".")
	if !ok || !whole {
		return AgentKeys{}, ErrAgent
	}
	g, err := h.Store.Grant(ctx, id)
	if errors.Is(err, store.ErrNotFound) || err == nil && g.Client != client {
		return AgentKeys{}, ErrAgent
	}
	if err != nil {
		return AgentKeys{}, err
	}
	if subtle.ConstantTimeCompare(Hash(renew), g.RefreshHash) != 1 || time.Now().After(g.Expires) {
		return AgentKeys{}, errors.Join(ErrAgent, h.Store.EndGrant(ctx, *g))
	}
	token, k := agentKey("", "", false) // whose it is does not change
	next := renewal(id)
	old := g.RefreshHash
	g.RefreshHash, g.Expires = Hash(next), time.Now().Add(agentUnused)
	err = h.Store.RenewGrant(ctx, *g, old, k, Hash(token))
	if errors.Is(err, store.ErrNotFound) { // twice at the same time
		return AgentKeys{}, errors.Join(ErrAgent, h.Store.EndGrant(ctx, *g))
	}
	return AgentKeys{token, next}, err
}

// EndAgent takes back what a grant gave.
func (h *Home) EndAgent(ctx context.Context, grant string) error {
	g, err := h.Store.Grant(ctx, grant)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return h.Store.EndGrant(ctx, *g)
}

// The agents that asked to come in, before anybody let them.

func (h *Home) NewAgent(ctx context.Context, a store.Agent) error { return h.Store.AddAgent(ctx, a) }

func (h *Home) CountAgents(ctx context.Context) (int64, error) { return h.Store.Agents(ctx) }

func (h *Home) Agent(ctx context.Context, id string) (*store.Agent, error) {
	return h.Store.Agent(ctx, id)
}

// ForgetAgents takes out what nobody uses anymore.
func (h *Home) ForgetAgents(ctx context.Context) error { return h.Store.ForgetAgents(ctx) }
