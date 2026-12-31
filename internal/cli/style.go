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
	"charm.land/lipgloss/v2/table"
	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/steps"
	"github.com/capikit/capiops/internal/vault"
	"github.com/charmbracelet/colorprofile"
	"golang.org/x/term"
)

// With a person in front of a terminal there are colours, frames and questions.
// Anywhere else, like in a pipe or in a file, there is only plain text, which
// other programs can read.

// The caramel of the web interface, readable on light and dark. The other
// colours are the ones that the person chose for the terminal.
var (
	accent = steps.Accent
	title  = accent.Bold(true)
	strong = lipgloss.NewStyle().Bold(true)
	faint  = lipgloss.NewStyle().Foreground(lipgloss.BrightBlack)
	good   = lipgloss.NewStyle().Foreground(lipgloss.Green)
	notice = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	info   = lipgloss.NewStyle().Foreground(lipgloss.Cyan)
	bad    = lipgloss.NewStyle().Foreground(lipgloss.Red)
)

// fancy says whether a person sees what is written to f.
func fancy(f *os.File) bool {
	return steps.Fancy(f)
}

// during shows doing while a work goes on, and done at the end. Nothing inside
// can ask a question: the line moves.
func during(doing, done string, work func() error) error {
	return steps.Do(os.Stdout, doing, func(s *steps.Step) error {
		s.Done(done, "")
		return later(s, work())
	})
}

// later shows nothing of a work that only waits for a password.
func later(s *steps.Step, err error) error {
	if errors.Is(err, vault.ErrLocked) || errors.Is(err, vault.ErrNoVault) || isCode(err, api.CodeLocked) || isCode(err, api.CodeNoVault) {
		s.Hide()
	}
	return err
}

// interactive says whether there is somebody to answer a question.
func interactive() bool {
	return fancy(os.Stdin) && fancy(os.Stdout) && fancy(os.Stderr)
}

// colors gives the terminal only the colours that it has; none with NO_COLOR.
func colors(f *os.File) io.Writer { return colorprofile.NewWriter(f, os.Environ()) }

// paint styles a text for f, if a person sees it.
func paint(f *os.File, style lipgloss.Style, text string) string {
	if !fancy(f) || os.Getenv("NO_COLOR") != "" {
		return text
	}
	return style.Render(text)
}

// showTable shows rows whose first one is the header.
func showTable(f *os.File, pretty bool, rows [][]string) {
	if !pretty {
		_, _ = io.WriteString(f, columns(rows))
		return
	}
	if len(rows) == 1 {
		_, _ = fmt.Fprintln(colors(f), faint.Render("Nothing here yet."))
		return
	}
	t := table.New().Border(lipgloss.RoundedBorder()).BorderStyle(faint).Headers(rows[0]...).Rows(rows[1:]...).
		StyleFunc(func(row, col int) lipgloss.Style {
			cell := lipgloss.NewStyle().Padding(0, 1)
			switch {
			case row == table.HeaderRow:
				return cell.Inherit(title)
			case rows[0][col] == "RESULT" && !strings.Contains(rows[row+1][col], "\x1b"):
				return cell.Inherit(resultStyle(rows[row+1][col]))
			case col == 0:
				return cell.Inherit(strong)
			}
			return cell
		})
	if width, _, err := term.GetSize(int(f.Fd())); err == nil && lipgloss.Width(t.String()) > width {
		t.Width(width)
	}
	_, _ = fmt.Fprintln(colors(f), t)
}

// showPairs shows rows of a name and its value.
func showPairs(f *os.File, pretty bool, rows [][]string) {
	width := 0
	for _, r := range rows {
		width = max(width, utf8.RuneCountInString(r[0]))
	}
	for _, r := range rows {
		name := pad(r[0], width+2)
		if pretty {
			name = paint(f, faint, name)
		}
		_, _ = io.WriteString(f, name+r[1]+"\n")
	}
}

func resultStyle(result string) lipgloss.Style {
	switch {
	case result == "ok":
		return good
	case result == "running":
		return info
	}
	return bad
}

func columns(rows [][]string) string {
	width := make([]int, len(rows[0]))
	for _, r := range rows {
		for i, c := range r {
			width[i] = max(width[i], utf8.RuneCountInString(c))
		}
	}
	var out strings.Builder
	for _, r := range rows {
		var b strings.Builder
		for i, c := range r {
			b.WriteString(pad(c, width[i]+2))
		}
		out.WriteString(strings.TrimRight(b.String(), " ") + "\n")
	}
	return out.String()
}

func pad(s string, n int) string {
	return s + strings.Repeat(" ", max(0, n-utf8.RuneCountInString(s)))
}

// control is what moves the cursor, writes the title of the window and so on:
// all that a terminal obeys, except the colours.
var control = regexp.MustCompile("\x1b\\[[0-9;:?<=>]*[ -/]*[@-ln-~]|\x1b[\\]PX^_][^\x07\x1b]*(\x07|\x1b\\\\)?|\x1b[^\\[\\]PX^_]|[\x00-\x08\x0b-\x1a\x1c-\x1f\x7f]")

// tame makes a line that came from a host safe to show among others.
func tame(line string) string {
	line = strings.TrimRight(line, "\r")
	if i := strings.LastIndexByte(line, '\r'); i >= 0 { // a progress that writes over itself
		line = line[i+1:]
	}
	line = control.ReplaceAllString(strings.ReplaceAll(line, "\t", "    "), "")
	if strings.Contains(line, "\x1b[") {
		line += "\x1b[0m"
	}
	return line
}
