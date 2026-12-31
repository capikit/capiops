// Command private looks for personal or server data in what a change adds: the
// lines and the messages of its commits. The command check-private of
// github.com/capikit/checks does most of it. That one lets pass what only looks
// like an e-mail, as git@HOST:shop.git, and here the HOST of those counts too: it
// can be the name of a real server.
//
//	go run ./tools/private origin/main HEAD
//	go run ./tools/private all HEAD   # every commit there is
//
// People call it by the Makefile: make check-private. A line that must stay can
// have "private-check: ignore".
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "use: private BASE HEAD, or private all HEAD")
		os.Exit(2)
	}
	c := exec.Command("go", "run", "github.com/capikit/checks/cmd/check-private", os.Args[1], os.Args[2])
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	if err := errors.Join(c.Run(), hosts(os.Args[1], os.Args[2])); err != nil {
		fmt.Fprintln(os.Stderr, "private:", err)
		os.Exit(1)
	}
}

var (
	address = regexp.MustCompile(`\b(?:git|SECRET-[A-Za-z]+)@((?:[A-Za-z0-9-]+\.)+[A-Za-z]{2,})|@thread\.tacv`)
	// Everybody's, or made up.
	known = regexp.MustCompile(`(?i)^(github\.com|localhost|(.+\.)?example(\.(com|org|net))?|.+\.(test|invalid|local))$`)
)

// hosts refuses the servers of what only looks like an e-mail.
func hosts(base, head string) error {
	lines := []string{"diff", base + "..." + head}
	messages := base + ".." + head
	if base == "all" { // what a later commit took out counts too
		lines, messages = []string{"log", "-p", "--format=", head}, head
	}
	added, err := git(append(lines, "--unified=0", "--no-color", "--", ".", ":(exclude)go.sum", ":(exclude)**/bun.lock")...)
	if err != nil {
		return err
	}
	said, err := git("log", "--format=%B", messages)
	if err != nil {
		return err
	}
	var text []string
	for line := range strings.Lines(added) {
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++ ") && !strings.Contains(line, "private-check: ignore") {
			text = append(text, line[1:])
		}
	}
	if found := find(strings.Join(text, "") + said); len(found) > 0 {
		return fmt.Errorf("servers in the commits: %s. Use one as git.example.com", strings.Join(found, ", "))
	}
	return nil
}

func find(text string) (found []string) {
	for _, m := range address.FindAllStringSubmatch(text, -1) {
		if !known.MatchString(m[1]) && !slices.Contains(found, m[0]) {
			found = append(found, m[0])
		}
	}
	return found
}

func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return string(out), nil
}
