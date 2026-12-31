// The module libvirt creates virtual machines and networks with virsh. What it
// makes has a mark, and it never touches what does not have it.
package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/capikit/capiops/pkg/sdk"
)

func main() { sdk.Main(sdk.Parts{"network": network, "vm": vm}) }

// space is the namespace of the mark, in the metadata that libvirt keeps.
const space = "https://github.com/capikit/capiops/modules/libvirt"

// host is the libvirt of the step.
type host struct {
	*sdk.Request
}

func (h host) virsh(args ...string) (string, error) {
	said, err := h.Run("virsh", append([]string{"-q", "-c", h.Text("uri")}, args...)...)
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("there is no virsh here. Install libvirt first: in Ubuntu and Debian, the packages libvirt-daemon-system and libvirt-clients")
	}
	return strings.TrimSpace(said), err
}

// do is for what only has to work.
func (h host) do(args ...string) error {
	_, err := h.virsh(args...)
	return err
}

// names runs a command that gives a name in each line.
func (h host) names(args ...string) ([]string, error) {
	said, err := h.virsh(args...)
	var out []string
	for line := range strings.Lines(said) {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out, err
}

func (h host) read(into any, args ...string) error {
	text, err := h.virsh(args...)
	if err != nil {
		return err
	}
	return xml.Unmarshal([]byte(text), into)
}

// give runs a command of virsh that reads a file, at the place of @.
func (h host) give(content []byte, args ...string) error {
	f, err := os.CreateTemp("", "capiops-libvirt-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(content)
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	args = slices.Clone(args)
	args[slices.Index(args, "@")] = f.Name()
	return h.do(args...)
}

func (h host) giveXML(v any, args ...string) error {
	text, err := xml.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return h.give(text, args...)
}

// unless is for what can only be known after the steps before this one: in
// --check they were not done, so it is said and is not a failure.
func (h host) unless(err error) error {
	if err != nil && h.Check {
		h.Say("for now, " + err.Error())
		return nil
	}
	return err
}

// free is the text of a name that is not an option of virsh.
var free = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func checkName(option, name string) error {
	if !free.MatchString(name) {
		return fmt.Errorf("%s: %q can only have letters, digits, dots, hyphens and underscores, and starts with a letter or a digit", option, name)
	}
	return nil
}

func notMine(what string) error {
	return fmt.Errorf("%s exists and was not made by this module, so it is left as it is", what)
}
