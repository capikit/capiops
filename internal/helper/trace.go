package helper

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// trace collects what is done behind each step, for who asked to see it. It
// never has the values that a script receives: only their names.
type trace struct {
	mu    sync.Mutex
	lines []string
}

type tracing struct{}

func (t *trace) add(format string, args ...any) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lines = append(t.lines, fmt.Sprintf(format, args...))
}

// take gives what there is and starts again.
func (t *trace) take() []string {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	out := t.lines
	t.lines = nil
	return out
}

func traced(ctx context.Context) *trace {
	t, _ := ctx.Value(tracing{}).(*trace)
	return t
}

// asWritten is a script without what this program puts around it.
type asWritten struct{}

// ran tells a command that has ended.
func (t *trace) ran(ctx context.Context, start time.Time, env map[string]string, name string, args []string, err error) {
	if t == nil {
		return
	}
	line := name + " " + strings.Join(args, " ")
	if script, ok := ctx.Value(asWritten{}).(string); ok {
		line = name + ": " + strings.TrimRight(script, "\n")
	}
	values := 0
	for k := range env {
		if strings.HasPrefix(k, "_capiops_") && strings.Contains(line, k) {
			values++
		}
	}
	end := "ok"
	if err != nil {
		end = err.Error()
	}
	if values > 0 {
		end += ", with " + plural(values, "value") + " of capiops, not shown"
	}
	t.add("$ %s\n→ %s, %s", line, end, time.Since(start).Round(time.Millisecond))
}
