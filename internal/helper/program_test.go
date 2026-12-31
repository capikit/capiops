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
		changed, detail, output, err := s.program(proto.Exec{Programs: map[string]string{runtime.GOARCH: sum}, Params: map[string]string{"path": "/srv/x", "ports": `[80,"443"]`}})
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

func TestKeptPrograms(t *testing.T) {
	dir := t.TempDir()
	s := &session{kept: dir}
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
