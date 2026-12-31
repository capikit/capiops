package helper

import (
	"context"
	"errors"
	"testing"
)

func TestPatient(t *testing.T) {
	busy := "E: Could not get lock /var/lib/apt/lists/lock. It is held by process 164 (apt-get)"
	for name, c := range map[string]struct {
		says  []string // before it works
		tries int
		bad   bool
	}{
		"free":         {nil, 1, false},
		"busy twice":   {[]string{busy, busy}, 3, false},
		"other reason": {[]string{"E: no network", "E: no network"}, 1, true},
	} {
		tries := 0
		_, err := patient(t.Context(), 0, func() (string, error) {
			if tries++; tries > len(c.says) {
				return "", nil
			}
			return c.says[tries-1], errors.New("exited with code 100")
		})
		if tries != c.tries || (err != nil) != c.bad {
			t.Errorf("%s: %d tries, %v", name, tries, err)
		}
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if _, err := patient(ctx, 1<<40, func() (string, error) { return busy, errors.New("x") }); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
}
