// Package docs has the guides, for who asks for them inside the program.
package docs

import (
	"embed"
	"io/fs"
	"path"
)

//go:embed en
var guides embed.FS

// Guide is the text of a guide in English, by its name, like tasks.
func Guide(name string) (string, error) {
	found, err := fs.Glob(guides, "en/*/"+name+".md")
	if err != nil {
		return "", err
	}
	at := path.Join("en", name+".md")
	if len(found) > 0 {
		at = found[0]
	}
	text, err := guides.ReadFile(at)
	return string(text), err
}
