// Package sdk is what a module of capiops in Go is made of. It has all that is
// the same in every module (reading what the step asks, looking without
// changing, running commands, answering), so a module only has its own rules:
//
//	func main() { sdk.Main(run) }
//
//	func run(r *sdk.Request) error {
//		path := r.Text("path")
//		if _, err := os.Stat(path); err == nil {
//			return nil // it is as it should be
//		}
//		return r.Change("created "+path, func() error { return os.WriteFile(path, nil, 0o644) })
//	}
//
// All that changes something goes inside of Change. That is what makes `--check`
// right without thinking about it: there, Change only says what would be done.
//
// # The contract
//
// A module is a program that runs on the host, once for each step. It gets one
// line on stdin and gives one line on stdout, in JSON:
//
//	{"jsonrpc":"2.0","id":1,"method":"run","params":{"check":false,"params":{"path":"/srv/x"}}}
//	{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"created /srv/x"}}
//	{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the disk is full"}}
//
// Any other line of its output is shown with the step. A module in another
// language does the same without this package.
//
// A program that was built with an older version of this package goes on working
// with a newer capiops, and the other way around. So a field is never taken out
// and never means another thing, and what is new is always optional: both sides
// ignore the fields that they do not know. A module that cannot work without
// something new says it in `needs`, in its module.yaml.
package sdk

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Request is what a step asks.
type Request struct {
	// Check is that nothing can be changed, only looked at. Change already
	// respects it.
	Check bool
	// Exec runs a command and gives what it wrote. A test puts another one here.
	Exec func(name string, args ...string) (string, error)

	params  map[string]string
	changed bool
	said    []string
}

// New makes a request, for a test.
func New(check bool, params map[string]string) *Request {
	return &Request{Check: check, Exec: run, params: params}
}

// Text is an option of the step, or nothing when it was not given.
func (r *Request) Text(name string) string { return r.params[name] }

// List is an option with many values. In the task it is a list, or a text with
// commas.
func (r *Request) List(name string) ([]string, error) {
	text := strings.TrimSpace(r.params[name])
	if strings.HasPrefix(text, "[") {
		var items []any
		dec := json.NewDecoder(strings.NewReader(text))
		dec.UseNumber() // as it was written
		if err := dec.Decode(&items); err != nil {
			return nil, fmt.Errorf("%s: this is not a list: %w", name, err)
		}
		out := make([]string, 0, len(items))
		for _, x := range items {
			out = append(out, strings.TrimSpace(fmt.Sprint(x)))
		}
		return out, nil
	}
	out := strings.Split(text, ",")
	for i := range out {
		out[i] = strings.TrimSpace(out[i])
	}
	if text == "" {
		return nil, nil
	}
	return out, nil
}

// Flag is an option that is true or false. Without it, it is false.
func (r *Request) Flag(name string) (bool, error) {
	switch r.params[name] {
	case "true":
		return true, nil
	case "false", "":
		return false, nil
	}
	return false, fmt.Errorf("%s: use true or false, and not %q", name, r.params[name])
}

// Change does something to the host, and what is how to say it once it is done,
// like "opened 80/tcp". With Check, it only says it.
func (r *Request) Change(what string, do func() error) error {
	if !r.Check {
		if err := do(); err != nil {
			return err
		}
	}
	r.changed = true
	r.Say(what)
	return nil
}

// Say adds something to what is shown next to the step.
func (r *Request) Say(text string) { r.said = append(r.said, text) }

// Run runs a command, whose messages are always in English. One that changes
// something goes inside of Change.
func (r *Request) Run(name string, args ...string) (string, error) { return r.Exec(name, args...) }

// Result is what the step will show.
func (r *Request) Result() (changed bool, message string) {
	return r.changed, strings.Join(r.said, ", ")
}

func run(name string, args ...string) (string, error) {
	var out, bad bytes.Buffer
	c := exec.Command(name, args...)
	c.Env = append(os.Environ(), "LC_ALL=C")
	c.Stdout, c.Stderr = &out, &bad
	err := c.Run()
	if err != nil {
		if said := strings.TrimSpace(bad.String() + "\n" + out.String()); said != "" && !errors.Is(err, exec.ErrNotFound) {
			err = fmt.Errorf("%s: %s", name, said)
		} else {
			err = fmt.Errorf("%s: %w", name, err)
		}
	}
	return out.String(), err
}

type question struct {
	ID     json.RawMessage `json:"id"`
	Params struct {
		Check  bool              `json:"check"`
		Params map[string]string `json:"params"`
	} `json:"params"`
}

type answer struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  *result         `json:"result,omitempty"`
	Error   *failure        `json:"error,omitempty"`
}

type result struct {
	Changed bool   `json:"changed"`
	Message string `json:"message"`
}

type failure struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Main reads the request, does it and answers. It is all that main has.
func Main(do func(*Request) error) {
	if !serve(os.Stdin, os.Stdout, do) {
		os.Exit(1)
	}
}

func serve(in io.Reader, out io.Writer, do func(*Request) error) bool {
	var ask question
	a := answer{Version: "2.0", ID: json.RawMessage("1")}
	err := json.NewDecoder(in).Decode(&ask)
	if err != nil {
		err = fmt.Errorf("this program is a module of capiops, and is started by it: %w", err)
	} else {
		if len(ask.ID) > 0 {
			a.ID = ask.ID
		}
		r := New(ask.Params.Check, ask.Params.Params)
		if err = do(r); err == nil {
			a.Result = &result{}
			a.Result.Changed, a.Result.Message = r.Result()
		}
	}
	if err != nil {
		a.Error = &failure{Code: 1, Message: err.Error()}
	}
	// On a line of its own, whatever the module wrote before.
	line, _ := json.Marshal(a)
	_, wrong := fmt.Fprintf(out, "\n%s\n", line)
	return err == nil && wrong == nil
}
