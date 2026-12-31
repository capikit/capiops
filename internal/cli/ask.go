package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/capikit/capiops/internal/vault"
	"github.com/spf13/cobra"
)

// What a command needs and did not get is asked, when there is somebody to
// answer. The questions go to stderr, so that the output can go to a file.

func look(bool) *huh.Styles {
	t := huh.ThemeBase16(true)
	f := &t.Focused
	f.Base = f.Base.BorderForeground(accent.GetForeground())
	f.Title, f.NoteTitle = title, title
	f.Description = faint
	f.SelectSelector = accent.SetString("› ")
	f.MultiSelectSelector = accent.SetString("› ")
	f.SelectedOption = accent
	f.SelectedPrefix = accent.SetString("● ")
	f.UnselectedPrefix = faint.SetString("○ ")
	f.FocusedButton = f.FocusedButton.Background(accent.GetForeground()).Foreground(lipgloss.Color("#1f1206")).Bold(true)
	f.TextInput.Prompt = accent
	f.TextInput.Cursor = accent
	t.Blurred = t.Focused
	t.Blurred.Base = t.Blurred.Base.BorderStyle(lipgloss.HiddenBorder())
	return t
}

// keyboard is the same for all the questions. Where there is something to choose,
// Tab goes to the next option, like an arrow: only Enter answers.
func keyboard() *huh.KeyMap {
	keys := huh.NewDefaultKeyMap()
	keys.Quit.SetKeys("ctrl+c", "esc")
	keys.Confirm.Toggle.SetKeys("h", "l", "right", "left", "tab", "shift+tab")
	keys.Confirm.Toggle.SetHelp("←/→/tab", "change")
	keys.Select.Down.SetKeys(append(keys.Select.Down.Keys(), "tab")...)
	keys.Select.Up.SetKeys(append(keys.Select.Up.Keys(), "shift+tab")...)
	keys.MultiSelect.Down.SetKeys(append(keys.MultiSelect.Down.Keys(), "tab")...)
	keys.MultiSelect.Up.SetKeys(append(keys.MultiSelect.Up.Keys(), "shift+tab")...)
	for _, next := range []*key.Binding{&keys.Confirm.Next, &keys.Select.Next, &keys.MultiSelect.Next} {
		next.SetKeys("enter")
	}
	for _, back := range []*key.Binding{&keys.Confirm.Prev, &keys.Select.Prev, &keys.MultiSelect.Prev} {
		back.SetKeys()
	}
	return keys
}

func ask(fields ...huh.Field) error {
	err := huh.NewForm(huh.NewGroup(fields...)).WithTheme(huh.ThemeFunc(look)).WithKeyMap(keyboard()).WithOutput(os.Stderr).Run()
	if errors.Is(err, huh.ErrUserAborted) {
		return errors.New("cancelled")
	}
	return err
}

// filled refuses an empty answer.
func filled(s string) error {
	if strings.TrimSpace(s) == "" {
		return errors.New("write something, or press Esc to cancel")
	}
	return nil
}

func askPassword(question string) (password string, err error) {
	if !fancy(os.Stdin) || !fancy(os.Stderr) {
		return "", errors.New("a terminal is needed to ask for the password")
	}
	err = ask(huh.NewInput().Title(question).EchoMode(huh.EchoModePassword).Validate(filled).Value(&password))
	return password, err
}

func newPassword(question string) (one string, err error) {
	if !fancy(os.Stdin) || !fancy(os.Stderr) {
		return "", errors.New("a terminal is needed to ask for the password")
	}
	var two string
	err = ask(
		huh.NewInput().Title(question).Description(fmt.Sprintf("At least %d characters.", vault.MinPassword)).
			EchoMode(huh.EchoModePassword).Validate(func(s string) error {
			if len([]rune(s)) < vault.MinPassword {
				return vault.ErrShort
			}
			return nil
		}).Value(&one),
		huh.NewInput().Title("Again").EchoMode(huh.EchoModePassword).Validate(func(s string) error {
			if s != one {
				return errors.New("the two passwords are different")
			}
			return nil
		}).Value(&two),
	)
	return one, err
}

func confirm(question, about, yes string) (ok bool, err error) {
	err = ask(huh.NewConfirm().Title(question).Description(about).Affirmative(yes).Negative("Cancel").Value(&ok))
	return ok, err
}

// options of a list, from what Tab would offer: a value and what it is.
func choices(items []string) (out []huh.Option[string]) {
	width := 0
	for _, i := range items {
		name, _, _ := strings.Cut(i, "\t")
		width = max(width, lipgloss.Width(name))
	}
	for _, i := range items {
		name, about, _ := strings.Cut(i, "\t")
		label := name
		if about != "" {
			label = pad(name, width+2) + about
		}
		out = append(out, huh.NewOption(label, name))
	}
	return out
}

// needs is the first argument of a command, if it cannot be left out.
func needs(c *cobra.Command) string {
	words := strings.Fields(c.Use)
	if len(words) < 2 || strings.HasPrefix(words[1], "[") {
		return ""
	}
	return words[1]
}

// fill asks for what is missing, and then shows the command that says it all.
func (o *options) fill(c *cobra.Command, args []string) ([]string, error) {
	what := needs(c)
	isExec := c.Name() == "exec"
	if what == "" || len(args) > 1 || len(args) == 1 && !isExec || !interactive() {
		return args, nil
	}
	var items []string
	if c.ValidArgsFunction != nil && c.Name() != "set" && c.Name() != "create" { // these can be new names
		items, _ = c.ValidArgsFunction(c, nil, "")
		if len(items) == 0 && len(args) == 0 {
			return nil, errors.New("there is nothing to choose from yet")
		}
	}
	tall := min(len(items)+1, 12)
	var err error
	switch {
	case isExec:
		var on []string
		var command string
		if len(args) == 1 {
			on, err = hostsIn(args[0])
		} else {
			how := "Space chooses, Enter goes on."
			for len(on) == 0 && err == nil {
				err = ask(huh.NewMultiSelect[string]().Title("Where?").Description(how).
					Options(choices(items)...).Height(tall + 2).Value(&on))
				how = "Choose at least one with Space."
			}
		}
		if err == nil {
			err = ask(huh.NewInput().Title("Which command?").Placeholder("uptime").Validate(filled).Value(&command))
		}
		args = []string{strings.Join(on, ","), command}
	case len(items) > 0:
		var one string
		err = ask(huh.NewSelect[string]().Title(c.Short).Options(choices(items)...).Height(tall + 1).Value(&one))
		args = []string{one}
	default:
		var one string
		err = ask(huh.NewInput().Title(c.Short).Prompt("NAME: ").Validate(filled).Value(&one))
		args = []string{one}
	}
	if err != nil {
		return nil, err
	}
	o.asked = true
	line := c.CommandPath() + " " + args[0]
	if isExec {
		line += " -- " + args[1]
	}
	s := aside()
	s.text("%s", s.paint(faint, "$ "+line))
	return args, nil
}
