package helper

import (
	"fmt"
	"strings"
)

// did tells what was done, or with --check what would be. It is read by someone
// who did not write the module: "installed vim", and not "install vim".
func (s *session) did(done, do string) string {
	if s.check {
		return "would " + do
	}
	return done
}

func (s *session) created() string { return s.did("created it", "create it") }

func (s *session) replaced() string { return s.did("replaced the content", "replace the content") }

func (s *session) removed(what string) string { return s.did("removed "+what, "remove "+what) }

func (s *session) reowned() string { return s.did("changed the owner", "change the owner") }

// rest tells which ones of a list were already right. A long one is only counted.
func (s *session) rest(names []string, how string) string {
	if len(names) == 0 {
		return ""
	}
	was, all := map[bool]string{true: "is", false: "was"}[s.check], strings.Join(names, ", ")
	if len(names) > 1 {
		was = map[bool]string{true: "are", false: "were"}[s.check]
	}
	if len(names) > 3 {
		all = fmt.Sprintf("the other %d", len(names))
	}
	return "; " + all + " " + was + " " + how
}

func plural(n int, what string) string {
	if n != 1 {
		what += "s"
	}
	return fmt.Sprintf("%d %s", n, what)
}
