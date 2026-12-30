package core

import (
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/proto"
)

// A condition is worth what its last command says, however it is written.
func TestIfAnswers(t *testing.T) {
	yes := []string{"true", "! false", "true && true", "false || true", "! true | false", "test a = a # no", "! { false && true; }", "true\n! false", "echo x | grep -q x && ! false"}
	no := []string{"false", "! true", "false && true", "true && false", "true && ! true", "false || false", "! echo x | grep -q x", "test -n '' && ! false", "true\n! true", "false && true # yes", "(exit 3)"}
	broken := []string{"nope-x", "! nope-x", "true && nope-x", "nope-x | cat", "! nope-x | cat", "nope-x && true"}
	steps := func(all []string) string {
		var b strings.Builder
		b.WriteString("hosts: a\nsteps:\n")
		for _, one := range all {
			b.WriteString("  - {if: " + yamlText(one) + ", run: 'true'}\n")
		}
		return b.String()
	}
	for _, x := range []struct {
		all  []string
		want proto.Status
	}{{yes, proto.Ran}, {no, proto.Skipped}} {
		_, got := run(t, t.Context(), steps(x.all), false)
		if len(got) != len(x.all) {
			t.Fatalf("%d answers for %d", len(got), len(x.all))
		}
		for i, r := range got {
			if r.Status != x.want {
				t.Errorf("%q: %s, not %s", x.all[i], r.Status, x.want)
			}
		}
	}
	for _, one := range broken {
		if _, got := run(t, t.Context(), steps([]string{one}), false); len(got) != 1 || got[0].Status != proto.Failed {
			t.Errorf("%q: %+v", one, got)
		}
	}
}
