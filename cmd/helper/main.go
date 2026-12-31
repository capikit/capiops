// Command helper runs on the server for the length of one execution.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/capikit/capiops/internal/helper"
	"github.com/capikit/capiops/internal/proto"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "probe" {
		return // the bootstrap script only wants to know that this file can run here
	}
	syscall.Umask(0o022) // the one of the bootstrap is only to protect this program
	base, kept := removeSelf()
	fmt.Println(proto.Ready)
	helper.Serve(os.Stdin, os.Stdout, base, kept)
}

// removeSelf deletes the program while it runs, which Linux allows, so nothing
// stays on the server even when the connection drops, unless it is the one that
// is kept for the next time: then it also returns its folder, for what else can
// be kept. base is the folder around it, where programs can run.
func removeSelf() (base, kept string) {
	exe, err := os.Executable()
	if err != nil {
		return "", ""
	}
	dir := filepath.Dir(exe)
	if strings.HasPrefix(filepath.Base(dir), proto.TempPrefix) {
		_ = os.Remove(exe)
		_ = os.Remove(dir)
	}
	if strings.HasPrefix(filepath.Base(dir), proto.KeepPrefix) {
		kept = dir
	}
	return filepath.Dir(dir), kept
}
