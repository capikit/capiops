package sdk_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/capikit/capiops/pkg/sdk"
)

// setting makes sure that a file has a line. In a module, main is only
// `sdk.Main(setting)`.
func setting(r *sdk.Request) error {
	file, line := r.Text("file"), r.Text("line")
	text, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if string(text) == line+"\n" {
		return nil
	}
	return r.Change("wrote "+line, func() error { return os.WriteFile(file, []byte(line+"\n"), 0o644) })
}

func Example() {
	dir, err := os.MkdirTemp("", "sdk")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "x")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		panic(err)
	}
	// Only looking, for real, and once more.
	for _, check := range []bool{true, false, false} {
		r := sdk.New(check, map[string]string{"file": file, "line": "port=80"})
		if err := setting(r); err != nil {
			panic(err)
		}
		fmt.Println(r.Result())
	}
	// Output:
	// true wrote port=80
	// true wrote port=80
	// false
}
