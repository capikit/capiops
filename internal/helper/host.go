package helper

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/capikit/capiops/internal/proto"
)

func (s *session) hostname(h proto.Hostname) (changed bool, detail, output string, err error) {
	now, err := os.Hostname()
	if err != nil {
		return false, "", "", err
	}
	saved, _ := os.ReadFile("/etc/hostname")
	if now == h.Name && strings.TrimSpace(string(saved)) == h.Name {
		return false, "", "", nil
	}
	detail = now + " → " + h.Name
	if s.check {
		return true, detail, "", nil
	}
	if _, err := os.Stat("/run/systemd/system"); err == nil {
		if _, err := exec.LookPath("hostnamectl"); err == nil {
			// It fails without D-Bus, or in a container. Then the direct way may work.
			if output, err = command(s.ctx, nil, "hostnamectl", "set-hostname", h.Name); err == nil {
				return true, detail, output, nil
			}
		}
	}
	if err := os.WriteFile("/etc/hostname", []byte(h.Name+"\n"), 0o644); err != nil {
		return false, "", output, err
	}
	return true, detail, "", syscall.Sethostname([]byte(h.Name))
}

func (s *session) wait(w proto.Wait) (detail, output string, err error) {
	limit := time.Duration(w.Seconds) * time.Second
	start := time.Now()
	for {
		switch {
		case w.Port > 0:
			var c net.Conn
			if c, err = (&net.Dialer{Timeout: 2 * time.Second}).DialContext(s.ctx, "tcp", net.JoinHostPort(w.Address, strconv.Itoa(w.Port))); err == nil {
				err = c.Close()
			}
		case w.URL != "":
			var res *http.Response
			if res, err = s.request(proto.HTTP{URL: w.URL, Method: "GET", Seconds: 5}); err == nil {
				_ = res.Body.Close()
				if !right(proto.HTTP{}, res.StatusCode) {
					err = wrong(res.StatusCode)
				}
			}
		default:
			_, err = os.Stat(w.Path)
		}
		waited := time.Since(start)
		if err == nil {
			if waited < time.Second {
				return "ready", "", nil
			}
			return "ready after " + waited.Round(time.Second).String(), "", nil
		}
		if waited >= limit {
			return "", output, fmt.Errorf("not ready after %s: %w", limit, err)
		}
		select {
		case <-s.ctx.Done():
			return "", "", errors.New("connection closed")
		case <-time.After(500 * time.Millisecond):
		}
	}
}
