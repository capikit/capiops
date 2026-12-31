package project

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/files"
)

// ErrConflict means that the file changed since it was read.
var ErrConflict = errors.New("this file changed somewhere else after you opened it")

// ReadText returns a file and the mark of this version of it. A file that does
// not exist has no mark.
func ReadText(dir, name string) (text, mark string, err error) {
	root, inside, err := openRoot(dir, name)
	if err != nil {
		return "", "", err
	}
	defer root.Close()
	return readText(root, inside)
}

func readText(root *os.Root, name string) (text, mark string, err error) {
	b, err := root.ReadFile(filepath.FromSlash(name))
	if err != nil {
		return "", "", err
	}
	return string(b), markOf(b), nil
}

// markOf is the fingerprint of a version of a file: its SHA-256.
func markOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// WriteText saves a file that is still as the mark says; an empty mark is a
// new file. What cannot be read back is refused. The warning is about
// something that is wrong only for now, like a server not written yet.
func WriteText(dir, name, text, mark string) (newMark, warning string, err error) {
	if err := Editable(dir, name); err != nil {
		return "", "", err
	}
	if warning, err = check(dir, name, text); err != nil {
		return "", "", err
	}
	err = replacing(dir, name, mark, func(root *os.Root, inside string) error {
		if IsHosts(dir, name) && strings.Contains(inside, "/") { // nothing else makes hosts/
			if err := root.MkdirAll(path.Dir(inside), 0o755); err != nil {
				return err
			}
		}
		return files.Replace(root, inside, []byte(text), 0o644)
	})
	if err != nil {
		return "", "", err
	}
	return markOf([]byte(text)), warning, nil
}

// replacing does something with a file that is still as the mark says.
func replacing(dir, name, mark string, do func(root *os.Root, inside string) error) error {
	root, inside, err := openRoot(dir, name)
	if err != nil {
		return err
	}
	defer root.Close()
	unlock, err := files.Lock(dir)
	if err != nil {
		return err
	}
	defer unlock()
	_, now, err := readText(root, inside)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if now != mark {
		return ErrConflict
	}
	return do(root, inside)
}

// Editable says whether a file can be read and written from outside.
func Editable(dir, name string) error {
	root, _, err := openRoot(dir, name)
	if err == nil {
		err = root.Close()
	}
	return err
}

func openRoot(dir, name string) (root *os.Root, inside string, err error) {
	inside = name
	if d := taskDirOf(dir, name); d != "" {
		dir, inside = d, strings.TrimPrefix(name, d+"/")
	} else if d := hostDirOf(dir, name); d != "" {
		dir, inside = d, strings.TrimPrefix(name, d+"/")
	} else if name != HostsFile && !hostFile.MatchString(name) && name != config.File && !taskFile.MatchString(name) && !templateFile.MatchString(name) {
		return nil, "", fmt.Errorf("%q cannot be edited here: only %s, %s and the files of hosts/ and tasks/ that end in .yaml", name, HostsFile, config.File)
	}
	root, err = os.OpenRoot(dir) // a link cannot lead out of it
	return root, inside, err
}

func check(dir, name, text string) (warning string, err error) {
	if name == config.File {
		return "", config.Check(config.Project, []byte(text))
	}
	if IsHosts(dir, name) {
		_, err := ParseHosts(dir, name, []byte(text))
		return "", err
	}
	all, err := parseTasks(name, []byte(text))
	if err != nil {
		return "", err
	}
	p, err := Load(dir)
	if err != nil {
		return err.Error(), nil
	}
	for _, t := range all {
		if err := p.tries(t); err != nil {
			return err.Error(), nil
		}
	}
	return "", nil
}

// tries builds a task for each of its servers.
func (p *Project) tries(t *Task) error {
	if err := p.unique(t); err != nil || len(t.Hosts) == 0 || len(t.needs) > 0 {
		return err
	}
	hosts, err := p.Select(t.Hosts)
	if err != nil {
		return err
	}
	for _, h := range hosts {
		if _, err := p.Build(t, h, nil, func(string) (string, error) { return "x", nil }, true); err != nil {
			return err
		}
	}
	return nil
}
