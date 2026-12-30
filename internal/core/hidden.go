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
func (h *hidden) watch(s project.Secrets) project.Secrets {
	return func(name string) (string, error) {
		v, err := s.Get(name)
		h.add(v)
		return v, err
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
