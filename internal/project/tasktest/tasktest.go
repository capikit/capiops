// Package tasktest writes the tasks of the tests in a shorter way.
package tasktest

import (
	"path"
	"strings"
)

// List makes a file of tasks of a text that has only what is inside the first
// one, which gets the name of the file. After a --- comes another one. Every
// line stays where it was. Other files, and what is a list already, do not
// change.
func List(file, text string) string {
	if !strings.HasPrefix(file, "tasks/") || strings.HasPrefix(text, "- ") || strings.Contains(text, "\n- name:") {
		return text
	}
	name := "  name: " + strings.TrimSuffix(path.Base(file), ".yaml")
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	start, first := true, true
	for i, l := range lines {
		switch {
		case l == "---":
			lines[i] = ""
			if first {
				lines[i] = name
			}
			start, first = true, false
		case strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#"):
		case start:
			lines[i], start = "- "+l, false
		default:
			lines[i] = "  " + l
		}
	}
	if start {
		return text // nothing in it
	}
	if first {
		lines = append(lines, name)
	}
	return strings.Join(lines, "\n") + "\n"
}
