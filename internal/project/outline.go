package project

import (
	"strings"

	"go.yaml.in/yaml/v3"
)

// Outline is a step in a few words, to show a task without its file.
type Outline struct {
	Name      string `json:"name,omitempty"`
	Module    string `json:"module"`
	About     string `json:"about,omitempty"` // what it is about: the package, the path, the script
	State     string `json:"state,omitempty"`
	If        string `json:"if,omitempty"`
	IfChanged List   `json:"if_changed,omitempty"`
	For       string `json:"for,omitempty"`
	SaveAs    string `json:"save_as,omitempty"`
	Here      bool   `json:"here,omitempty"`
	Once      bool   `json:"once,omitempty"`
	Always    bool   `json:"always,omitempty"`
	TimeLimit string `json:"time_limit,omitempty"`
	Line      int    `json:"line"`
}

// Outline says what the task does, step by step, as it was written.
func (t *Task) Outline() []Outline {
	out := make([]Outline, 0, len(t.Steps))
	for i := range t.Steps {
		s := &t.Steps[i]
		o := Outline{Name: s.Name, Module: s.Module, If: s.If, IfChanged: s.IfChanged, SaveAs: s.SaveAs, Here: s.Here, Once: s.Once, Always: s.Always, TimeLimit: s.TimeLimit, Line: s.Line}
		if s.For != nil {
			o.For = s.For.text
		}
		o.About, o.State = subject(&s.Args)
		out = append(out, o)
	}
	return out
}

func subject(n *yaml.Node) (text, state string) {
	if n.Kind != yaml.MappingNode {
		return written(n), ""
	}
	given := map[string]string{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		given[n.Content[i].Value] = written(n.Content[i+1])
	}
	for _, key := range []string{"name", "path", "to", "url", "script", "command", "from"} {
		if text = given[key]; text != "" {
			break
		}
	}
	return text, given["state"]
}

// written is a value in a line.
func written(n *yaml.Node) string {
	switch n.Kind {
	case yaml.ScalarNode:
		first, more, _ := strings.Cut(strings.TrimSpace(n.Value), "\n")
		if more != "" {
			first += " …"
		}
		return first
	case yaml.SequenceNode:
		var all []string
		for _, c := range n.Content {
			if c.Kind == yaml.ScalarNode {
				all = append(all, c.Value)
			}
		}
		return strings.Join(all, ", ")
	}
	return ""
}
