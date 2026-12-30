// Package docs has the guides, for who asks for them inside the program.
package docs

import "embed"

//go:embed *.md
var FS embed.FS
