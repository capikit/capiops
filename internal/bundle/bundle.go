// Package bundle holds the helper programs that are sent to the servers.
package bundle

import (
	"embed"
	"fmt"
)

//go:embed all:bin
var files embed.FS

// Helper returns the helper for what `uname -s` and `uname -m` answered.
func Helper(system, machine string) ([]byte, error) {
	if system != "Linux" {
		return nil, fmt.Errorf("the host runs %s, and capiops only manages Linux", system)
	}
	arch := map[string]string{"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}[machine]
	if arch == "" {
		return nil, fmt.Errorf("processor %s is not supported (only amd64 and arm64)", machine)
	}
	b, err := files.ReadFile("bin/helper-linux-" + arch)
	if err != nil {
		return nil, fmt.Errorf("this capiops was built without the helper for %s: use `make build`", arch)
	}
	return b, nil
}
