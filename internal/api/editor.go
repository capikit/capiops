package api

import (
	"net/http"

	"github.com/capikit/capiops/internal/app"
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

// editor has the same help that `cops lsp` gives to an editor.
func (s *server) editor() {
	on := s.on
	open := func(r *http.Request) (in Open, secrets []secret.About, err error) {
		a := at(r)
		if err = read(r, &in); err != nil {
			return in, nil, err
		}
		if err = project.Editable(a.Dir, in.File); err != nil {
			return in, nil, app.Invalid(err)
		}
		secrets, err = a.SecretsKnown(r.Context())
		return in, secrets, err
	}
	// cursor is the place of the cursor, or nil when the text has no such line.
	cursor := func(r *http.Request) (f *lang.File, row, col int, err error) {
		in, secrets, err := open(r)
		if err != nil {
			return nil, 0, 0, err
		}
		f = lang.Open(at(r).Dir, in.File, in.Text, secrets)
		if in.Line < 1 || in.Line > len(f.Lines) {
			return nil, 0, 0, nil
		}
		row = in.Line - 1
		return f, row, lang.BytesOf(f.Lines[row], in.Column), nil
	}
	on("POST /projects/{project}/editor/problems", func(r *http.Request) (any, error) {
		in, secrets, err := open(r)
		if err != nil {
			return nil, err
		}
		return append([]project.Problem{}, project.Problems(at(r).Dir, in.File, in.Text, secrets)...), nil
	})
	on("POST /projects/{project}/editor/complete", func(r *http.Request) (any, error) {
		out := []Suggestion{}
		f, row, col, err := cursor(r)
		if f == nil {
			return out, err
		}
		line := f.Lines[row]
		for _, i := range f.Complete(row, col) {
			out = append(out, Suggestion{Label: i.Label, Filter: i.Filter, Detail: i.Detail, Kind: kinds[i.Kind], Source: i.Source, Insert: i.Insert,
				From: lang.UnitsOf(line, col-i.Replace), To: lang.UnitsOf(line, col+i.After)})
		}
		return out, nil
	})
	on("POST /projects/{project}/editor/help", func(r *http.Request) (any, error) {
		f, row, col, err := cursor(r)
		if f == nil {
			return Help{}, err
		}
		text, from, to := f.Hover(row, col)
		return Help{Text: text, From: lang.UnitsOf(f.Lines[row], from), To: lang.UnitsOf(f.Lines[row], to)}, nil
	})
}
