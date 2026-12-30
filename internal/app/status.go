package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/capikit/capiops/internal/config"
)

// Status is where things are.
type Status struct {
	Program  string `json:"program"`
	Data     string `json:"data"`
	Settings string `json:"settings"` // the file, that can be missing: then all are the defaults
	Written  bool   `json:"settings_written"`
	// SSHKey is the public one of a server, for the authorized_keys of the hosts.
	SSHKey string `json:"ssh_key,omitempty"`
}

func (h *Home) Status(context.Context) (Status, error) { return StatusOf(h.Dir, h.Conf) }

// StatusOf is also for before there is a home.
func StatusOf(dir, conf string) (Status, error) {
	s := Status{Data: dir, Settings: filepath.Join(conf, config.File)}
	_, err := os.Stat(s.Settings)
	s.Written = err == nil
	s.Program, err = program()
	return s, err
}

// program is this one, by the name that the person types when that is a link.
func program() (string, error) {
	me, err := os.Executable()
	if err != nil {
		return "", err
	}
	typed, err := exec.LookPath(filepath.Base(me))
	if err != nil {
		return me, nil
	}
	a, err := os.Stat(typed)
	b, other := os.Stat(me)
	if err == nil && other == nil && os.SameFile(a, b) {
		return typed, nil
	}
	return me, nil
}
