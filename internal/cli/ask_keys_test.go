package cli

import (
	"os"
	"testing"
	"time"

	"charm.land/huh/v2"
	"github.com/creack/pty"
)

// Tab goes to the next option, and only Enter answers.
func TestTabChangesTheOption(t *testing.T) {
	answer := func(field func() huh.Field, typed ...string) {
		t.Helper()
		screen, tty, err := pty.Open()
		if err != nil {
			t.Skip("no terminal here:", err)
		}
		defer screen.Close()
		defer tty.Close()
		_ = pty.Setsize(screen, &pty.Winsize{Rows: 24, Cols: 80})
		in, out := os.Stdin, os.Stderr
		os.Stdin, os.Stderr = tty, tty
		defer func() { os.Stdin, os.Stderr = in, out }()
		go func() {
			b := make([]byte, 4096)
			for {
				if _, err := screen.Read(b); err != nil {
					return
				}
			}
		}()
		go func() {
			for _, k := range typed {
				time.Sleep(150 * time.Millisecond)
				_, _ = screen.WriteString(k)
			}
		}()
		if err := ask(field()); err != nil {
			t.Fatal(err)
		}
	}
	const tab, back, enter = "\t", "\x1b[Z", "\r"
	for _, x := range []struct {
		typed []string
		want  bool
	}{{[]string{enter}, false}, {[]string{tab, enter}, true}, {[]string{tab, tab, enter}, false}, {[]string{back, enter}, true}} {
		var ok bool
		answer(func() huh.Field { return huh.NewConfirm().Title("Sure?").Negative("Cancel").Value(&ok) }, x.typed...)
		if ok != x.want {
			t.Errorf("%q: %v", x.typed, ok)
		}
	}
	for _, x := range []struct {
		typed []string
		want  string
	}{{[]string{enter}, "a"}, {[]string{tab, enter}, "b"}, {[]string{tab, tab, back, enter}, "b"}} {
		one := ""
		answer(func() huh.Field {
			return huh.NewSelect[string]().Title("Which?").Options(huh.NewOptions("a", "b", "c")...).Value(&one)
		}, x.typed...)
		if one != x.want {
			t.Errorf("%q: %q", x.typed, one)
		}
	}
}
