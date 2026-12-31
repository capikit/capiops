package main

import (
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/capikit/capiops/pkg/sdk"
)

// findSSH joins all the ports where SSH can be: the one of this connection, the
// ones of the configuration, the ones that systemd opens for it and the ones
// where it is listening. One too many does no harm, and one too few locks
// people out.
func findSSH(r *sdk.Request, proc string, pid int) (s ssh) {
	add := func(text string) {
		if port, err := strconv.Atoi(text); err == nil && port > 0 && port < 65536 && !slices.Contains(s.ports, port) {
			s.ports = append(s.ports, port)
		}
	}
	// sudo takes the variable away, so it is looked for in who started this.
	for range 64 {
		b, _ := os.ReadFile(filepath.Join(proc, strconv.Itoa(pid), "environ"))
		for v := range strings.SplitSeq(string(b), "\x00") {
			value, ok := strings.CutPrefix(v, "SSH_CONNECTION=")
			if f := strings.Fields(value); ok && len(f) == 4 && !s.client.IsValid() {
				add(f[3])
				client, _, _ := strings.Cut(f[0], "%")
				if a, err := netip.ParseAddr(client); err == nil {
					s.client = a.Unmap()
				}
			}
		}
		if pid = parent(proc, pid); pid < 1 {
			break
		}
	}
	// What cannot be asked is not an error: there are the other ways.
	config, _ := r.Run("sshd", "-T")
	for line := range strings.Lines(config) {
		f := strings.Fields(line)
		if len(f) > 1 && f[0] == "port" {
			add(f[1])
		}
		if len(f) > 1 && f[0] == "listenaddress" {
			add(f[1][strings.LastIndex(f[1], ":")+1:])
		}
	}
	for _, unit := range []string{"ssh.socket", "sshd.socket"} {
		out, _ := r.Run("systemctl", "show", unit, "-p", "ActiveState", "-p", "Listen")
		if !strings.Contains(out, "ActiveState=active") {
			continue
		}
		for _, m := range socketPort.FindAllStringSubmatch(out, -1) {
			add(m[1])
		}
	}
	listening, _ := r.Run("ss", "-Hltnp")
	for line := range strings.Lines(listening) {
		if f := strings.Fields(line); strings.Contains(line, `"sshd"`) && len(f) > 3 {
			add(f[3][strings.LastIndex(f[3], ":")+1:])
		}
	}
	slices.Sort(s.ports)
	return s
}

// socketPort is in a line like Listen=[::]:22 (Stream).
var socketPort = regexp.MustCompile(`(?m)^Listen=(?:\S*:)?(\d+) \(Stream\)`)

// parent is in /proc/PID/stat, after the name, which can have anything.
func parent(proc string, pid int) int {
	b, _ := os.ReadFile(filepath.Join(proc, strconv.Itoa(pid), "stat"))
	f := strings.Fields(string(b[strings.LastIndex(string(b), ")")+1:]))
	if len(f) < 2 {
		return 0
	}
	up, _ := strconv.Atoi(f[1])
	return up
}
