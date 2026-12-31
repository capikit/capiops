package core

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/project/tasktest"
	"github.com/capikit/capiops/internal/proto"
	"github.com/capikit/capiops/internal/remote"
)

// program runs one step with a module of the test, written as a program.
func program(t *testing.T, ctx context.Context, yaml, code, step string, check bool) (*Summary, []proto.Result) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"hosts.yaml":            "hosts: {a: {vars: {cor: verde, x: de fora}}}",
		"tasks/t.yaml":          "hosts: a\nsteps:\n  - " + step + "\n",
		"modules/m/module.yaml": "module: m\nparams: {x: {default: padrão}, senha: {default: \"\"}}\nrun: main\n" + yaml,
		"modules/m/main":        code,
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(tasktest.List(name, text)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := p.Task("t")
	if err != nil {
		t.Fatal(err)
	}
	job, err := Prepare(p, Request{
		Task: tk, Check: check, Remote: remote.Options{Command: local},
		Secret: func(string) (string, error) { return "s3nh4-longa", nil },
	})
	if err != nil {
		return &Summary{Hosts: []HostSummary{{Error: err.Error(), Failed: true}}}, nil
	}
	var got []proto.Result
	sum := job.Run(ctx, func(e Event) {
		if e.Result != nil {
			got = append(got, *e.Result)
		}
	})
	return sum, got
}

func one(t *testing.T, got []proto.Result, status proto.Status, detail, output string) {
	t.Helper()
	if len(got) != 1 || got[0].Status != status || !strings.Contains(got[0].Detail, detail) || got[0].Output != output {
		t.Errorf("%+v", got)
	}
}

const answerOK = `echo '{"jsonrpc":"2.0","id":1,"result":{"changed":true,"message":"feito"}}'` + "\n"

func TestProgram(t *testing.T) {
	_, got := program(t, t.Context(), "", "#!/bin/sh\necho \"$x $cor\"; "+answerOK, "module.m: {x: dado}", false)
	one(t, got, proto.Changed, "feito", "dado verde")

	// The condition is of who uses the module, so it sees the variables of outside.
	_, got = program(t, t.Context(), "", "#!/bin/sh\necho \"$x\"; "+answerOK, "{module.m: {x: dado}, if: 'test \"${{ x }}\" = \"de fora\"'}", false)
	one(t, got, proto.Changed, "feito", "dado")

	// What is of the task has to be given.
	show := "#!/bin/sh\necho \"$x $cor [$mine$kept$i]\"; " + answerOK
	_, got = program(t, t.Context(), "", show, "{run: echo 1, save_as: kept}\n  - {for: 'i in [9]', module.m: {x: 'a${{ saved.kept }}${{ i }}${{ mine }}'}}\nvars: {mine: 7}", false)
	if len(got) == 2 {
		got = got[1:]
	}
	one(t, got, proto.Changed, "feito", "a197 verde []")

	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	python := `#!/usr/bin/env python3
import json, sys
ask = json.load(sys.stdin)
p = ask["params"]
print("senha", p["params"]["senha"], file=sys.stderr)
print(json.dumps({"jsonrpc": "2.0", "id": ask["id"], "result": {"changed": p["check"], "message": p["params"]["x"]}}))
`
	_, got = program(t, t.Context(), "", python, "module.m: {senha: '${{ vault.s }}'}", false)
	one(t, got, proto.OK, "padrão", "senha ***")
	_, got = program(t, t.Context(), "check: true\n", python, "module.m: {senha: '${{ vault.s }}'}", true)
	one(t, got, proto.Changed, "padrão", "senha ***")
	// Without check: true it is never run by --check.
	_, got = program(t, t.Context(), "", python, "module.m:", true)
	one(t, got, proto.Unknown, "", "")
}

// A module in shell can have parts, say what it is doing and give something back,
// with nothing of Go: pkg/sdk is only one way of doing it.
func TestPartsInShell(t *testing.T) {
	const yaml = "check: true\nparts:\n  disk: {params: {size: {type: size}}, returns: {path: where it is}}\n  tape:\n"
	const code = `#!/bin/sh
echo '{"jsonrpc":"2.0","method":"progress","params":{"message":"copying"}}'
changed=true; [ "$CAPIOPS_PART" = tape ] && changed=false
echo "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":$changed,\"message\":\"$CAPIOPS_PART $size\",\"data\":{\"path\":\"/srv/$x\"}}}"
`
	step := "{module.m.disk: {size: 4GB, x: one}, save_as: d}\n  - run: echo ${{ saved.d.path }}"
	_, got := program(t, t.Context(), yaml, code, step, false)
	if len(got) != 2 || got[0].Status != proto.Changed || got[0].Detail != "disk 4GB, saved in d" || got[0].Module != "module.m.disk" || strings.TrimSpace(got[1].Output) != "/srv/one" {
		t.Errorf("%+v", got)
	}
	_, got = program(t, t.Context(), yaml, code, step, true)
	if len(got) != 2 || got[0].Status != proto.Changed || got[1].Status != proto.Unknown {
		t.Errorf("%+v", got)
	}
	_, got = program(t, t.Context(), yaml, code, "module.m.tape:", false)
	one(t, got, proto.OK, "tape", "")
	for step, want := range map[string]string{
		"module.m:":                               "write module.m.disk or module.m.tape",
		"module.m.other:":                         `no part "other"`,
		"module.m.disk: {size: 4}":                "a size with its unit",
		"{module.m.tape: , save_as: v}":           "returns nothing",
		"module.m.disk: {size: '${{ vault.s }}'}": "size has to be a size with its unit, like 512MB or 4GB",
	} {
		sum, _ := program(t, t.Context(), yaml, code, step, false)
		if h := sum.Hosts[0]; !h.Failed || !strings.Contains(h.Error, want) || strings.Contains(h.Error, "s3nh4") {
			t.Errorf("%s: %+v", step, h)
		}
	}
}

func TestProgramFails(t *testing.T) {
	for code, want := range map[string]string{
		"#!/bin/sh\nexit 0":                 "without an answer",
		"#!/bin/sh\nexit 4":                 "code 4",
		"#!/bin/sh\n" + answerOK + "exit 4": "code 4",
		"#!/bin/sh\necho '{\"jsonrpc\":\"2.0\",\"id\":1,\"error\":{\"code\":1,\"message\":\"não deu\"}}'; exit 1": "não deu",
		"#!/bin/sh\necho '{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":\"sim\"}}'":                       "is wrong",
		"#!/usr/bin/env linguagem-nenhuma\n": "linguagem-nenhuma",
		"#!/nao/existe -x\n":                 "/nao/existe",
		"echo oi":                            "must start",
		"#!/bin/sh\r\necho\r\n":              "Windows",
	} {
		sum, _ := program(t, t.Context(), "", code, "module.m:", false)
		if h := sum.Hosts[0]; !h.Failed || !strings.Contains(h.Error, want) {
			t.Errorf("%q: %+v", code, h)
		}
	}
	nothingLeft(t)
}

func TestProgramInterrupted(t *testing.T) {
	alive := filepath.Join(t.TempDir(), "vivo")
	ctx, cancel := context.WithTimeout(t.Context(), 1500*time.Millisecond)
	defer cancel()
	sum, _ := program(t, ctx, "", "#!/bin/sh\nwhile true; do date +%N > "+alive+"; sleep 0.1; done\n", "module.m:", false)
	if h := sum.Hosts[0]; h.Failed || !h.Stopped || h.Error != "interrupted" {
		t.Errorf("%+v", sum.Hosts[0])
	}
	time.Sleep(500 * time.Millisecond)
	first, err := os.ReadFile(alive)
	time.Sleep(300 * time.Millisecond)
	if second, _ := os.ReadFile(alive); err != nil || string(first) != string(second) {
		t.Error("the module is still running", err)
	}
	nothingLeft(t)
}

// nothingLeft waits a little: the directory can be of another test, that runs at
// the same time and has not finished with it.
func nothingLeft(t *testing.T) {
	t.Helper()
	var left []string
	for range 50 {
		if left, _ = filepath.Glob(filepath.Join(os.TempDir(), proto.TempPrefix+"*")); len(left) == 0 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("left on the server:", left)
}
