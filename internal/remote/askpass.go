package remote

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"golang.org/x/term"
)

// ssh takes a password only from a terminal or from a helper program
// (SSH_ASKPASS). capiops is its own helper: ssh starts it again with the
// question, and it answers from the environment that only that ssh received.
const (
	envAsk         = "CAPIOPS_ASKPASS"
	envHost        = "CAPIOPS_ASKPASS_HOST"
	envPassword    = "CAPIOPS_ASKPASS_PASSWORD"
	envKeyPassword = "CAPIOPS_ASKPASS_KEY"
	envPerson      = "CAPIOPS_ASKPASS_PERSON" // there is someone in the terminal
)

func askpassEnv(ctx context.Context, args []string, address string, o Options) []string {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	return []string{
		"SSH_ASKPASS=" + exe, "SSH_ASKPASS_REQUIRE=force", envAsk + "=1",
		envHost + "=" + realHost(ctx, args, address),
		envPassword + "=" + o.Password, envKeyPassword + "=" + o.KeyPassword,
	}
}

// realHost asks ssh for the address behind a name of ~/.ssh/config.
func realHost(ctx context.Context, args []string, address string) string {
	out, err := exec.CommandContext(ctx, "ssh", append(append([]string{"-G"}, args...), "--", address)...).Output()
	if err != nil {
		return address
	}
	for line := range strings.Lines(string(out)) {
		if host, ok := strings.CutPrefix(line, "hostname "); ok {
			return strings.TrimSpace(host)
		}
	}
	return address
}

// Askpass answers ssh, when this program was started for that.
func Askpass() (code int, asked bool) {
	if os.Getenv(envAsk) == "" {
		return 0, false
	}
	answer := answerTo(strings.Join(os.Args[1:], " "), os.Getenv(envHost), os.Getenv(envPassword), os.Getenv(envKeyPassword))
	if answer == "" && os.Getenv(envPerson) != "" {
		answer = askPerson(strings.Join(os.Args[1:], " "))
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
