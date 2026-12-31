// Command release makes the key of the releases, signs what GitHub publishes,
// and brings signed files for the image. People call it by the Makefile: make
// new-key, make sign-release VERSION=v1.2.3 and make sign-modules. How it works
// is in github.com/capikit/release/signing.
//
// The private key never goes to GitHub. It is the one of the whole family:
// ~/.config/capikit/release.key, or the file that CAPIKIT_RELEASE_KEY names. The
// password is asked for, or comes from CAPIKIT_RELEASE_PASSWORD.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"aead.dev/minisign"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/update"
	"github.com/capikit/release"
	"github.com/capikit/release/signing"
)

func main() { tool().Main() }

func tool() signing.Tool {
	return signing.Tool{
		Program:   release.Program{Name: "capiops", Repository: "capikit/capiops", Key: update.Key},
		PublicKey: "internal/update/release.pub",
		AlsoIn:    []signing.Place{{File: "deploy/setup.sh", Pattern: `CAPIOPS_PUBLIC_KEY:-([^}]+)}`}},
		KeyFile:   "capikit/release.key",
		Variable:  "CAPIKIT_RELEASE_KEY",
		Password:  "CAPIKIT_RELEASE_PASSWORD",
		Build:     []string{"make", "release", "VERSION=$VERSION"},
		Lists: []signing.List{{
			Name:  "modules",
			Tag:   official.Tag,
			File:  official.ListFile,
			Title: "Official modules",
			Notes: "The signed list of the official modules, that `cops module` reads. For a place with no internet, " + official.Everything +
				" has all of them: `cops module install NAME --from " + official.Everything + "`. This is not a version of capiops.",
			Done: "See them with `cops module list --available`",
			Build: func(ctx context.Context, w *signing.Work) ([]byte, string, error) {
				return listModules(ctx, w.Dir, w.Run)
			},
			Sign: func(ctx context.Context, w *signing.Work, text []byte, key minisign.PrivateKey) ([]byte, error) {
				return signModules(ctx, w.Dir, w.Out, w.Run, text, key)
			},
			Replace: []string{official.Everything},
		}},
	}
}

// Where tools/modules leaves its work, in the clean copy.
const (
	folder   = "dist/modules"
	textFile = "modules.txt"
)

// runner runs a command in the clean copy, as signing.Work does.
type runner func(ctx context.Context, args ...string) (string, error)

// listModules builds the modules of the copy in dir, checks that GitHub has the
// same files, and makes the next list. There is none when nothing changed.
func listModules(ctx context.Context, dir string, run runner) ([]byte, string, error) {
	said, err := run(ctx, "go", "run", "./tools/modules", "list", folder)
	if err != nil {
		return nil, "", err
	}
	text, err := os.ReadFile(filepath.Join(dir, folder, textFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, said, nil
	}
	return text, said, err
}

// signModules signs the list, and packs it with the modules for who has no
// internet. The comment says what it is and of when, and is part of what is
// signed: nothing that checks a release takes it, nor the opposite.
func signModules(ctx context.Context, dir, out string, run runner, text []byte, key minisign.PrivateKey) ([]byte, error) {
	var l official.List
	if err := json.Unmarshal(text, &l); err != nil || len(l.Modules) == 0 || l.Made.IsZero() {
		return nil, errors.Join(err, errors.New("this is not a list of modules"))
	}
	from := filepath.Join(dir, folder)
	signature := minisign.SignWithComments(key, text, official.Purpose(l.Made), "signature of the modules of capiops")
	if err := os.WriteFile(filepath.Join(from, textFile+".minisig"), signature, 0o644); err != nil {
		return nil, err
	}
	if _, err := run(ctx, "go", "run", "./tools/modules", "pack", folder); err != nil {
		return nil, err
	}
	if err := os.Rename(filepath.Join(from, official.Everything), filepath.Join(out, official.Everything)); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(from, official.ListFile))
}
