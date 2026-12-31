// Command conformance tries the example module of an SDK, in any language, with
// the cases of cases.json. docs/en/tasks/module-spec.md says what the example
// does and what the cases have.
//
//	go run ./scripts/conformance ./my-example
//	go run ./scripts/conformance python3 my_example.py
//
// It ends with 0 only when all of them are right.
package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"
)

//go:embed cases.json
var text []byte

// All that the cases have in place of a value that is not always the same.
const (
	dirMark  = "{dir}"  // a new directory, that is empty but for what is in `before`
	longMark = "{long}" // 100,000 letters
)

// patience is for one case. An interpreter can be slow to start.
var patience = 20 * time.Second

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "use: conformance PROGRAM [ARGUMENTS]")
		os.Exit(2)
	}
	bad, err := tryAll(os.Stdout, os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "conformance:", err)
		os.Exit(2)
	}
	if bad > 0 {
		os.Exit(1)
	}
}

type file struct {
	Protocol int
	Cases    []json.RawMessage
}

type test struct {
	Name     string
	Before   map[string]string // the files that are there, by name
	Stdin    json.RawMessage   // an object goes as one line, and a text as it is
	After    map[string]string // the files that have to be there in the end, and no others
	Output   []string          // lines that are not messages
	Progress []any
	Result   map[string]any
	Error    []string // what the message has to have
	Exit     int
}

func tryAll(out io.Writer, program []string) (bad int, err error) {
	var all file
	if err := json.Unmarshal(text, &all); err != nil {
		return 0, err
	}
	if _, err := exec.LookPath(program[0]); err != nil {
		return 0, err
	}
	for _, raw := range all.Cases {
		name, said, err := try(raw, program)
		if err != nil {
			return bad, fmt.Errorf("%s: %w", name, err)
		}
		if len(said) == 0 {
			_, _ = fmt.Fprintf(out, "ok      %s\n", name)
			continue
		}
		bad++
		_, _ = fmt.Fprintf(out, "failed  %s\n", name)
		for _, line := range said {
			_, _ = fmt.Fprintf(out, "        %s\n", brief(line))
		}
	}
	_, _ = fmt.Fprintf(out, "\nprotocol %d: %d right, %d failed\n", all.Protocol, len(all.Cases)-bad, bad)
	return bad, nil
}

// try gives what is wrong. err is of this computer, and not of the program.
func try(raw []byte, program []string) (name string, bad []string, err error) {
	dir, err := os.MkdirTemp("", "conformance-")
	if err != nil {
		return "", nil, err
	}
	defer os.RemoveAll(dir)
	raw = bytes.ReplaceAll(raw, []byte(dirMark), []byte(dir))
	raw = bytes.ReplaceAll(raw, []byte(longMark), bytes.Repeat([]byte("x"), 100_000))
	var c test
	if err := decode(raw, &c); err != nil {
		return "", nil, err
	}
	for name, content := range c.Before {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			return c.Name, nil, err
		}
	}
	in, id, env, err := request(c.Stdin)
	if err != nil {
		return c.Name, nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), patience)
	defer cancel()
	cmd := exec.CommandContext(ctx, program[0], program[1:]...)
	// Only what a program needs to start: what is of this computer stays here.
	for _, name := range []string{"PATH", "HOME", "LANG", "TMPDIR"} {
		if v, ok := os.LookupEnv(name); ok {
			cmd.Env = append(cmd.Env, name+"="+v)
		}
	}
	cmd.Env = append(cmd.Env, env...)
	cmd.WaitDelay = time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(in), &stdout, &stderr
	err = cmd.Run()
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		bad = append(bad, fmt.Sprintf("it did not end in %s", patience))
	case err != nil && !errors.As(err, &exit):
		return c.Name, nil, err
	case cmd.ProcessState.ExitCode() != c.Exit:
		bad = append(bad, fmt.Sprintf("it ended with the code %d, and not %d", cmd.ProcessState.ExitCode(), c.Exit))
	}
	bad = append(bad, c.wrong(stdout.String(), id)...)
	after, err := filesOf(dir)
	if err != nil {
		return c.Name, nil, err
	}
	if len(after)+len(c.After) > 0 && !reflect.DeepEqual(after, c.After) {
		bad = append(bad, fmt.Sprintf("the files are %s, and not %s", show(after), show(c.After)))
	}
	if len(bad) > 0 {
		bad = append(bad, "stdin:  "+strings.TrimSpace(in), "stdout: "+strings.TrimSpace(stdout.String()))
		if said := strings.TrimSpace(stderr.String()); said != "" {
			bad = append(bad, "stderr: "+said)
		}
	}
	return c.Name, bad, nil
}

// request is what goes to stdin, the id that the answer has to have, when it is
// known, and the environment, with the same options, as capiops does it.
func request(raw json.RawMessage) (in string, id any, env []string, err error) {
	if json.Unmarshal(raw, &in) == nil {
		return in, nil, nil, nil
	}
	var line bytes.Buffer
	if err := json.Compact(&line, raw); err != nil {
		return "", nil, nil, err
	}
	var ask struct {
		ID     any
		Params struct {
			Part   string
			Params map[string]string
		}
	}
	if err := decode(raw, &ask); err != nil {
		return "", nil, nil, err
	}
	if ask.Params.Part != "" {
		env = append(env, "CAPIOPS_PART="+ask.Params.Part)
	}
	for name, value := range ask.Params.Params {
		env = append(env, name+"="+value)
	}
	return line.String() + "\n", ask.ID, env, nil
}

// wrong compares what the program wrote with what the case asks.
func (c test) wrong(stdout string, id any) (bad []string) {
	say := func(format string, args ...any) { bad = append(bad, fmt.Sprintf(format, args...)) }
	var output []string
	var progress []any
	answers := 0
	for line := range strings.SplitSeq(stdout, "\n") {
		var m map[string]any
		err := decode([]byte(line), &m)
		if !strings.HasPrefix(line, "{") || err != nil || m["jsonrpc"] != "2.0" {
			output = append(output, line)
			continue
		}
		result, isResult := m["result"].(map[string]any)
		failure, isError := m["error"].(map[string]any)
		switch {
		case m["method"] == "progress":
			if answers > 0 {
				say("there is progress after the answer")
			}
			progress = append(progress, m["params"])
			continue
		case isResult == isError:
			say("this message has to have a result or an error: %s", line)
			continue
		case isResult:
			c.result(result, say)
		case isError:
			c.failure(failure, say)
		}
		answers++
		if id != nil && !reflect.DeepEqual(m["id"], id) {
			say("the id of the answer is %s, and not %s", show(m["id"]), show(id))
		}
	}
	if answers != 1 {
		say("there are %d answers, each on a line of its own, and there has to be 1", answers)
	}
	if len(progress)+len(c.Progress) > 0 && !reflect.DeepEqual(progress, c.Progress) {
		say("the progress is %s, and not %s", show(progress), show(c.Progress))
	}
	for _, line := range c.Output {
		if !slices.Contains(output, line) {
			say("the output does not have the line %s", show(line))
		}
	}
	return bad
}

func (c test) result(got map[string]any, say func(string, ...any)) {
	if c.Result == nil {
		say("it answered with a result, and not with an error")
		return
	}
	// Without them, the message is empty and there is no data.
	got = map[string]any{"changed": got["changed"], "message": got["message"], "data": got["data"]}
	if got["message"] == nil {
		got["message"] = ""
	}
	want := map[string]any{"changed": c.Result["changed"], "message": c.Result["message"], "data": c.Result["data"]}
	for _, r := range []map[string]any{got, want} {
		if data, ok := r["data"].(map[string]any); ok && len(data) == 0 {
			r["data"] = nil
		}
	}
	if !reflect.DeepEqual(got, want) {
		say("the result is %s, and not %s", show(got), show(want))
	}
}

func (c test) failure(got map[string]any, say func(string, ...any)) {
	if c.Error == nil {
		say("it answered with an error, and not with a result")
		return
	}
	code, _ := got["code"].(json.Number)
	if _, err := code.Int64(); err != nil {
		say("the code of the error has to be a whole number")
	}
	message, _ := got["message"].(string)
	if message == "" {
		say("the error has no message")
	}
	for _, part := range c.Error {
		if !strings.Contains(message, part) {
			say("the message of the error is %s, and does not have %s", show(message), show(part))
		}
	}
}

func filesOf(dir string) (map[string]string, error) {
	out := map[string]string{}
	all, err := os.ReadDir(dir)
	for _, f := range all {
		b, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			return nil, err
		}
		out[f.Name()] = string(b)
	}
	return out, err
}

// decode keeps each number as it was written.
func decode(raw []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(into); err != nil {
		return err
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return errors.New("there is more than one value")
	}
	return nil
}

func show(v any) string {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return strings.TrimSpace(out.String())
}

func brief(line string) string {
	if len(line) > 1000 {
		line = strings.ToValidUTF8(line[:1000], "") + " …"
	}
	return strings.ReplaceAll(line, "\n", "\n        ")
}
