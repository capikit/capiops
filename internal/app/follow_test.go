package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/store"
)

// A run of another program is seen too, only a little later, and nothing comes
// for who cannot follow anymore.
func TestFollowOfAnotherProgram(t *testing.T) {
	h, _ := newHome(t)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	id, err := a.Store.StartRun(ctx, store.Run{Task: "x"}, 10)
	if err != nil {
		t.Fatal(err)
	}
	add := func() {
		if _, err := a.Store.AddEvent(ctx, id, []byte(`{}`), nil); err != nil {
			t.Error(err)
		}
	}
	go func() {
		for range 2 {
			time.Sleep(1200 * time.Millisecond)
			add()
		}
	}()
	gone, got := errors.New("gone"), 0
	_, err = a.Follow(ctx, id, 0, func(Event) error { got++; return nil }, func(Began) error { return nil }, func() error {
		if got == 1 {
			add()
			add()
			return gone
		}
		return nil
	})
	if !errors.Is(err, gone) || got != 1 {
		t.Errorf("%d events, and %v", got, err)
	}
	reads := 0
	_, err = a.Follow(ctx, id, 0, func(Event) error { reads++; return nil }, func(Began) error { return nil }, func() error {
		if reads >= 4 {
			return gone
		}
		return nil
	})
	if !errors.Is(err, gone) || reads != 4 {
		t.Errorf("%d events, and %v", reads, err)
	}
}
