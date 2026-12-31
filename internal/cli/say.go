package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

// say is the only way in which a command talks to a person, so that all of them
// look the same. Nothing else in this package writes a text by itself, and a test
// looks (TestOneVoice).
//
// In a terminal there are marks and colours. In a pipe it is the same text without
// them. With -o json, yaml or jsonpath it says nothing: what the command did is in
// the data, that comes from result.
type say struct {
	w      io.Writer
	pretty bool // marks and columns for a person
	color  bool
}

// say is for what the command answers.
func (o *options) say() *say {
	if o.data() {
		return &say{w: io.Discard}
	}
	return sayTo(os.Stdout, o.pretty())
}

func (c *client) say() *say { return c.o.say() }

// aside is for what is not the answer: a warning, or where a change goes. It goes
// to stderr, so it is there also when a program reads the data.
func aside() *say { return sayTo(os.Stderr, fancy(os.Stderr)) }

// out is say for the commands that do not take -o.
func out() *say { return sayTo(os.Stdout, fancy(os.Stdout)) }

func sayTo(f *os.File, pretty bool) *say {
	return &say{w: colors(f), pretty: pretty, color: pretty && fancy(f) && os.Getenv("NO_COLOR") == ""}
}

func (s *say) paint(style lipgloss.Style, text string) string {
	if !s.color || text == "" {
		return text
	}
	return style.Render(text)
}

func (s *say) print(text string) { _, _ = io.WriteString(s.w, text) }

var typedCode = regexp.MustCompile("`([^`\n]+)`")

// code paints what is to be typed. Without colours the ` stay, to know where it
// begins and ends.
func (s *say) code(text string) string {
	if !s.color {
		return text
	}
	return typedCode.ReplaceAllStringFunc(text, func(t string) string { return accent.Render(strings.Trim(t, "`")) })
}

// beside is what helps to know, after a text: in grey or, in a pipe, in ( ).
func (s *say) beside(note string) string {
	switch {
	case note == "":
		return ""
	case s.pretty:
		return "  " + s.note(note)
	}
	return " (" + note + ")"
}

func (s *say) note(text string) string {
	if !s.color {
		return text
	}
	var b strings.Builder
	for i, part := range strings.Split(text, "`") {
		if i%2 == 1 {
			b.WriteString(accent.Render(part))
		} else {
			b.WriteString(s.paint(faint, part))
		}
	}
	return b.String()
}

// text is one or more lines. What is to be typed goes between `.
func (s *say) text(format string, a ...any) {
	s.print(s.code(fmt.Sprintf(format, a...)) + "\n")
}

// done is something that ended well, with what helps to know about it.
func (s *say) done(text, note string) {
	if s.pretty {
		text = s.paint(good, "✓") + " " + s.code(text)
	}
	s.print(text + s.beside(note) + "\n")
}

// warn is what did not stop the command, and somebody has to know.
func (s *say) warn(format string, a ...any) {
	s.print(s.paint(notice, "warning:") + " " + s.code(fmt.Sprintf(format, a...)) + "\n")
}

// fail is why a command stopped.
func (s *say) fail(err error) {
	s.print(s.paint(bad.Bold(true), "error:") + " " + s.code(err.Error()) + "\n")
}

// heading is the name of what comes below, and what it is.
func (s *say) heading(name, about string) {
	if s.pretty {
		s.print(s.paint(title, name) + "  " + s.code(about) + "\n")
		return
	}
	s.print(name + ": " + about + "\n")
}

// section begins another part, with an empty line before it.
func (s *say) section(name string) { s.print("\n" + s.paint(title, name) + "\n") }

// value is one thing to copy, alone in its line.
func (s *say) value(about, value string) {
	s.print(s.code(about) + "\n\n  " + s.paint(strong, value) + "\n\n")
}

// next is what can be typed now: each command and what it does.
func (s *say) next(commands ...[2]string) {
	s.section("Next")
	s.commands(commands...)
}

func (s *say) commands(commands ...[2]string) { s.rows(accent, commands) }

// names is a list of things, and what each one is.
func (s *say) names(things ...[2]string) { s.rows(strong, things) }

func (s *say) rows(style lipgloss.Style, rows [][2]string) {
	width := 0
	for _, r := range rows {
		width = max(width, utf8.RuneCountInString(r[0]))
	}
	for _, r := range rows {
		space := strings.Repeat(" ", width-utf8.RuneCountInString(r[0]))
		s.print("  " + s.paint(style, r[0]) + space + "    " + r[1] + "\n")
	}
}

// fields are the names and the values of one thing. A third column is a note.
func (s *say) fields(rows [][]string) {
	width := 0
	for _, r := range rows {
		width = max(width, utf8.RuneCountInString(r[0]))
	}
	for _, r := range rows {
		line := s.paint(faint, pad(r[0], width+2)) + s.code(r[1])
		if len(r) > 2 {
			line += s.beside(r[2])
		}
		s.print(line + "\n")
	}
}

// errUnchanged is the answer to a no. Everywhere the same, also for a script.
var errUnchanged = errors.New("nothing was changed")

// outcome is the data of a command that changed something, the same for all.
type outcome struct {
	Kind   string `json:"kind"`   // what it was about, as in the commands: host, project
	Name   string `json:"name"`   // which one
	Result string `json:"result"` // one or two words: created, deleted, saved, unchanged
	Detail any    `json:"detail,omitempty"`
}

// result ends a command that changed something. Only a program sees it: for a
// person, say told it already.
func (o *options) result(data any) error {
	if !o.data() {
		return nil
	}
	return o.write(data)
}
