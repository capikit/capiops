package lang

import (
	"strings"
	"testing"
	"time"
)

// Each key typed asks for this, so it must be instant in a long file too.
func TestLongFile(t *testing.T) {
	text := "steps:\n" + strings.Repeat("  - name: a step\n    for: { p: [{ name: a, key: b }] }\n    copy:\n      to: /x\n      content: y\n", 400)
	for _, end := range []string{"  - copy: { to: ${{ ‸", "  - if_changed: ‸"} {
		f, row, col := at(folder(t), "tasks/t.yaml", text+end)
		// The best of a few, because other tests can have the computer busy.
		best := time.Hour
		for range 4 {
			start := time.Now()
			if len(f.Complete(row, col)) == 0 {
				t.Error("nothing")
			}
			best = min(best, time.Since(start))
		}
		if best > 500*time.Millisecond {
			t.Errorf("%s: %s", end, best)
		}
	}
}
