// Package templates has the tasks that come with capiops, as a start for new
// ones. Each .yaml is a normal file of tasks: to add another, only put it here.
package templates

import "embed"

//go:embed *.yaml
var Files embed.FS
