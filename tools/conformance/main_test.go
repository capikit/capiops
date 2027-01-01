package main

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
)

// python is the example with no SDK. Nothing here is only for Go.
const python = "example/example.py"

func cases(t *testing.T) (all []test) {
	t.Helper()
	var f file
	if err := decode(text, &f); err != nil {
		t.Fatal(err)
	}
	for _, raw := range f.Cases {
		var c test
		if err := decode(raw, &c); err != nil {
			t.Fatal(err)
		}
		all = append(all, c)
	}
	return all
}

func right(t *testing.T, program ...string) {
	t.Helper()
	var out strings.Builder
	if bad, err := tryAll(&out, program); bad != 0 || err != nil {
		t.Error(err, out.String())
	}
}

func TestTheGoSDK(t *testing.T) {
	program := filepath.Join(t.TempDir(), "example")
	if said, err := exec.Command("go", "build", "-o", program, "./example/go").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, said)
	}
	right(t, program)
}

func TestWithoutSDK(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("there is no python3 here")
	}
	right(t, python)
}

// Each mistake that is easy to make is found by a case that is about it.
func TestWrongPrograms(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("there is no python3 here")
	}
	code, err := os.ReadFile(python)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct{ what, from, to, found string }{
		{"it changes in --check", "if not check:", "if True:", "check: it says that it would create one"},
		{"it always says that it changed", "return False, \"\", {\"path\"", "return True, \"\", {\"path\"", "file: nothing to do"},
		{"it ends with 0 after an error", "sys.exit(1)", "sys.exit(0)", "file: what the system refuses"},
		{"its id is always 1", `id = request.get("id", 1)`, "pass", "request: the answer has the id"},
		{"the answer is not on its own line", `print("\n" + `, `print(`, "output: what is not a message"},
		{"numbers are written again", "parse_int=str, parse_float=str", "", "options: a map of simple values"},
		{"a text with commas is one text", `text.split(",")`, "[text]", "options: a list written as a text with commas"},
		{"1 KB is 1000 bytes", "* 1024 **", "* 1000 **", "options: the size 1K"},
		{"it stops at the first wrong option", `bad.append(f"{name}`, `raise ValueError(f"{name}`, "options: all that is wrong"},
		{"the progress has no percent", "copying\", percent=40", "copying\"", "output: what is not a message"},
		{"two answers", "    sys.exit(1)", `    say({"id": id, "result": {"changed": False}})` + "\n    sys.exit(1)", "request: a part"},
		{"no answer to an error", "    say({\"id\": id, \"error\"", "    str({\"id\": id, \"error\"", "request: something that is not one"},
		{"it does not look at the method", `if request["method"] != "run":`, "if False:", "request: another method"},
		{"null is a text", "if value is None:", "if False:", "options: null in a list"},
		{"a list inside of a list is taken", "isinstance(value, (list, dict))", "isinstance(value, dict)", "options: a list inside of a list"},
		{"a group inside of a list is taken", "isinstance(value, (list, dict))", "isinstance(value, list)", "options: a group inside of a list"},
		{"no jsonrpc", `{"jsonrpc": "2.0", **message}`, "message", "file: it creates one"},
	} {
		if strings.Count(string(code), x.from) != 1 {
			t.Errorf("%s: the example does not have %q once", x.what, x.from)
			continue
		}
		program := filepath.Join(t.TempDir(), "wrong.py")
		if err := os.WriteFile(program, []byte(strings.Replace(string(code), x.from, x.to, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		if bad, err := tryAll(&out, []string{"python3", program}); bad == 0 || err != nil || !strings.Contains(out.String(), "failed  "+x.found) {
			t.Errorf("%s: %d failed, and %q did not (%v)", x.what, bad, x.found, err)
		}
	}
}

// The same without python3.
func TestProgramsThatOnlyAnswer(t *testing.T) {
	total := len(cases(t))
	for _, script := range []string{
		`echo '{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"done"}}'`,
		`echo '{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"x"}}'`,
		"exit 0",
	} {
		if bad, err := tryAll(io.Discard, []string{"sh", "-c", script}); bad != total || err != nil {
			t.Errorf("%s: %d of %d failed (%v)", script, bad, total, err)
		}
	}
	if _, err := tryAll(io.Discard, []string{"./there-is-no-such-program"}); err == nil {
		t.Error("a program that does not exist")
	}
}

// A program of somebody else has no business with what is in this environment.
func TestOnlyWhatItNeeds(t *testing.T) {
	t.Setenv("SOME_PASSWORD", "x")
	c := `{"name":"x","stdin":{"id":1,"params":{"part":"file","params":{"path":"{dir}/a"}}},"output":["file, ` + "{dir}" + `/a, "],"result":{"changed":false,"message":""}}`
	_, bad, err := try([]byte(c), []string{"sh", "-c", `echo "$CAPIOPS_PART, $path, $SOME_PASSWORD"; echo '{"jsonrpc":"2.0","id":1,"result":{"changed":false}}'`})
	if len(bad) > 0 || err != nil {
		t.Error(bad, err)
	}
}

// The cases have only what capiops could send to the module of module.yaml, and
// all the sizes that pkg/sdk knows.
func TestCases(t *testing.T) {
	about, err := os.ReadFile("example/module.yaml")
	if err != nil {
		t.Fatal(err)
	}
	m, err := project.ReadModule(about)
	if err != nil {
		t.Fatal(err)
	}
	var names, sizes []string
	for _, c := range cases(t) {
		if slices.Contains(names, c.Name) {
			t.Errorf("%s is there twice", c.Name)
		}
		names = append(names, c.Name)
		if (c.Result == nil) == (c.Error == nil) || c.After == nil || (c.Exit == 0) != (c.Result != nil) {
			t.Errorf("%s: it needs `after`, the code, and a result or an error", c.Name)
		}
		var ask struct {
			Params struct {
				Part   string
				Params map[string]string
			}
		}
		if json.Unmarshal(c.Stdin, &ask) != nil {
			continue // a text
		}
		if size := ask.Params.Params["size"]; size != "" {
			sizes = append(sizes, size)
		}
		of := ask.Params.Part
		if of == "" {
			of = "file"
		}
		part, err := m.Part(of)
		if err != nil {
			if !strings.Contains(c.Name, "does not have") {
				t.Errorf("%s: %v", c.Name, err)
			}
			continue
		}
		for option := range ask.Params.Params {
			if _, ok := part.Params[option]; !ok {
				t.Errorf("%s: %s has no option %s", c.Name, of, option)
			}
		}
		if data, ok := c.Result["data"].(map[string]any); ok {
			for name := range data {
				if part.Returns[name] == "" {
					t.Errorf("%s: %s does not return %s", c.Name, of, name)
				}
			}
		}
	}
	known, err := os.ReadFile("../../pkg/sdk/testdata/sizes.json")
	if err != nil {
		t.Fatal(err)
	}
	var all struct {
		Good map[string]int64
		Bad  []string
	}
	if err := json.Unmarshal(known, &all); err != nil {
		t.Fatal(err)
	}
	for size := range all.Good {
		all.Bad = append(all.Bad, size)
	}
	for _, size := range all.Bad {
		if !slices.Contains(sizes, size) {
			t.Errorf("no case has the size %q", size)
		}
	}
}
