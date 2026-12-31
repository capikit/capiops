// The example module with pkg/sdk.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/capikit/capiops/pkg/sdk"
)

func main() {
	// The cases also try a module without parts: there it is the one of file.
	sdk.Main(sdk.Parts{"": file, "file": file, "options": options, "talk": talk})
}

func file(r *sdk.Request) error {
	path, text := r.Text("path"), r.Text("text")
	r.Return("path", path)
	now, err := os.ReadFile(path)
	exists := err == nil
	write := func() error { return os.WriteFile(path, []byte(text), 0o644) }
	switch {
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return err
	case r.Text("state") == "absent" && exists:
		return r.Change("deleted "+path, func() error { return os.Remove(path) })
	case r.Text("state") == "absent" || exists && string(now) == text:
		return nil
	case exists:
		return r.Change("changed "+path, write)
	}
	return r.Change("created "+path, write)
}

func options(r *sdk.Request) error {
	var got struct {
		Text   *string           `sdk:"text"`
		Number *int              `sdk:"number"`
		Flag   *bool             `sdk:"flag"`
		Size   *sdk.Size         `sdk:"size"`
		List   []string          `sdk:"list"`
		Map    map[string]string `sdk:"map"`
	}
	if err := r.Options(&got); err != nil {
		return err
	}
	for name, value := range map[string]any{"text": got.Text, "number": got.Number, "flag": got.Flag, "size": got.Size, "list": got.List, "map": got.Map} {
		if r.Text(name) != "" {
			r.Return(name, value)
		}
	}
	return nil
}

func talk(r *sdk.Request) error {
	fmt.Print(r.Text("say"))
	r.ProgressOf("copying", 40, 100)
	r.Progress("almost done")
	if why := r.Text("fail"); why != "" {
		return errors.New(why)
	}
	return nil
}
