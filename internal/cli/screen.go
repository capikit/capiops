package cli

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/proto"
	"github.com/capikit/capiops/internal/store"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"
)

// screen writes what happens in an execution.
type screen struct {
	file    *os.File
	out     io.Writer
	fancy   bool
	verbose bool
	command bool // a single command: only its output matters
	check   bool

	// For a person, with some hosts and some steps, each host shows up whole,
	// when it ends: mixed, nobody could follow one of them.
	hosts   []string
	steps   int
	waiting map[string]*block
	opened  bool // the name of the only host was already shown
	// keep and write are for a format that comes whole at the end.
	keep  []app.Event
	write func(any) error

	module int  // how wide the names of the modules are, until now
	beside bool // the last answer of a command went beside the name
}

// block is what a host has done so far.
type block struct {
	text strings.Builder
	left int
}

// begin says what will come.
func (s *screen) begin(hosts []string, steps int) {
	s.hosts, s.steps, s.waiting = hosts, steps, map[string]*block{}
}

// execution is all that there is to know about one, for another program.
type execution struct {
	store.Run
	Results []app.Event `json:"results"`
}

// screen is the one for the format that was asked for.
func (o *options) screen(verbose, command, check bool) *screen {
	f := os.Stdout
	s := &screen{file: f, out: f, fancy: o.pretty(), verbose: verbose, command: command, check: check}
	if o.data() {
		s.keep, s.write = []app.Event{}, o.write
	}
	if s.fancy {
		s.out = colors(f)
	}
	return s
}

var looks = map[proto.Status]struct {
	mark, word string
	style      lipgloss.Style
}{
	proto.OK:      {"✓", "ok", good},
	proto.Changed: {"●", "changed", notice},
	proto.Ran:     {"●", "ran", info},
	proto.Skipped: {"-", "skipped", faint},
	proto.Unknown: {"?", "would run", info},
	proto.Failed:  {"✗", "failed", bad},
}

func (s *screen) paint(style lipgloss.Style, text string) string {
	if !s.fancy {
		return text
	}
	return style.Render(text)
}

func (s *screen) event(e app.Event) {
	if s.write != nil {
		s.keep = append(s.keep, e)
		return
	}
	_, _ = io.WriteString(s.out, s.lines(e))
}

// show is for a person: what can be written now, after this event.
func (s *screen) show(e app.Event) string {
	switch {
	case s.steps == 1 && len(s.hosts) > 1:
		return s.row(e, true)
	case len(s.hosts) == 1:
		text := s.row(e, false)
		if !s.opened {
			s.opened = true
			text = s.rule(e.Host, "") + text
		}
		return text
	}
	b := s.waiting[e.Host]
	if b == nil {
		b = &block{left: s.steps}
		s.waiting[e.Host] = b
	}
	b.text.WriteString(s.row(e, false))
	if b.left--; b.left > 0 && e.Error == "" && (e.Result.Status != proto.Failed || e.Result.More) {
		return ""
	}
	return s.close(e.Host)
}

func (s *screen) close(host string) string {
	b := s.waiting[host]
	if b == nil || b.text.Len() == 0 {
		return ""
	}
	text := s.rule(host, "") + b.text.String() + "\n"
	b.text.Reset()
	return text
}

// rest is what was still waiting: a host can do less than was expected.
func (s *screen) rest() string {
	text := ""
	for _, h := range s.hosts {
		text += s.close(h)
	}
	return text
}

// row is one step. named puts the host at the start.
func (s *screen) row(e app.Event, named bool) string {
	start, under := "  ", "    "
	if named {
		width := s.names()
		start = s.paint(strong, pad(e.Host, width)) + "  "
		under = strings.Repeat(" ", width+4)
	}
	var b strings.Builder
	b.WriteString(s.behind(e.Way, under))
	if e.Error != "" {
		return b.String() + start + s.broke(e) + "\n"
	}
	r := e.Result
	look := looks[r.Status]
	width := len("changed")
	if s.check {
		width = len("would change")
		if r.Status == proto.Changed {
			look.word = "would change"
		}
	}
	name, about, calm := r.Name, r.Detail, lipgloss.NewStyle()
	if r.Name == r.Module {
		name = ""
	}
	switch r.Status {
	case proto.Skipped:
		calm = faint
	case proto.Failed:
		calm = bad
	}
	s.module = max(s.module, 9, len(r.Module)) // the ones after a long one stay below it
	line := start + s.paint(look.style, look.mark+" "+pad(look.word, width)) + "  " + s.paint(faint, pad(r.Module, s.module)) + "  "
	room := 28
	if about == "" {
		line += s.paint(calm, name)
	} else {
		line += s.paint(calm, pad(name, room)) + "  " + s.paint(calm, about)
	}
	if r.Took >= 100*time.Millisecond {
		line += s.paint(faint, "  "+short(r.Took))
	}
	b.WriteString(strings.TrimRight(line, " ") + "\n")
	b.WriteString(s.behind(e.Trace, under))
	if !(s.verbose || r.Status == proto.Failed || r.Status == proto.Unknown) {
		return b.String()
	}
	bar := s.paint(faint, "│ ")
	if e.NoOutput {
		b.WriteString(under + bar + s.paint(faint, noOutput(e)) + "\n")
	}
	if r.Output != "" {
		for line := range strings.SplitSeq(strings.TrimRight(r.Output, "\n"), "\n") {
			b.WriteString(under + bar + tame(line) + "\n")
		}
	}
	return b.String()
}

// behind is what was done to get there. What does not fit goes on below, inside.
func (s *screen) behind(texts []string, under string) string {
	var b strings.Builder
	room := max(20, s.width()-lipgloss.Width(under)-2)
	for _, text := range texts {
		for line := range strings.SplitSeq(text, "\n") {
			for i, part := range strings.Split(ansi.Wrap(tame(line), room, ""), "\n") {
				mark := "· "
				if i > 0 {
					mark = "  "
				}
				b.WriteString(under + s.paint(faint, mark+part) + "\n")
			}
		}
	}
	return b.String()
}

func (s *screen) width() int {
	if w, _, err := term.GetSize(int(s.file.Fd())); err == nil && w > 0 {
		return w
	}
	return 80
}

// rule is a line across the screen with the name of a host.
func (s *screen) rule(host, more string) string {
	head := s.paint(faint, "── ") + s.paint(title, host) + " " + more
	width := min(72, s.width())
	return head + s.paint(faint, strings.Repeat("─", max(2, width-lipgloss.Width(head)))) + "\n"
}

// lines is what an event looks like: complete lines, or nothing.
func (s *screen) lines(e app.Event) string {
	switch {
	case !s.fancy:
		return s.plain(e)
	case s.command:
		return s.said(e)
	}
	return s.show(e)
}

// plain is for other programs, like grep and awk: there are no colours, frames
// or marks, every line starts with its host, and the result comes after it. What
// went wrong always says failed.
func (s *screen) plain(e app.Event) string {
	host := pad(e.Host, 14) + " "
	var b strings.Builder
	for _, text := range append(e.Way, e.Trace...) {
		for line := range strings.SplitSeq(text, "\n") {
			b.WriteString(host + "  · " + line + "\n")
		}
	}
	width := len("changed")
	if s.check {
		width = len("would change")
	}
	if e.Error != "" {
		word := looks[proto.Failed].word
		if e.Stopped {
			word = "stopped"
		}
		return b.String() + host + pad(word, width) + "  " + pad("-", 9) + "  " + e.Error + "\n"
	}
	r := e.Result
	word := looks[r.Status].word
	if s.check && r.Status == proto.Changed {
		word = "would change"
	}
	if !s.command || r.Status == proto.Failed {
		line := host + pad(word, width) + "  " + pad(r.Module, 9)
		if r.Name != r.Module {
			line += "  " + r.Name
		}
		if r.Detail != "" {
			line += " (" + r.Detail + ")"
		}
		if r.Took >= 100*time.Millisecond {
			line += " " + short(r.Took)
		}
		b.WriteString(strings.TrimRight(line, " ") + "\n")
	}
	if !(s.verbose || r.Status == proto.Failed || r.Status == proto.Unknown) {
		return b.String()
	}
	if !s.command {
		host += "  | "
	}
	if e.NoOutput {
		b.WriteString(host + noOutput(e) + "\n")
	}
	if r.Output != "" {
		for line := range strings.SplitSeq(r.Output, "\n") {
			b.WriteString(host + line + "\n")
		}
	}
	return b.String()
}

// noOutput says why an output is not here, and what shows it, if something can.
func noOutput(e app.Event) string {
	if e.Sealed {
		return "(the output is kept in the vault, which is closed. To see it: cops vault open)"
	}
	return "(there was output, but it was not kept, because the vault was not open at the time)"
}

// said is what a command did in one host, for a person. With one host, it is a
// block, like in a task. With more, an answer of a single line goes beside the
// name, so that the hosts can be compared, and a longer one is a block too.
func (s *screen) said(e app.Event) string {
	const under = "  "
	behind := s.behind(append(e.Way, e.Trace...), under)
	var said []string
	more, failed := "", e.Error != ""
	if failed {
		said = []string{s.broke(e)}
	} else {
		if text := strings.TrimRight(e.Result.Output, "\n"); text != "" {
			for line := range strings.SplitSeq(text, "\n") {
				said = append(said, tame(line))
			}
		}
		if len(said) == 1 { // uptime starts with a space
			said[0] = strings.TrimLeft(said[0], " ")
		}
		if e.NoOutput {
			said = []string{s.paint(faint, noOutput(e))}
		}
		if e.Result.Status == proto.Failed {
			failed = true
			more = s.paint(bad, "✗ "+cmp.Or(e.Result.Detail, "failed")) + " "
		} else if len(said) == 0 {
			said = []string{s.paint(faint, "(no output)")}
		}
	}
	many := len(s.hosts) > 1
	if many && behind == "" && more == "" && len(said) == 1 {
		s.beside = true
		mark := s.paint(good, "✓ ")
		if failed {
			mark = "" // the error has its own
		}
		return s.paint(strong, pad(e.Host, s.names())) + "  " + mark + said[0] + "\n"
	}
	var b strings.Builder
	if s.beside {
		b.WriteString("\n")
		s.beside = false
	}
	b.WriteString(s.rule(e.Host, more) + behind)
	if behind != "" && len(said) > 0 {
		b.WriteString("\n")
	}
	for _, line := range said {
		b.WriteString(strings.TrimRight(under+line, " ") + "\n")
	}
	if many {
		b.WriteString("\n")
	}
	return b.String()
}

// names is the width of the longest name of a host.
func (s *screen) names() int {
	width := 0
	for _, h := range s.hosts {
		width = max(width, lipgloss.Width(h))
	}
	return width
}

// ending is the summary for a person: only the columns that have something.
func (s *screen) ending(sum *core.Summary) {
	if s.command {
		s.ended(sum)
		return
	}
	_, _ = io.WriteString(s.out, s.rest())
	changed, ran := "CHANGED", "RAN"
	if sum.Check {
		changed, ran = "WOULD CHANGE", "WOULD RUN"
	}
	columns := []struct {
		name  string
		style lipgloss.Style
		of    func(core.HostSummary) int
	}{
		{"OK", good, func(h core.HostSummary) int { return h.OK }},
		{changed, notice, func(h core.HostSummary) int { return h.Changed }},
		{ran, info, func(h core.HostSummary) int { return h.Ran }},
		{"SKIPPED", faint, func(h core.HostSummary) int { return h.Skipped }},
	}
	total := make([]int, len(columns))
	head := []string{"HOST", "RESULT"}
	for i, c := range columns {
		for _, h := range sum.Hosts {
			total[i] += c.of(h)
		}
		if total[i] > 0 {
			head = append(head, c.name)
		}
	}
	if len(sum.Hosts) == 1 {
		s.only(sum, sum.Hosts[0])
		return
	}
	rows := [][]string{append(head, "TIME")}
	for _, h := range sum.Hosts {
		row := []string{h.Host, s.paint(good, "✓ ok")}
		switch {
		case h.Failed:
			row[1] = s.paint(bad, "✗ failed")
		case h.Stopped:
			row[1] = s.paint(notice, "■ stopped")
		case h.NotRun:
			row[1] = s.paint(faint, "· not run")
		}
		for i, c := range columns {
			switch n := c.of(h); {
			case total[i] == 0:
			case n == 0:
				row = append(row, s.paint(faint, "·"))
			default:
				row = append(row, s.paint(c.style, fmt.Sprint(n)))
			}
		}
		rows = append(rows, append(row, s.paint(faint, tookIn(h))))
	}
	if s.steps == 1 { // a block already ends with an empty line
		fmt.Fprintln(s.out)
	}
	showTable(s.file, s.fancy, rows)
	end := s.hostsIn(sum)
	switch {
	case sum.Check && total[1]+total[2] == 0 && sum.Well():
		end += ". There is nothing to change"
	case sum.Check:
		end += ". Nothing was changed: this only looked"
	case total[1]+total[2] == 0 && sum.Well():
		end += ". Everything was already right"
	}
	fmt.Fprintln(s.out, end)
	s.failures(sum)
}

func (s *screen) failures(sum *core.Summary) {
	for _, h := range sum.Hosts {
		if h.Failed {
			fmt.Fprintln(s.out, "  "+s.paint(strong, h.Host)+"  "+tame(firstOf(h.Error)))
		}
	}
}

// ended is the ending of a command. What it changed is not known, so there is
// nothing to count but the hosts.
func (s *screen) ended(sum *core.Summary) {
	if len(sum.Hosts) == 1 {
		s.only(sum, sum.Hosts[0])
		return
	}
	if s.beside { // a block already ends with an empty line
		fmt.Fprintln(s.out)
	}
	fmt.Fprintln(s.out, s.hostsIn(sum))
	s.failures(sum)
}

// hostsIn says how many hosts there were, or failed, and how long it took.
func (s *screen) hostsIn(sum *core.Summary) string {
	all := count(len(sum.Hosts), "host")
	if n := sum.Failed(); n > 0 {
		return s.paint(bad, fmt.Sprintf("✗ %d of %s failed", n, all)) + rest(sum) + ", in " + short(sum.Took)
	}
	if n := sum.Stopped(); n > 0 {
		return s.paint(notice, fmt.Sprintf("■ %d of %s stopped", n, all)) + notRun(sum) + ", in " + short(sum.Took)
	}
	return s.paint(good, "✓ ") + count(len(sum.Hosts), "host") + " in " + short(sum.Took)
}

// only is the ending of a single host, which needs no table.
func (s *screen) only(sum *core.Summary, h core.HostSummary) {
	parts := []string{s.paint(good, "✓ ok")}
	if h.Failed {
		parts[0] = s.paint(bad, "✗ failed")
	} else if h.Stopped {
		parts[0] = s.paint(notice, "■ stopped")
	}
	would := ""
	if sum.Check {
		would = "would be "
	}
	for _, x := range []struct {
		n     int
		text  string
		style lipgloss.Style
	}{{h.Changed, would + "changed", notice}, {h.Ran, would + "run", info}, {h.OK, "already right", good}, {h.Skipped, "skipped", faint}} {
		if x.n > 0 && !s.command {
			parts = append(parts, s.paint(x.style, fmt.Sprintf("%d %s", x.n, x.text)))
		}
	}
	text := "\n" + strings.Join(append(parts, s.paint(faint, short(h.Took))), s.paint(faint, " · "))
	if sum.Check {
		text += "\nNothing was changed: this only looked"
	}
	fmt.Fprintln(s.out, text)
}

func firstOf(text string) string { line, _, _ := strings.Cut(text, "\n"); return line }

func (s *screen) summary(sum *core.Summary) {
	if s.fancy {
		s.ending(sum)
		return
	}
	changed, ran := "CHANGED", "RAN"
	if sum.Check {
		changed, ran = "WOULD CHANGE", "WOULD RUN"
	}
	rows := [][]string{{"HOST", "OK", changed, ran, "SKIPPED", "RESULT", "TIME"}}
	for _, h := range sum.Hosts {
		result := "ok"
		switch {
		case h.Failed:
			result = "failed"
		case h.Stopped:
			result = "stopped"
		case h.NotRun:
			result = "not run"
		}
		rows = append(rows, []string{h.Host, fmt.Sprint(h.OK), fmt.Sprint(h.Changed), fmt.Sprint(h.Ran), fmt.Sprint(h.Skipped), result, tookIn(h)})
	}
	fmt.Fprintln(s.out)
	showTable(s.file, s.fancy, rows)
	end := fmt.Sprintf("%s in %s", count(len(sum.Hosts), "host"), short(sum.Took))
	if n := sum.Failed(); n > 0 {
		end += ", " + s.paint(bad, fmt.Sprintf("%d failed", n)) + rest(sum)
	} else {
		end += rest(sum)
	}
	if sum.Check {
		end += ". Nothing was changed"
	}
	fmt.Fprintln(s.out, "\n"+end)
}

func tookIn(h core.HostSummary) string {
	if h.NotRun {
		return "-"
	}
	return short(h.Took)
}

// notRun tells the hosts of the batches that did not start.
func notRun(sum *core.Summary) string {
	if n := sum.NotRun(); n > 0 {
		return fmt.Sprintf(", %d not run because of that", n)
	}
	return ""
}

// rest tells the hosts that did not fail and did not get to the end either.
func rest(sum *core.Summary) string {
	if n := sum.Stopped(); n > 0 {
		return fmt.Sprintf(", %d stopped", n) + notRun(sum)
	}
	return notRun(sum)
}

// broke is why a host ended before its steps, which is not always a failure.
func (s *screen) broke(e app.Event) string {
	if e.Stopped {
		return s.paint(notice, "■ stopped")
	}
	return s.paint(bad, "✗ "+e.Error)
}

func count(n int, what string) string {
	if n != 1 {
		what += "s"
	}
	return fmt.Sprintf("%d %s", n, what)
}

func short(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return d.Round(time.Second).String()
}
