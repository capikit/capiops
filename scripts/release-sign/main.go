// Command release-sign signs the sums of a release, on the computer of who owns
// them. The private key is encrypted with a password and never goes to GitHub.
// It is the one of the whole family: ~/.config/capikit/release.key, or the file
// that CAPIKIT_RELEASE_KEY names.
//
//	go run ./scripts/release-sign new     # once: makes the key
//	go run ./scripts/release-sign VERSION SHA256SUMS CHECK...
//	go run ./scripts/release-sign modules LIST   # the list of official modules, for scripts/sign-modules.sh
//	go run ./scripts/release-sign step DOING DONE COMMAND...   # shows a command that takes a while
//
// The password is asked for, or comes from CAPIKIT_RELEASE_PASSWORD.
//
// CHECK is a command that runs once the key is open and writes the sums. Nothing
// is signed unless it succeeds.
package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"aead.dev/minisign"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/steps"
	"golang.org/x/term"
)

const (
	installer = "deploy/install.sh"
	program   = "internal/update/release.pub"
	variable  = "CAPIKIT_RELEASE_PASSWORD"
)

// known is the key that the installer checks with.
var known = regexp.MustCompile(`(CAPIOPS_PUBLIC_KEY:-)([^}]+)(})`)

func main() {
	ask := ask
	if password := os.Getenv(variable); password != "" {
		ask = func(string) (string, error) { return password, nil }
		// What builds the release does not need it.
		if err := os.Unsetenv(variable); err != nil {
			fmt.Fprintln(os.Stderr, "release-sign:", err)
			os.Exit(1)
		}
	}
	if err := run(os.Args[1:], ask); err != nil {
		fmt.Fprintln(os.Stderr, "release-sign:", err)
		os.Exit(1)
	}
}

func run(args []string, ask func(string) (string, error)) error {
	if len(args) == 1 && args[0] == "new" {
		return create(ask)
	}
	if len(args) > 3 && args[0] == "step" {
		return steps.Do(os.Stdout, args[1], func(s *steps.Step) error {
			s.Done(args[2], "")
			return command(args[3:])
		})
	}
	if len(args) == 2 && args[0] == "modules" {
		return signModules(args[1], ask)
	}
	if len(args) < 3 || !regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$`).MatchString(args[0]) {
		return errors.New("use: release-sign new, or release-sign v1.2.3 SHA256SUMS CHECK")
	}
	key, err := open(ask)
	if err != nil {
		return err
	}
	return sign(key, args[0], args[1], args[2:])
}

func keyPath() (string, error) {
	if path := os.Getenv("CAPIKIT_RELEASE_KEY"); path != "" {
		return path, nil
	}
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "capikit", "release.key"), err
}

// create makes the key, and puts its public half in the installer and in the
// program. It never takes the place of another one.
func create(ask func(string) (string, error)) error {
	path, err := keyPath()
	if err != nil {
		return err
	}
	script, err := os.ReadFile(installer)
	if err != nil {
		return err
	}
	if !known.Match(script) {
		return errors.New("found no key in " + installer)
	}
	password, err := ask("Password for the new key")
	if err != nil {
		return err
	}
	if len(password) < 16 {
		return errors.New("the password needs at least 16 characters")
	}
	if again, err := ask("Again"); err != nil || again != password {
		return errors.Join(err, errors.New("the two passwords are different"))
	}
	public, private, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	sealed, err := minisign.EncryptKey(password, private)
	if err != nil {
		return err
	}
	text, err := public.MarshalText()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("there is already a key in %s. What is installed trusts only that one, so move it to a safe place before making another", path)
	}
	if err != nil {
		return err
	}
	_, err = f.Write(append(sealed, '\n'))
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	script = known.ReplaceAll(script, []byte("${1}"+public.String()+"${3}"))
	if err := errors.Join(os.WriteFile(program, append(text, '\n'), 0o644), os.WriteFile(installer, script, 0o755)); err != nil {
		return err
	}
	fmt.Printf("The key is in %s. Keep a copy of it and of its password in a safe place.\nIts public half is in %s and %s: commit them.\n", path, installer, program)
	return nil
}

// open asks for the password before the check, which takes a while, so that who
// signs does not wait for it.
func open(ask func(string) (string, error)) (key minisign.PrivateKey, err error) {
	path, err := keyPath()
	if err != nil {
		return key, err
	}
	sealed, err := os.ReadFile(path)
	if err != nil {
		return key, err
	}
	password, err := ask("Password of the release key")
	if err != nil {
		return key, err
	}
	if key, err = minisign.DecryptKey(password, sealed); err != nil {
		return key, errors.New("that is not the password of the key")
	}
	return key, nil
}

// ours is whether what is installed trusts this key.
func ours(key minisign.PrivateKey) error {
	script, err := os.ReadFile(installer)
	if err != nil {
		return err
	}
	m := known.FindSubmatch(script)
	if m == nil || string(m[2]) != key.Public().(minisign.PublicKey).String() {
		return errors.New("this key is not the one that " + installer + " checks with")
	}
	return nil
}

// signModules signs the list of the official modules, that was just made and
// shown. The comment says what it is and of when, and is part of what is signed:
// nothing that checks a release takes it, nor the opposite.
func signModules(path string, ask func(string) (string, error)) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var l official.List
	if err := json.Unmarshal(b, &l); err != nil || len(l.Modules) == 0 || l.Made.IsZero() {
		return errors.Join(err, errors.New(path+" is not a list of modules"))
	}
	key, err := open(ask)
	if err != nil {
		return err
	}
	if err := ours(key); err != nil {
		return err
	}
	return os.WriteFile(path+".minisig", minisign.SignWithComments(key, b, official.Purpose(l.Made), "signature of the modules of capiops"), 0o644)
}

func sign(key minisign.PrivateKey, version, sums string, check []string) error {
	if err := ours(key); err != nil {
		return err
	}
	err := steps.Do(os.Stdout, "Building "+version+" here, to compare it with what GitHub published", func(s *steps.Step) error {
		s.Done("The files of GitHub are the same that this source builds", "")
		return command(check)
	})
	if err != nil {
		return fmt.Errorf("nothing was signed: %w", err)
	}
	b, err := os.ReadFile(sums)
	if err != nil {
		return err
	}
	return os.WriteFile(sums+".minisig", minisign.SignWithComments(key, b, "capiops "+version, "signature of capiops "+version), 0o644)
}

// command runs one that only has something to say when it fails.
func command(args []string) error {
	out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w\n%s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func ask(label string) (string, error) {
	fmt.Fprint(os.Stderr, label+": ")
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	return string(b), err
}
