package remote

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"golang.org/x/term"
)

// ssh takes a password only from a terminal or from a helper program
// (SSH_ASKPASS). capiops is its own helper: ssh starts it again with the
// question, and it asks the capiops that started ssh, by its private socket. The
// environment has only where that is.
const (
	envAsk    = "CAPIOPS_ASKPASS"        // the socket
	envPerson = "CAPIOPS_ASKPASS_PERSON" // there is someone in the terminal
)

func (k *keeper) env() []string {
	if k == nil || k.asks == nil {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	return []string{"SSH_ASKPASS=" + exe, "SSH_ASKPASS_REQUIRE=force", envAsk + "=" + filepath.Join(k.dir, asksName)}
}

// answers says what each question of ssh gets, for a host. last is that the ssh of
// that host asks, and not the one of a host on the way, that can have the same
// address with another port.
func (o Options) answers(ctx context.Context, args []string, address string) func(question string, last bool) string {
	host := sync.OnceValue(func() string { return realHost(ctx, args, address) })
	return func(question string, last bool) string {
		password := o.Password
		if !last {
			password = ""
		}
		return answerTo(question, host(), password, o.KeyPassword)
	}
}

// settings are the ones that ssh has for a host, in lines, after reading its files.
func settings(ctx context.Context, args []string, address string) ([]string, error) {
	out, err := exec.CommandContext(ctx, "ssh", append(append([]string{"-G"}, args...), "--", address)...).Output()
	return strings.Split(strings.TrimSpace(string(out)), "\n"), err
}

// realHost asks ssh for the address behind a name of ~/.ssh/config.
func realHost(ctx context.Context, args []string, address string) string {
	lines, err := settings(ctx, args, address)
	if err != nil {
		return address
	}
	for _, line := range lines {
		if host, ok := strings.CutPrefix(line, "hostname "); ok {
			return strings.TrimSpace(host)
		}
	}
	return address
}

// Askpass answers ssh, when this program was started for that.
func Askpass() (code int, asked bool) {
	socket := os.Getenv(envAsk)
	if socket == "" {
		return 0, false
	}
	question := strings.Join(os.Args[1:], " ")
	answer := ask(socket, question)
	if answer == "" && os.Getenv(envPerson) != "" {
		answer = askPerson(question)
	}
	if answer == "" {
		return 1, true
	}
	fmt.Println(answer)
	return 0, true
}

// askPerson shows a question of ssh in the terminal. Its output goes to ssh, so
// it cannot be used for this.
func askPerson(question string) string {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return ""
	}
	defer tty.Close()
	fmt.Fprint(tty, question)
	if strings.Contains(question, "(yes/no") {
		line, _ := bufio.NewReader(tty).ReadString('\n')
		return strings.TrimSpace(line)
	}
	secret, _ := term.ReadPassword(int(tty.Fd()))
	fmt.Fprintln(tty)
	return string(secret)
}

var (
	askKey    = regexp.MustCompile(`^Enter passphrase for (?:key )?(?:'[^'\n]*'|"[^"\n]*"|[^\s'"]+): $`)
	askMethod = regexp.MustCompile(`^[^@()\s]+@([^@()\s']+)'s password: $`)
	askServer = regexp.MustCompile(`^\([^@()\s]+@([^@()\s']+)\) `)
)

// answerTo gives a password only to who it belongs to. Part of a question can
// be written by the server that asks, and one on the way (ProxyJump) can pretend
// to be another. So only the whole questions of ssh itself count, and the ones
// that a server writes, which ssh always starts with (user@host).
func answerTo(question, host, password, keyPassword string) string {
	if m := askServer.FindStringSubmatch(question); m != nil {
		if strings.EqualFold(m[1], host) && strings.Contains(strings.ToLower(question[len(m[0]):]), "password") {
			return password
		}
		return ""
	}
	if askKey.MatchString(question) {
		return keyPassword
	}
	if m := askMethod.FindStringSubmatch(question); m != nil && strings.EqualFold(m[1], host) {
		return password
	}
	return ""
}
