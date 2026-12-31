package core

import (
	"sort"
	"strings"
	"sync"

	"github.com/capikit/capiops/internal/project"
)

const mask = "***"

// hidden takes the secrets of a run out of everything that is shown or saved.
type hidden struct {
	mu     sync.RWMutex
	values []string
}

// watch remembers each secret that is used. A step that waits for a
// value opens its own in the middle of the run.
func (h *hidden) watch(s project.Secrets, shown func(ref string) bool) project.Secrets {
	return func(ref string) (string, error) {
		v, err := s.Get(ref)
		if shown == nil || !shown(ref) {
			h.add(v)
		}
		return v, err
	}
}

// credentials does the same for the ones of the hosts, and opens each one once:
// many hosts can have the same.
func (h *hidden) credentials(open Credentials) Credentials {
	if open == nil {
		return nil
	}
	had := map[string]Credential{}
	return func(name string) (Credential, error) {
		if c, ok := had[name]; ok {
			return c, nil
		}
		c, err := open(name)
		if err == nil {
			had[name] = c
			for _, text := range c.Hide {
				h.add(text)
			}
		}
		return c, err
	}
}

func (h *hidden) add(v string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// Each line too: a key printed line by line is still the key.
	for _, part := range append(strings.Split(v, "\n"), v) {
		if part = strings.TrimSpace(part); len(part) >= 3 {
			h.values = append(h.values, part)
		}
	}
	// The longest first, so a secret inside another leaves no rest.
	sort.Slice(h.values, func(i, j int) bool { return len(h.values[i]) > len(h.values[j]) })
}

func (h *hidden) in(text string) string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, v := range h.values {
		text = strings.ReplaceAll(text, v, mask)
	}
	return text
}
