package cli

import (
	"cmp"
	"strings"
)

// letIn is the one command that lets an SSH key in a host, for the user that
// types it there: with the permissions that sshd asks for, and only once in the
// file. The page of the vault gives the same.
func letIn(key string) string {
	key = strings.ReplaceAll(strings.TrimSpace(key), "'", `'\''`)
	return "k='" + key + `'; mkdir -p ~/.ssh && chmod 700 ~/.ssh && { grep -qsxF "$k" ~/.ssh/authorized_keys || printf '\n%s\n' "$k" >> ~/.ssh/authorized_keys; } && chmod 600 ~/.ssh/authorized_keys`
}

// letIn says where to type it. Every place that teaches this says it like this.
func (s *say) letIn(where, user, key string) {
	s.value("Open a terminal on "+where+" as "+cmp.Or(user, "the user that gets in")+", the way you always do. Paste this there, and press Enter:", letIn(key))
}
