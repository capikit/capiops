// Package steps shows a work that takes a while: what it is doing now, how much
// is left and what has ended. With a person in front of a terminal it moves;
// anywhere else, as in a pipe or in a log, it is one plain line.
package steps

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"golang.org/x/term"
)

// Accent is the caramel of the web interface, readable on light and dark.
var Accent = accentFor(os.Environ())

// accentFor is cyan where there are only 16 colours, as in a container that does
// not know its terminal: the nearest to the caramel is the red of what failed.
func accentFor(env []string) lipgloss.Style {
	if colorprofile.Env(env) <= colorprofile.ANSI {
		return lipgloss.NewStyle().Foreground(lipgloss.Cyan)
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#e07b2c"))
}

var (
	faint = lipgloss.NewStyle().Foreground(lipgloss.BrightBlack)
	good  = lipgloss.NewStyle().Foreground(lipgloss.Green)
	bad   = lipgloss.NewStyle().Foreground(lipgloss.Red)
)

// Fancy says whether a person sees what is written to f.
func Fancy(f *os.File) bool {
	return os.Getenv("TERM") != "dumb" && term.IsTerminal(int(f.Fd()))
}

// Step is what the work tells while it goes on.
type Step struct {
	mu          sync.Mutex
	doing, done string
	note        string
	now, total  int64
	started     time.Time
	hidden      bool
}

// Bytes says how much has come. With a total of 0, nobody knows how much is left.
func (s *Step) Bytes(now, total int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now, s.total = now, total
}

// Done is what to say at the end, in the place of what it was doing, and a note.
func (s *Step) Done(text, note string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.done, s.note = text, note
}

// Hide leaves nothing on the screen: the work will be tried again, or asks
// something first.
func (s *Step) Hide() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hidden = true
}

// Do shows doing until the work ends, and then what was done. What goes wrong is
// for who called to tell.
func Do(f *os.File, doing string, work func(*Step) error) error {
	s := &Step{doing: doing, done: doing, started: time.Now()}
	if !Fancy(f) {
		_, _ = fmt.Fprintln(f, doing)
		return work(s)
	}
	// Without its keys, Ctrl+C is still a signal, for this program and for the
	// ones that it started.
	p := tea.NewProgram(newMoving(s), tea.WithOutput(f), tea.WithInput(nil), tea.WithoutSignalHandler())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_, _ = p.Run()
	}()
	err := func() error {
		defer func() { // also when the work breaks: the terminal goes back to what it was
			p.Send(over{})
			<-finished
		}()
		return work(s)
	}()
	if s.hidden { // nobody else has it anymore
		return err
	}
	_, _ = io.WriteString(colorprofile.NewWriter(f, os.Environ()), s.end(err)+"\n")
	return err
}

// end is the line that stays.
func (s *Step) end(err error) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		return bad.Render("✗") + " " + s.doing
	}
	note := s.note
	if took := time.Since(s.started); took >= time.Second {
		note = strings.TrimSpace(note + " in " + took.Round(100*time.Millisecond).String())
	}
	line := good.Render("✓") + " " + s.done
	if note != "" {
		line += "  " + faint.Render(note)
	}
	return line
}

type over struct{}

// moving is the line of now, which goes away at the end.
type moving struct {
	step  *Step
	spin  spinner.Model
	bar   progress.Model
	width int
	over  bool
}

func newMoving(s *Step) *moving {
	return &moving{step: s, width: 80,
		spin: spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(Accent)),
		bar: progress.New(progress.WithWidth(30), progress.WithoutPercentage(), progress.WithFillCharacters('━', '─'),
			progress.WithColors(Accent.GetForeground()))}
}

func (m *moving) Init() tea.Cmd { return m.spin.Tick }

func (m *moving) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case over:
		m.over = true
		return m, tea.Quit
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *moving) View() tea.View {
	if m.over {
		return tea.NewView("")
	}
	s := m.step
	s.mu.Lock()
	defer s.mu.Unlock()
	line := m.spin.View() + " " + s.doing
	took := time.Since(s.started)
	switch {
	case s.total > 0:
		part := min(float64(s.now)/float64(s.total), 1)
		line += "  " + m.bar.ViewAs(part) + fmt.Sprintf(" %3.0f%%", part*100) + faint.Render("  "+Size(s.now)+" of "+Size(s.total))
	case s.now > 0:
		line += "  " + faint.Render(Size(s.now))
	case took >= 2*time.Second:
		line += "  " + faint.Render(took.Truncate(time.Second).String())
	}
	return tea.NewView(lipgloss.NewStyle().MaxWidth(m.width).Render(line))
}

// Size is an amount of bytes for a person.
func Size(n int64) string {
	switch {
	case n >= 1e9:
		return fmt.Sprintf("%.1f GB", float64(n)/1e9)
	case n >= 1e6:
		return fmt.Sprintf("%.1f MB", float64(n)/1e6)
	}
	return fmt.Sprintf("%.0f kB", float64(n)/1e3)
}

// Reader tells a step how much of it was read.
func (s *Step) Reader(r io.Reader, total int64) io.Reader {
	return &counted{r: r, step: s, total: total}
}

type counted struct {
	r          io.Reader
	step       *Step
	now, total int64
}

func (c *counted) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.now += int64(n)
	c.step.Bytes(c.now, c.total)
	return n, err
}
