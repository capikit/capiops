package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/theory/jsonpath"
	"go.yaml.in/yaml/v3"
)

// How a command writes what it found. Without a choice, a person in a terminal
// gets pretty, and a pipe or a file gets text. The data of json, yaml and
// jsonpath have the names that the API gives them.
const (
	pretty = "pretty"
	text   = "text"
	asJSON = "json"
	asYAML = "yaml"
	asPath = "jsonpath"
)

var formats = []string{
	pretty + "\tcolours and frames, the usual one in a terminal",
	text + "\tplain columns, the usual one in a pipe or a file",
	asJSON + "\tall the data",
	asYAML + "\tall the data",
	asPath + "=\tonly a part of the data, like jsonpath='$[*].name'",
}

// noFormats are the commands that do not take -o, and why. All the others do, also
// the ones that will come.
var noFormats = map[string]string{
	"ssh":              "it is a terminal in another computer",
	"mcp":              "it talks to a program already",
	"lsp":              "it talks to an editor already",
	"completion":       "it writes a file for the shell",
	"server":           "it is for who is in that computer, and shows what systemd says",
	"key create":       "it shows a key, which is never in the data",
	"user create":      "it shows a code, which is never in the data",
	"user invite":      "it shows a code, which is never in the data",
	"approval approve": "only a person approves",
}

// output is the value of -o.
type output struct {
	kind string // empty: what is best for where it goes
	path *jsonpath.Path
	said string
}

func (f *output) String() string { return f.said }
func (f *output) Type() string   { return "format" }

func (f *output) Set(s string) error {
	kind, path, has := strings.Cut(s, "=")
	out := output{kind: kind, said: s}
	switch {
	case kind == asPath && path != "":
		// As kubectl writes it too, with { } around and without the $.
		if in, ok := strings.CutPrefix(path, "{"); ok {
			path = strings.TrimSuffix(in, "}")
		}
		if !strings.HasPrefix(path, "$") {
			path = "$" + path
		}
		var err error
		if out.path, err = jsonpath.Parse(path); err != nil {
			return err
		}
	case kind == asPath:
		return errors.New("say which part, as in jsonpath='$[*].name'")
	case has || kind != pretty && kind != text && kind != asJSON && kind != asYAML:
		return errors.New("use pretty, text, json, yaml or jsonpath='$[*].name'")
	}
	*f = out
	return nil
}

func (o *options) formats(root *cobra.Command) {
	var all func(*cobra.Command, string)
	all = func(c *cobra.Command, path string) {
		if _, no := noFormats[path]; no {
			return
		}
		for _, x := range c.Commands() {
			all(x, strings.TrimSpace(path+" "+x.Name()))
		}
		if path == "" || !c.Runnable() || c.HasSubCommands() && path != "update" {
			return
		}
		c.Flags().VarP(&o.output, "output", "o", "how to write it: pretty, text, json, yaml or jsonpath=EXPRESSION")
		_ = c.RegisterFlagCompletionFunc("output", cobra.FixedCompletions(formats, cobra.ShellCompDirectiveNoFileComp|cobra.ShellCompDirectiveNoSpace))
	}
	all(root, "")
}

// noFormat says why a command does not take -o, when that is what err is about.
func noFormat(c *cobra.Command, err error) string {
	var unknown *pflag.NotExistError
	if !errors.As(err, &unknown) || unknown.GetSpecifiedName() != "o" && unknown.GetSpecifiedName() != "output" {
		return ""
	}
	if c.HasSubCommands() {
		return fmt.Sprintf("-o goes in one of the commands of `%s`: see them with `%[1]s --help`", c.CommandPath())
	}
	_, path, _ := strings.Cut(c.CommandPath(), " ")
	for ; path != ""; path = path[:max(strings.LastIndex(path, " "), 0)] {
		if why := noFormats[path]; why != "" {
			return fmt.Sprintf("`%s` does not take -o: %s", c.CommandPath(), why)
		}
	}
	return ""
}

// data says whether another program asked for the data, and not for a text.
func (o *options) data() bool {
	return o.output.kind == asJSON || o.output.kind == asYAML || o.output.kind == asPath
}

// pretty says whether the output is for a person to look at.
func (o *options) pretty() bool {
	if o.output.kind == "" {
		return fancy(os.Stdout)
	}
	return o.output.kind == pretty
}

func (o *options) paint(style lipgloss.Style, s string) string {
	if !o.pretty() {
		return s
	}
	return paint(os.Stdout, style, s)
}

// list shows rows, whose first one is the header, or the data behind them.
func (o *options) list(data any, rows [][]string, empty string) error {
	if o.data() {
		return o.write(data)
	}
	if o.pretty() && len(rows) == 1 && empty != "" {
		o.say().text("%s", empty)
		return nil
	}
	showTable(os.Stdout, o.pretty(), rows)
	return nil
}

// write gives the data in the format that was asked for.
func (o *options) write(data any) error {
	out, err := o.output.encode(data)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(out)
	return err
}

func (f *output) encode(data any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		return nil, err
	}
	switch f.kind {
	case asYAML:
		// From the JSON, to have the same names in the same order.
		var all yaml.Node
		if err := yaml.Unmarshal(b.Bytes(), &all); err != nil {
			return nil, err
		}
		plain(&all)
		var out bytes.Buffer
		enc := yaml.NewEncoder(&out)
		enc.SetIndent(2)
		err := errors.Join(enc.Encode(&all), enc.Close())
		return out.Bytes(), err
	case asPath:
		var all any
		if err := json.Unmarshal(b.Bytes(), &all); err != nil {
			return nil, err
		}
		b.Reset()
		for _, x := range f.path.Select(all) {
			if s, ok := x.(string); ok { // as it is, for the shell
				fmt.Fprintln(&b, s)
				continue
			}
			enc := json.NewEncoder(&b)
			enc.SetEscapeHTML(false)
			if err := enc.Encode(x); err != nil {
				return nil, err
			}
		}
	}
	return b.Bytes(), nil
}

// plain takes away the quotes and braces of JSON. What needs quotes keeps them,
// and an empty list has nowhere else to go.
func plain(n *yaml.Node) {
	if n.Kind == yaml.ScalarNode || len(n.Content) > 0 {
		n.Style = 0
	}
	switch strings.ToLower(n.Value) {
	case "y", "n", "yes", "no", "on", "off": // true or false for many readers
		n.Style = yaml.DoubleQuotedStyle
	}
	for _, x := range n.Content {
		plain(x)
	}
}
