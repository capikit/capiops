package cli

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/proto"
	"github.com/capikit/capiops/internal/store"
	"github.com/charmbracelet/x/ansi"
)

// liveHosts is how many hosts at work are shown at the same time.
const liveHosts = 6

// live shows who is still at work, below the steps that have ended. Those stay
// in the terminal; this part goes away at the end.
type live struct {
	run      store.Run
	mine     bool
	stop     func()
	spin     spinner.Model
	bar      progress.Model
	steps    map[string]int // that each host has ended
	over     map[string]bool
	now      map[string]app.Began
	since    map[string]time.Time // when that step began, by this clock
	stopping bool
	done     bool
	width    int
}

type liveEnd struct{}

func newLive(run store.Run, mine bool, stop func()) *live {
	return &live{run: run, mine: mine, stop: stop, steps: map[string]int{}, over: map[string]bool{}, now: map[string]app.Began{}, since: map[string]time.Time{}, width: 80,
		spin: spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(accent)),
		bar: progress.New(progress.WithWidth(30), progress.WithoutPercentage(), progress.WithFillCharacters('━', '─'),
			progress.WithColors(accent.GetForeground()))}
}

func (l *live) Init() tea.Cmd { return l.spin.Tick }

func (l *live) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case app.Event:
		if msg.Error != "" || msg.Result.Status == proto.Failed && !msg.Result.More {
			l.over[msg.Host] = true
		} else if l.steps[msg.Host]++; l.steps[msg.Host] >= l.run.Steps {
			l.over[msg.Host] = true
		}
	case app.Began:
		l.now[msg.Host], l.since[msg.Host] = msg, time.Now().Add(-msg.For)
	case liveEnd:
		l.done = true
		return l, tea.Quit
	case tea.WindowSizeMsg:
		l.width = msg.Width
	case tea.KeyPressMsg:
		// The terminal gives the keys to this program, so Ctrl+C comes here.
		if msg.String() == "ctrl+c" && !l.stopping {
			l.stopping = true
			go l.stop()
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		l.spin, cmd = l.spin.Update(msg)
		return l, cmd
	}
	return l, nil
}

func (l *live) View() tea.View {
	if l.done {
		return tea.NewView("")
	}
	var lines []string
	working, all := 0, 0
	// First the ones that have begun: the others may be waiting for their turn.
	for _, begun := range []bool{true, false} {
		for _, h := range l.run.Hosts {
			if l.over[h] || l.begun(h) != begun {
				continue
			}
			if working++; working > liveHosts {
				continue
			}
			lines = append(lines, l.spin.View()+" "+strong.Render(pad(h, 14))+" "+l.doing(h))
		}
	}
	if working > liveHosts {
		lines = append(lines, faint.Render(fmt.Sprintf("  and %d more", working-liveHosts)))
	}
	for _, h := range l.run.Hosts {
		if l.over[h] {
			all += l.run.Steps
		} else {
			all += l.steps[h]
		}
	}
	end := short(time.Since(l.run.Started).Truncate(100 * time.Millisecond))
	switch {
	case l.stopping && l.mine:
		end += " · stopping"
	case l.mine:
		end += " · Ctrl+C stops"
	default:
		end += " · Ctrl+C leaves it running"
	}
	if total := len(l.run.Hosts) * l.run.Steps; total > 1 {
		hosts := fmt.Sprintf("%d of %s", len(l.over), count(len(l.run.Hosts), "host"))
		end = l.bar.ViewAs(float64(all)/float64(total)) + " " + hosts + faint.Render(" · "+end)
	} else {
		end = faint.Render(end)
	}
	lines = append(lines, end)
	for i, line := range lines {
		lines[i] = lipgloss.NewStyle().MaxWidth(l.width).Render(line)
	}
	return tea.NewView(strings.Join(lines, "\n"))
}

func (l *live) begun(host string) bool {
	_, now := l.now[host]
	return now || l.steps[host] > 0
}

// doing says where a host is. The name of the step is only known in the program
// that runs the task, and it can arrive before the end of the one before it.
func (l *live) doing(host string) string {
	if !l.begun(host) {
		return faint.Render("waiting for the first answer")
	}
	now, known := l.now[host]
	known = known && now.Before == l.steps[host]
	what := "running"
	if l.run.Steps > 1 {
		what = fmt.Sprintf("step %d of %d", min(l.steps[host]+1, l.run.Steps), l.run.Steps)
		if known {
			what += ": " + tame(firstOf(now.Name))
		}
	}
	if known && now.Doing != "" {
		if l.run.Steps > 1 {
			what += ", " + tame(now.Doing)
		} else {
			what = tame(now.Doing)
		}
	}
	if took := time.Since(l.since[host]); known && took >= time.Second {
		// A long name gives its place to the time, which is what moves.
		end := "   " + took.Truncate(time.Second).String()
		return faint.Render(ansi.Truncate(what, max(l.width-lipgloss.Width(pad(host, 14))-3-len(end), 0), "…")) + end
	}
	return faint.Render(what)
}

// startLive takes the terminal until end is called.
func (s *screen) startLive(l *live) (on func(app.Event), began func(app.Began), end func()) {
	p := tea.NewProgram(l, tea.WithOutput(s.file), tea.WithoutSignalHandler())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_, _ = p.Run()
	}()
	return func(e app.Event) {
			if text := strings.TrimSuffix(s.lines(e), "\n"); text != "" {
				p.Println(text)
			}
			p.Send(e)
		}, func(b app.Began) { p.Send(b) }, func() {
			p.Send(liveEnd{})
			<-finished
		}
}
