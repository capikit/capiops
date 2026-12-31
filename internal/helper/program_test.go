package helper

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/proto"
)

// put leaves a program where the ones of before stay.
func put(t *testing.T, dir, code string) (sum, path string) {
	t.Helper()
	b := sha256.Sum256([]byte(code))
	sum = hex.EncodeToString(b[:])
	path = filepath.Join(dir, keptModule+sum)
	if err := os.WriteFile(path, []byte(code), 0o700); err != nil {
		t.Fatal(err)
	}
	return sum, path
}

func contract(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../pkg/sdk/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The other side of the contract that pkg/sdk tests with the same files. A
// module that was built with an SDK of before goes on working.
func TestContractWithModules(t *testing.T) {
	dir := t.TempDir()
	asked := filepath.Join(dir, "asked")
	run := func(answer string) (bool, string, error) {
		sum, _ := put(t, dir, "#!/bin/sh\ncat >"+asked+"\ncat <<'E'\nhello\n"+answer+"E\n")
		s := &session{ctx: t.Context(), kept: dir, check: true}
		changed, detail, output, err := s.program(proto.Step{Exec: &proto.Exec{Programs: map[string]string{runtime.GOARCH: sum}, Params: map[string]string{"path": "/srv/x", "ports": `[80,"443"]`}}})
		if output != "hello" && output != "hello\n" {
			t.Errorf("%q", output)
		}
		return changed, detail, err
	}
	if changed, detail, err := run(contract(t, "answer.json")); !changed || detail != "created /srv/x" || err != nil {
		t.Error(changed, detail, err)
	}
	var got, want any
	b, err := os.ReadFile(asked)
	if err != nil {
		t.Fatal(err)
	}
	if json.Unmarshal(b, &got) != nil || json.Unmarshal([]byte(contract(t, "request.json")), &want) != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%s", b)
	}
	if _, _, err := run(contract(t, "error.json")); err == nil || err.Error() != "the disk is full" {
		t.Error(err)
	}
	newer := strings.Replace(contract(t, "answer.json"), `"changed"`, `"new":[1],"changed"`, 1)
	if changed, _, err := run(newer); !changed || err != nil {
		t.Error("a field that this capiops does not know:", err)
	}
}

// What came later in the contract: a part, data for save_as and progress.
func TestContractOfParts(t *testing.T) {
	dir := t.TempDir()
	asked := filepath.Join(dir, "asked")
	sum, _ := put(t, dir, "#!/bin/sh\ncat >"+asked+"\ncat <<'E'\n"+contract(t, "progress.json")+"hello $CAPIOPS_PART\n"+contract(t, "data_answer.json")+"E\necho \"$CAPIOPS_PART\"\n")
	st := proto.Step{Name: "x", Save: "d#1", SaveName: "d", Exec: &proto.Exec{Part: "disk", Programs: map[string]string{runtime.GOARCH: sum}, Params: map[string]string{"size": "4GB"}}}
	s := &session{ctx: t.Context(), kept: dir, saved: map[string]string{"d#1": "old"}}
	changed, detail, output, err := s.program(st)
	if !changed || detail != "created the disk, saved in d" || output != "hello $CAPIOPS_PART\ndisk" && output != "hello $CAPIOPS_PART\ndisk\n" || err != nil {
		t.Errorf("%v %q %q %v", changed, detail, output, err)
	}
	if got := s.saved["d#1"]; got != `{"path":"/srv/disk","size":4294967296,"used_by":["db"]}` {
		t.Error(got)
	}
	var got, want any
	b, err := os.ReadFile(asked)
	if err != nil || json.Unmarshal(b, &got) != nil || json.Unmarshal([]byte(contract(t, "part_request.json")), &want) != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%s %v", b, err)
	}
	// What --check would change is not known yet.
	s.check = true
	if _, _, _, err := s.program(st); err != nil {
		t.Error(err)
	}
	if v, ok := s.saved["d#1"]; ok {
		t.Error("it kept", v)
	}

	var heard []proto.ModuleProgress
	a := &answer{rest: &tail{}, progress: func(p proto.ModuleProgress) { heard = append(heard, p) }}
	if _, err := a.Write([]byte(contract(t, "progress.json"))); err != nil || len(heard) != 1 || heard[0].Message != "copying" || *heard[0].Percent != 40 {
		t.Error(heard, err)
	}
}

// What docs/en/tasks/module-spec.md says of an answer that is not a good one, or
// that has less than it could.
func TestAnswers(t *testing.T) {
	dir := t.TempDir()
	const good = `{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"done"}}`
	const bad = `{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"the disk is full"}}`
	for _, x := range []struct {
		what, wrote, code     string
		detail, output, wrong string
	}{
		{what: "only what has to be there", wrote: `{"jsonrpc":"2.0","result":{"changed":true}}`},
		{what: "no line ending", wrote: "one\n" + good, detail: "done", output: "one"},
		{what: "a result and a code", wrote: good, code: "3", wrong: "exited with code 3"},
		{what: "an error and no code", wrote: bad, wrong: "the disk is full"},
		{what: "an error and a code", wrote: bad, code: "3", wrong: "the disk is full"},
		{what: "an error and a result", wrote: bad + "\n" + good, wrong: "the disk is full"},
		{what: "only a code", wrote: "why", code: "3", output: "why", wrong: "exited with code 3"},
		{what: "nothing", wrong: "the module ended without an answer"},
		{what: "after a text, in the same line", wrote: "one " + good, output: "one " + good, wrong: "the module ended without an answer"},
		{what: "other JSON", wrote: `{"a":1}` + "\n" + good, detail: "done", output: `{"a":1}`},
		{what: "a message of another kind", wrote: `{"jsonrpc":"2.0","method":"new","params":{}}` + "\n" + good, detail: "done"},
		{what: "a wrong type", wrote: `{"jsonrpc":"2.0","result":{"changed":"yes"}}`, wrong: "the module's answer is wrong"},
		{what: "a wrong progress", wrote: `{"jsonrpc":"2.0","method":"progress","params":{"percent":1.5}}` + "\n" + good, detail: "done"},
		{what: "a line of almost 1 MB", wrote: strings.Replace(good, "done", strings.Repeat("x", 1<<20-100), 1), detail: strings.Repeat("x", 1<<20-100)},
	} {
		answer := filepath.Join(dir, "answer")
		if err := os.WriteFile(answer, []byte(x.wrote), 0o600); err != nil {
			t.Fatal(err)
		}
		if x.code == "" {
			x.code = "0"
		}
		sum, _ := put(t, dir, "#!/bin/sh\ncat "+answer+"\nexit "+x.code+"\n")
		s := &session{ctx: t.Context(), kept: dir}
		changed, detail, output, err := s.program(proto.Step{Exec: &proto.Exec{Programs: map[string]string{runtime.GOARCH: sum}}})
		if x.wrong != "" {
			if err == nil || !strings.HasPrefix(err.Error(), x.wrong) || output != x.output {
				t.Errorf("%s: %q %v", x.what, output, err)
			}
			continue
		}
		if !changed || detail != x.detail || output != x.output || err != nil {
			t.Errorf("%s: %v %.100q %.100q %v", x.what, changed, detail, output, err)
		}
	}
}

func TestKeptPrograms(t *testing.T) {
	dir := t.TempDir()
	s := &session{ctx: t.Context(), kept: dir}
	sum, path := put(t, dir, "one")
	past := time.Now().Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}
	if s.keptProgram(sum) != path {
		t.Error("it is there")
	}
	if info, err := os.Stat(path); err != nil || time.Since(info.ModTime()) > time.Hour {
		t.Error("it was used now", err)
	}
	if err := os.WriteFile(path, []byte("two"), 0o700); err != nil {
		t.Fatal(err)
	}
	if s.keptProgram(sum) != "" {
		t.Error("another content was taken")
	}
	real, at := put(t, t.TempDir(), "three")
	if err := os.Symlink(at, filepath.Join(dir, keptModule+real)); err != nil {
		t.Fatal(err)
	}
	if s.keptProgram(real) != "" {
		t.Error("a link was taken")
	}
	if s.keptProgram("../../x") != "" || (&session{}).keptProgram(sum) != "" {
		t.Error("there is nothing there")
	}

	// A new one takes the place of the wrong one, and what is old goes away.
	_, old := put(t, dir, "old")
	helper := filepath.Join(dir, "helper")
	from := filepath.Join(t.TempDir(), "module")
	if err := os.WriteFile(from, []byte("one"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{old, helper} {
		if err := os.Chtimes(f, past, past); err != nil {
			t.Fatal(err)
		}
	}
	if got := s.keepProgram(sum, from); got != path || s.keptProgram(sum) != path {
		t.Error(got)
	}
	if _, err := os.Stat(old); err == nil {
		t.Error("the old one stayed")
	}
	if _, err := os.Stat(helper); err != nil {
		t.Error("the helper is not of here:", err)
	}
}
