package app

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/capikit/capiops/internal/store"
)

// ErrUnsaved is for an access that was taken back only in this program.
var ErrUnsaved = errors.New("it does not work anymore, but that could not be saved, as with a full disk: after a restart of the server it works again. Make room on the disk, and do this once more")

// out is who does not come in, by outUser or outKey, while the database still
// says that they do.
type out struct {
	mu  sync.Mutex
	all map[string]bool
}

func outUser(name string) string { return "user " + name }
func outKey(id int64) string     { return fmt.Sprintf("key %d", id) }

func (o *out) has(who string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.all[who]
}

func (o *out) set(who string, is bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !is {
		delete(o.all, who)
		return
	}
	if o.all == nil {
		o.all = map[string]bool{}
	}
	o.all[who] = true
}

// takingBack is changing, for what ends an access. It counts in this program at
// once, and also when it cannot be saved, until the same is done again and is.
func (h *Home) takingBack(ctx context.Context, c store.Change, who string, do func(context.Context) error) error {
	h.out.set(who, true)
	ctx = context.WithoutCancel(ctx) // half of it would be worse than waiting
	err := h.changing(ctx, c, do)
	if err == nil || errors.Is(err, store.ErrNotFound) {
		h.out.set(who, false)
		return err
	}
	h.tell(signed(ctx, c), "error", err)
	return ErrUnsaved
}
