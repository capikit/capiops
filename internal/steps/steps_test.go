package steps

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

// In a pipe or in a file it is one line, before the work.
func TestPlain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	bad := errors.New("bad")
	if err := Do(f, "Doing it", func(s *Step) error { s.Done("Did it", "now"); return bad }); !errors.Is(err, bad) {
		t.Error(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "Doing it\n" {
		t.Errorf("%q", got)
	}
}

func TestMoving(t *testing.T) {
	s := &Step{doing: "Downloading v1.2.3", done: "Downloading v1.2.3", started: time.Now()}
	m := newMoving(s)
	see := func() string { return ansi.Strip(m.View().Content) }
	if got := see(); !strings.HasSuffix(got, " Downloading v1.2.3") {
		t.Errorf("%q", got)
	}
	if _, err := io.ReadAll(s.Reader(strings.NewReader(strings.Repeat("x", 3e6)), 6e6)); err != nil {
		t.Fatal(err)
	}
	if got := see(); !strings.Contains(got, "50%") || !strings.Contains(got, "3.0 MB of 6.0 MB") {
		t.Errorf("%q", got)
	}
	m.Update(tea.WindowSizeMsg{Width: 20})
	if got := m.View().Content; ansi.StringWidth(got) > 20 {
		t.Errorf("too wide: %q", got)
	}
	s.Bytes(3e6, 0) // nobody knows how much is left
	if got := see(); strings.Contains(got, "%") {
		t.Errorf("%q", got)
	}
	s.Done("Downloaded v1.2.3", "6.0 MB")
	s.started = time.Now().Add(-1500 * time.Millisecond)
	if got := ansi.Strip(s.end(nil)); got != "✓ Downloaded v1.2.3  6.0 MB in 1.5s" {
		t.Errorf("%q", got)
	}
	if got := ansi.Strip(s.end(errors.New("cut"))); got != "✗ Downloading v1.2.3" {
		t.Errorf("%q", got)
	}
	if m.Update(over{}); see() != "" {
		t.Error("something is left at the end")
	}
}

// What is to be typed never has the colour of an error.
func TestAccentIsNeverRed(t *testing.T) {
	for _, env := range [][]string{{"TERM=xterm"}, {"TERM=linux"}, {"TERM=xterm-256color"}, {"TERM=xterm", "COLORTERM=truecolor"}} {
		var b strings.Builder
		w := &colorprofile.Writer{Forward: &b, Profile: colorprofile.Env(env)}
		if _, err := w.WriteString(accentFor(env).Render("Next")); err != nil {
			t.Fatal(err)
		}
		if got := b.String(); !strings.Contains(got, "\x1b[") || strings.Contains(got, "[31m") || strings.Contains(got, "[91m") {
			t.Errorf("%v: %q", env, got)
		}
	}
}
