package app

import (
	"context"

	"github.com/capikit/capiops/internal/lang"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/secret"
)

// Open is a file that somebody is editing, with a text that was not saved yet.
type Open struct {
	File string `json:"file"`
	Text string `json:"text"`
	// Where the cursor is. Lines count from 1, and columns from 0, in UTF-16
	// units, as in a browser.
	Line   int `json:"line,omitempty"`
	Column int `json:"column,omitempty"`
}

// Suggestion takes the place of what is between From and To in the line.
type Suggestion struct {
	Label  string `json:"label"`
	Filter string `json:"filter,omitempty"` // what is compared with what was typed, if not the label
	Detail string `json:"detail,omitempty"`
	Kind   string `json:"kind"`
	Source string `json:"source,omitempty"` // of a module: built in, or of this project
	Insert string `json:"insert"`           // $0 is where the cursor goes; \\, \$ and \} are the characters
	From   int    `json:"from"`
	To     int    `json:"to"`
}

// Help is about what is between From and To in the line, in Markdown.
type Help struct {
	Text string `json:"text"`
	From int    `json:"from"`
	To   int    `json:"to"`
}

var kinds = map[lang.Kind]string{
	lang.Option: "option", lang.Module: "module", lang.Value: "value",
	lang.Variable: "variable", lang.Host: "host", lang.FileName: "file",
}

// open is a text of a file of the project, with the secrets that it can name.
func (a *App) open(ctx context.Context, o Open) ([]secret.About, error) {
	if err := project.Editable(a.Dir, o.File); err != nil {
		return nil, Invalid(err)
	}
	return a.SecretsKnown(ctx)
}

// cursor is the place of the cursor, or nil when the text has no such line.
func (a *App) cursor(ctx context.Context, o Open) (f *lang.File, row, col int, err error) {
	secrets, err := a.open(ctx, o)
	if err != nil {
		return nil, 0, 0, err
	}
	f = lang.Open(a.Dir, o.File, o.Text, secrets)
	if o.Line < 1 || o.Line > len(f.Lines) {
		return nil, 0, 0, nil
	}
	row = o.Line - 1
	return f, row, lang.BytesOf(f.Lines[row], o.Column), nil
}

// problems are the mistakes of a text that was not saved yet.
func (a *App) problems(ctx context.Context, o Open) ([]project.Problem, error) {
	secrets, err := a.open(ctx, o)
	if err != nil {
		return nil, err
	}
	return append([]project.Problem{}, project.Problems(a.Dir, o.File, o.Text, secrets)...), nil
}

func (a *App) complete(ctx context.Context, o Open) ([]Suggestion, error) {
	out := []Suggestion{}
	f, row, col, err := a.cursor(ctx, o)
	if f == nil {
		return out, err
	}
	line := f.Lines[row]
	for _, i := range f.Complete(row, col) {
		out = append(out, Suggestion{Label: i.Label, Filter: i.Filter, Detail: i.Detail, Kind: kinds[i.Kind], Source: i.Source, Insert: i.Insert,
			From: lang.UnitsOf(line, col-i.Replace), To: lang.UnitsOf(line, col+i.After)})
	}
	return out, nil
}

func (a *App) help(ctx context.Context, o Open) (Help, error) {
	f, row, col, err := a.cursor(ctx, o)
	if f == nil {
		return Help{}, err
	}
	text, from, to := f.Hover(row, col)
	return Help{Text: text, From: lang.UnitsOf(f.Lines[row], from), To: lang.UnitsOf(f.Lines[row], to)}, nil
}
