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
// For something that exists or not, like a user or a network, Keep does even
// that: the module only says how to find it, create it, change it and delete it.
//
// A module that looks after more than one thing gives Main its Parts.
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
// The request also has "part", when the module has parts. The result can have
// "data", a group of names and values for save_as. Before the answer, lines like
// this one say what it is doing now, and percent is optional:
//
//	{"jsonrpc":"2.0","method":"progress","params":{"message":"downloading","percent":40}}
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
	"runtime/debug"
	"strings"
)

// Request is what a step asks.
type Request struct {
	// Check is that nothing can be changed, only looked at. Change already
	// respects it.
	Check bool
	// Exec runs a command and gives what it wrote. A test puts another one here.
	Exec func(name string, args ...string) (string, error)

	part    string
	params  map[string]string
	changed bool
	said    []string
	data    map[string]any
	out     io.Writer // where the progress goes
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
		if err := decode(strings.NewReader(text), &items); err != nil {
			return nil, fmt.Errorf("%s: this is not a list: %w", name, err)
		}
		out := make([]string, 0, len(items))
		for i, x := range items {
			value, ok := simple(x)
			if !ok {
				return nil, fmt.Errorf("%s: the item %d has to be a simple value, and not a list or a group", name, i+1)
			}
			out = append(out, strings.TrimSpace(value))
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

// Part is the one that the step uses, in a module that has them.
func (r *Request) Part() string { return r.part }

// Return gives something back, for a step with save_as: a text, a number, a list
// or a group. What it can be is in `returns`, in module.yaml.
func (r *Request) Return(name string, value any) {
	if r.data == nil {
		r.data = map[string]any{}
	}
	r.data[name] = value
}

// Returned is what was given to Return, for a test.
func (r *Request) Returned() map[string]any { return r.data }

// Progress says what is being done now, to who is watching. It is for what takes
// a while, and is not kept.
func (r *Request) Progress(text string) { r.progress(text, nil) }

// ProgressOf is the same with how much of it is done, like the bytes of a file.
func (r *Request) ProgressOf(text string, done, total int64) {
	if total <= 0 {
		r.progress(text, nil)
		return
	}
	percent := int(float64(done) / float64(total) * 100)
	r.progress(text, &percent)
}

func (r *Request) progress(text string, percent *int) {
	if r.out == nil {
		return
	}
	line, _ := json.Marshal(notice{Version: "2.0", Method: "progress", Params: progress{text, percent}})
	_, _ = fmt.Fprintf(r.out, "\n%s\n", line)
}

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
	Method string          `json:"method"`
	Params *struct {
		Check  bool              `json:"check"`
		Part   string            `json:"part"`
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
	Changed bool           `json:"changed"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data,omitempty"`
}

type notice struct {
	Version string   `json:"jsonrpc"`
	Method  string   `json:"method"`
	Params  progress `json:"params"`
}

type progress struct {
	Message string `json:"message"`
	Percent *int   `json:"percent,omitempty"`
}

type failure struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Parts are the things that a module looks after, by the names that they have in
// `parts`, in module.yaml.
type Parts map[string]func(*Request) error

// Do does the part that the step uses.
func (p Parts) Do(r *Request) error {
	do, ok := p[r.part]
	if !ok {
		return fmt.Errorf("this module has no part %q", r.part)
	}
	return do(r)
}

// Main reads the request, does it and answers. It is all that main has. It takes
// a function or, for a module with parts, one for each:
//
//	sdk.Main(sdk.Parts{"network": network, "vm": vm})
func Main[T func(*Request) error | Parts](do T) {
	var one func(*Request) error
	switch do := any(do).(type) {
	case Parts:
		one = do.Do
	case func(*Request) error:
		one = do
	}
	if !serve(os.Stdin, os.Stdout, one) {
		os.Exit(1)
	}
}

func serve(in io.Reader, out io.Writer, do func(*Request) error) bool {
	var ask question
	a := answer{Version: "2.0", ID: json.RawMessage("1")}
	err := decode(in, &ask)
	if len(ask.ID) > 0 { // also when something else in it was wrong
		a.ID = ask.ID
	}
	switch {
	case err != nil:
		err = notRequest(err)
	case ask.Method == "":
		err = notRequest(errors.New("it has no `method`"))
	case ask.Method != "run":
		err = fmt.Errorf("this module does not know the method %q, only run", ask.Method)
	case ask.Params == nil:
		err = notRequest(errors.New("it has no `params`"))
	default:
		r := New(ask.Params.Check, ask.Params.Params)
		r.part, r.out = ask.Params.Part, out
		if err = safely(do, r); err == nil {
			a.Result = &result{Data: r.data}
			a.Result.Changed, a.Result.Message = r.Result()
		}
	}
	if err != nil {
		a.Error = &failure{Code: 1, Message: err.Error()}
	}
	// On a line of its own, whatever the module wrote before.
	line, bad := json.Marshal(a)
	if bad != nil { // of what was given to Return
		err = bad
		a.Result, a.Error = nil, &failure{Code: 1, Message: "the answer cannot be written: " + bad.Error()}
		line, _ = json.Marshal(a)
	}
	_, wrong := fmt.Fprintf(out, "\n%s\n", line)
	return err == nil && wrong == nil
}

// notRequest is for who started the program by hand, or wrote what starts it.
func notRequest(why error) error {
	var kind *json.UnmarshalTypeError
	if errors.As(why, &kind) {
		if why = fmt.Errorf("it is a JSON %s, and not an object", kind.Value); kind.Field != "" {
			why = fmt.Errorf("`%s` cannot be a JSON %s", kind.Field, kind.Value)
		}
	}
	return fmt.Errorf("this program is a module of capiops, and is started by it. What came on stdin is not a request: %w", why)
}

// safely gives an error also when the module panics, so that there is always an
// answer. Where it was goes to the output of the step.
func safely(do func(*Request) error, r *Request) (err error) {
	defer func() {
		if x := recover(); x != nil {
			fmt.Fprintf(os.Stderr, "%s", debug.Stack())
			err = fmt.Errorf("the module has a defect and stopped in the middle: %v", x)
		}
	}()
	return do(r)
}

// decode reads only one value, with each number as it was written.
func decode(from io.Reader, into any) error {
	dec := json.NewDecoder(from)
	dec.UseNumber()
	err := dec.Decode(into)
	switch {
	case errors.Is(err, io.EOF):
		return errors.New("it is empty")
	case errors.Is(err, io.ErrUnexpectedEOF):
		return errors.New("the JSON ends in the middle")
	case err != nil:
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("there is something after the end of the JSON")
	}
	return nil
}

// simple is the text of a value of a list or a group. ok is false when it is
// another list or group.
func simple(v any) (text string, ok bool) {
	switch v.(type) {
	case nil:
		return "", true
	case map[string]any, []any:
		return "", false
	}
	return fmt.Sprint(v), true
}
