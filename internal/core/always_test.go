package core

import (
	"strings"
	"testing"
)

// What has always runs after a failure, and nothing else does.
func TestAlways(t *testing.T) {
	d := t.TempDir()
	sum, got := run(t, t.Context(), "hosts: a\nvars: {d: "+d+`}
steps:
  - {name: before, always: true, run: id}
  - {name: breaks, run: exit 3}
  - {name: left out, run: "touch ${{ d }}/no", save_as: gone}
  - {name: back, always: true, run: id}
  - {name: needs it, always: true, run: "echo '${{ saved.gone }}' > ${{ d }}/no"}
  - {name: loop, always: true, for: "n in [1, 2]", run: "test ${{ n }} = 2"}
  - {name: unmet, always: true, if: "false", run: id}
  - {name: mine, always: true, here: true, run: id}
  - {name: not this, run: "touch ${{ d }}/no"}
`, false)
	same(t, got, "ran before", "failed breaks", "ran back", "failed needs it (needs ", "failed loop [1]", "ran loop [2]", "skipped unmet", "ran mine")
	if h := sum.Hosts[0]; !h.Failed || !strings.HasPrefix(h.Error, "breaks: ") {
		t.Errorf("the first failure is the reason: %+v", h)
	}
	for i, r := range got {
		if want := i > 0 && i < len(got)-1; r.More != want {
			t.Errorf("%s: more is %v", r.Name, r.More)
		}
	}
	flow(t, false, "steps:\n  - {name: a, run: id}\n  - {name: b, always: true, run: id}", "ran a", "ran b")
}

// A task inside another puts its own things back, and the outer one stops.
func TestAlwaysInside(t *testing.T) {
	_, got := runWith(t, t.Context(), Request{}, map[string]string{
		"tasks/in.yaml": "steps:\n  - {name: open, run: id}\n  - {name: bad, run: exit 1}\n  - {name: no, run: id}\n  - {name: close, always: true, run: id}",
		"tasks/t.yaml":  "hosts: a\nsteps:\n  - task: in\n  - {name: no more, run: id}\n  - {name: last, always: true, run: id}\n  - {name: not started, task: in}",
	})
	same(t, got, "ran in › open", "failed in › bad", "ran in › close", "ran last")
}
