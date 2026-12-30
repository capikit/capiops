package helper

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/capikit/capiops/internal/proto"
)

// program runs a module that is a program. It reads one JSON-RPC request and
// writes one answer; every other line that it writes is its output.
func (s *session) program(e proto.Exec) (changed bool, detail, output string, err error) {
	sum, ok := e.Programs[runtime.GOARCH]
	if !ok {
		if sum, ok = e.Programs[""]; !ok {
			return false, "", "", fmt.Errorf("the module has no program for %s hosts", runtime.GOARCH)
		}
	}
	dir, err := os.MkdirTemp(s.base, proto.TempPrefix)
	if err != nil {
		return false, "", "", err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "module")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o700)
	if err != nil {
		return false, "", "", err
	}
	content := make([]byte, 256) // its first line
	err = s.fetch(sum, file)
	if err == nil {
		n, _ := file.ReadAt(content, 0)
		content = content[:n]
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return false, "", "", err
	}

	ask, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": proto.MethodRun,
		"params": proto.ModuleRequest{Check: s.check, Params: e.Params},
	})
	if err != nil {
		return false, "", "", err
	}
	out := &tail{}
	said := &answer{rest: out}
	err = execute(s.ctx, e.Env, bytes.NewReader(append(ask, '\n')), said, out, path)
	said.flush()
	output = out.String()
	switch {
	case errors.Is(err, fs.ErrNotExist), said.result == nil && missing(err, content):
		return false, "", output, fmt.Errorf("this host does not have the program that runs the module: %s", firstLine(content))
	case said.err != nil:
		return false, "", output, said.err
	case err != nil:
		return false, "", output, err
	case said.result == nil:
		return false, "", output, errors.New("the module ended without an answer")
	}
	return said.result.Changed, said.result.Message, output, nil
}

// missing is when "env" did not find the language of the module.
func missing(err error, content []byte) bool {
	return err != nil && err.Error() == exitText(127) && strings.Contains(firstLine(content), "/env ")
}

func firstLine(b []byte) string {
	line, _, _ := bytes.Cut(b, []byte("\n"))
	return strings.TrimSpace(strings.TrimPrefix(string(line), "#!"))
}

// answer takes the JSON-RPC answer out of what a program writes.
type answer struct {
	rest   io.Writer
	line   []byte
	result *proto.ModuleResult
	err    error
}

func (a *answer) Write(p []byte) (int, error) {
	for _, part := range bytes.SplitAfter(p, []byte("\n")) {
		a.line = append(a.line, part...)
		if bytes.HasSuffix(part, []byte("\n")) || len(a.line) > 1<<20 {
			a.flush()
		}
	}
	return len(p), nil
}

func (a *answer) flush() {
	line := a.line
	a.line = nil
	var m struct {
		Version string              `json:"jsonrpc"`
		ID      any                 `json:"id"`
		Result  *proto.ModuleResult `json:"result"`
		Error   *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if !bytes.HasPrefix(bytes.TrimSpace(line), []byte("{")) {
		_, _ = a.rest.Write(line)
		return
	}
	err := json.Unmarshal(line, &m)
	switch {
	case m.Version != "2.0":
		_, _ = a.rest.Write(line)
	case err != nil:
		a.err = fmt.Errorf("the module's answer is wrong: %w", err)
	case m.Error != nil:
		a.err = errors.New(m.Error.Message)
	case m.Result != nil:
		a.result = m.Result
	}
}
