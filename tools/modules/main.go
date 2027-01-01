// Command modules builds the official modules, that are in modules/, and the
// signed list that says which ones there are.
//
//	go run ./tools/modules build FOLDER     # an archive for each one
//	go run ./tools/modules check [COMMIT]   # what changed since it left COMMIT (origin/main) has a new version
//	go run ./tools/modules raise [COMMIT]   # gives a new version to what changed
//	go run ./tools/modules publish FOLDER   # sends to GitHub the archives that are not there yet
//	go run ./tools/modules list FOLDER      # the next list, still to be signed, in FOLDER/modules.txt
//	go run ./tools/modules pack FOLDER      # after the signature: modules.json and capiops-modules.tar.gz
//	go run ./tools/modules try              # serves them only here, with a key and a cops made just for that
//
// People call it by the Makefile, the workflow Modules, or make sign-modules. The
// same source gives the same archives anywhere.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/update"
	"go.yaml.in/yaml/v3"
)

// List and Signature are what is signed, in the folder of who signs.
const (
	textFile      = "modules.txt"
	signatureFile = textFile + ".minisig"
	defectsFile   = "modules/defects.yaml"
)

func main() {
	// Ctrl+C ends the work, and what is temporary is taken away.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "modules:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	switch {
	case len(args) == 2 && args[0] == "build":
		all, err := build(ctx, ".")
		if err != nil {
			return err
		}
		return write(args[1], all)
	case (len(args) == 1 || len(args) == 2) && (args[0] == "check" || args[0] == "raise"):
		return since(ctx, append(args, "origin/main")[1], args[0] == "raise")
	case len(args) == 2 && args[0] == "publish":
		return publish(ctx, command, args[1])
	case len(args) == 2 && args[0] == "list":
		return list(ctx, command, args[1])
	case len(args) == 2 && args[0] == "pack":
		return pack(ctx, args[1])
	case len(args) == 1 && args[0] == "try":
		return try(ctx)
	}
	return errors.New("use: modules build FOLDER, check [COMMIT], raise [COMMIT], publish FOLDER, list FOLDER, pack FOLDER, or try")
}

// built is a module ready to be sent.
type built struct {
	project.Module
	archive []byte
	files   []official.File
}

func (b built) file() string { return b.Name + "-" + b.Version + ".tar.gz" }

// build makes all the ones of a copy of the repository, with the Go that it asks
// for.
func build(ctx context.Context, root string) (all []built, err error) {
	gomod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, err
	}
	version := regexp.MustCompile(`(?m)^go (\S+)$`).FindSubmatch(gomod)
	if version == nil {
		return nil, errors.New("go.mod does not say the version of Go")
	}
	work, err := os.MkdirTemp("", "modules")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	names, err := named(root)
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		text, err := os.ReadFile(filepath.Join(root, "modules", name, "module.yaml"))
		if err != nil {
			return nil, err
		}
		m, err := project.ReadModule(text)
		if err != nil {
			return nil, fmt.Errorf("modules/%s: %w", name, err)
		}
		files := []official.File{{Name: "module.yaml", Content: text}}
		for _, arch := range []string{"amd64", "arm64"} {
			out := filepath.Join(work, name+"-"+arch)
			c := exec.CommandContext(ctx, "go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w -buildid=", "-o", out, "./modules/"+name)
			c.Dir = root
			c.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+arch, "GOAMD64=v1", "GOARM64=v8.0", "GOEXPERIMENT=", "GOTOOLCHAIN=go"+string(version[1]))
			if said, err := c.CombinedOutput(); err != nil {
				return nil, fmt.Errorf("modules/%s: %w\n%s", name, err, said)
			}
			program, err := os.ReadFile(out)
			if err != nil {
				return nil, err
			}
			files = append(files, official.File{Name: name + "-" + arch, Program: true, Content: program})
		}
		archive, err := official.Pack(name, files)
		if err != nil {
			return nil, err
		}
		// As who installs will see it.
		opened, err := official.Open(archive)
		if err != nil || opened.Name != name || m.Name != name {
			return nil, errors.Join(err, fmt.Errorf("modules/%s cannot be installed", name))
		}
		all = append(all, built{opened.Module, archive, opened.Files})
	}
	return all, nil
}

func named(root string) (names []string, err error) {
	all, err := os.ReadDir(filepath.Join(root, "modules"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, d := range all {
		if d.IsDir() {
			names = append(names, d.Name())
		}
	}
	return names, nil
}

func write(folder string, all []built) error {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	for _, m := range all {
		if err := os.WriteFile(filepath.Join(folder, m.file()), m.archive, 0o644); err != nil {
			return err
		}
		fmt.Printf("%s  %d KB\n", m.file(), len(m.archive)>>10)
	}
	return nil
}

// since compares with the commit where this work left another one, in a copy of it
// that is taken away at the end.
func since(ctx context.Context, other string, raise bool) (err error) {
	root, err := command(ctx, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	base, err := command(ctx, "git", "merge-base", other, "HEAD")
	if err != nil {
		return fmt.Errorf("could not find where this work left %s: %w", other, err)
	}
	work, err := os.MkdirTemp("", "modules")
	if err != nil {
		return err
	}
	before := filepath.Join(work, "base")
	defer func() {
		// Also after Ctrl+C, when ctx is over and the copy may be only half made.
		_, gone := command(context.WithoutCancel(ctx), "git", "-C", root, "worktree", "remove", "--force", "--force", before)
		if err == nil {
			err = gone
		}
		err = errors.Join(err, os.RemoveAll(work))
	}()
	if _, err := command(ctx, "git", "-C", root, "worktree", "add", "-q", "--detach", before, base); err != nil {
		return err
	}
	return compare(ctx, before, root, raise)
}

// compare asks for a new version of each module that is not the same as before,
// even if only the SDK or the version of Go changed: who has the old one has to
// be able to see that there is another.
func compare(ctx context.Context, base, root string, raise bool) error {
	before, err := build(ctx, base)
	if err != nil {
		return fmt.Errorf("building %s: %w", base, err)
	}
	now, err := build(ctx, root)
	if err != nil {
		return err
	}
	var late []string
	for _, m := range now {
		i := slices.IndexFunc(before, func(b built) bool { return b.Name == m.Name })
		switch {
		case i < 0:
			fmt.Printf("%s %s is new\n", m.Name, m.Version)
		case bytes.Equal(before[i].archive, m.archive):
			fmt.Printf("%s %s is the same\n", m.Name, m.Version)
		case official.Newer(m.Version, before[i].Version):
			fmt.Printf("%s changed: %s → %s\n", m.Name, before[i].Version, m.Version)
		case raise:
			next, err := raised(filepath.Join(root, "modules", m.Name, "module.yaml"), before[i].Version)
			if err != nil {
				return err
			}
			fmt.Printf("%s changed: %s → %s, written now in its module.yaml\n", m.Name, before[i].Version, next)
		default:
			late = append(late, m.Name)
		}
	}
	if len(late) > 0 {
		return fmt.Errorf("the program of these modules changed (also a change in pkg/sdk or in the version of Go does that), and their version did not: %s. Raise it in their module.yaml, or run `make raise-modules` to do it in all", strings.Join(late, ", "))
	}
	return nil
}

var versionLine = regexp.MustCompile(`(?m)^version: .*$`)

func raised(path, version string) (string, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	dot := strings.LastIndex(version, ".") + 1
	last, err := strconv.Atoi(version[dot:])
	if err != nil || len(versionLine.FindAll(text, -1)) != 1 {
		return "", errors.Join(err, fmt.Errorf("%s: there is no line with the version", path))
	}
	next := version[:dot] + strconv.Itoa(last+1)
	return next, os.WriteFile(path, versionLine.ReplaceAll(text, []byte("version: "+next)), 0o644)
}

func hexSum(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// next is the list that comes after the last one. where gives the release that
// has an archive, and published its content there.
func next(last official.List, now []built, defects map[string]map[string]string, where map[string]string, published func(release, file string) ([]byte, error), made time.Time) (out official.List, news []string, err error) {
	if !made.After(last.Made) {
		return out, nil, errors.New("the last list says that it is of later than now: is the clock of this computer right?")
	}
	out.Made = made
	for _, m := range last.Modules { // a version that existed is never taken out
		m.Versions = slices.Clone(m.Versions)
		out.Modules = append(out.Modules, m)
	}
	for _, m := range now {
		i := slices.IndexFunc(out.Modules, func(l official.Listed) bool { return l.Name == m.Name })
		if i < 0 {
			i = len(out.Modules)
			out.Modules = append(out.Modules, official.Listed{Name: m.Name})
			news = append(news, "new module "+m.Name)
		}
		l := &out.Modules[i]
		if l.Description != m.Description {
			l.Description = m.Description
			news = append(news, m.Name+" is described as: "+project.Plain(m.Description))
		}
		if have, ok := l.Exactly(m.Version); ok {
			if have.SHA256 != hexSum(m.archive) {
				return out, nil, fmt.Errorf("%s was already signed with another content: it needs a new version", m.file())
			}
			continue
		}
		if len(l.Versions) > 0 && !official.Newer(m.Version, l.Versions[0].Version) {
			return out, nil, fmt.Errorf("%s %s is older than %s, that was already signed", m.Name, m.Version, l.Versions[0].Version)
		}
		release := where[m.file()]
		if release == "" {
			return out, nil, fmt.Errorf("GitHub does not have %s yet: see if the workflow Modules has ended", m.file())
		}
		theirs, err := published(release, m.file())
		if err != nil {
			return out, nil, err
		}
		if !bytes.Equal(theirs, m.archive) {
			return out, nil, fmt.Errorf("%s of GitHub is not the one that this source builds: not signing", m.file())
		}
		l.Versions = slices.Insert(l.Versions, 0, official.Version{Version: m.Version, Needs: m.Needs, Release: release,
			SHA256: hexSum(m.archive), Files: official.Mark(m.files), Size: int64(len(m.archive))})
		needs := ""
		if m.Needs != "" {
			needs = ", needs capiops " + m.Needs
		}
		news = append(news, fmt.Sprintf("%s %s, %d KB, sha256 %s%s", m.Name, m.Version, len(m.archive)>>10, hexSum(m.archive), needs))
	}
	for name, versions := range defects {
		for version, why := range versions {
			i := slices.IndexFunc(out.Modules, func(l official.Listed) bool { return l.Name == name })
			j := -1
			if i >= 0 {
				j = slices.IndexFunc(out.Modules[i].Versions, func(v official.Version) bool { return v.Version == version })
			}
			if j < 0 || strings.TrimSpace(why) == "" {
				return out, nil, fmt.Errorf("%s: %s %s does not exist, or has no reason", defectsFile, name, version)
			}
		}
	}
	for i, m := range out.Modules {
		for j, v := range m.Versions {
			why := defects[m.Name][v.Version]
			if why == v.Defect {
				continue
			}
			out.Modules[i].Versions[j].Defect = why
			if why == "" {
				news = append(news, fmt.Sprintf("%s %s has no defect anymore", m.Name, v.Version))
			} else {
				news = append(news, fmt.Sprintf("%s %s has a DEFECT, and will not be installed: %s", m.Name, v.Version, why))
			}
		}
	}
	return out, news, nil
}

// former are the public halves of the keys that signed lists before the one of
// now. They are only for reading the last list, so that the next one goes on from
// it. Only a key that was lost goes here: one that was stolen could have signed
// anything.
var former = []string{
	"RWQX4dS0hN1LnnBen2VJ0lLEZoCegZ63vuY0mEg6mIIQLVbHqrQr0wN8", // lost in December 2026
}

// readLast opens the last list. again says that it is of a key of before, and has
// to be signed once more even if nothing changed in it.
func readLast(s official.Signed, former []string) (last official.List, again bool, err error) {
	last, err = s.Read()
	if !errors.Is(err, official.ErrUntrusted) {
		return last, false, err
	}
	for _, key := range former {
		if last, old := s.ReadBy(key); old == nil {
			return last, true, nil
		}
	}
	return last, false, err
}

func list(ctx context.Context, gh runner, folder string) error {
	var last official.List
	var again bool
	signed, err := official.Fetch(ctx)
	switch {
	case errors.Is(err, update.ErrMissing):
		fmt.Printf("There is no list in GitHub yet: this is the FIRST one. If you have already signed one, stop, because somebody took it away.\n\n")
	case err != nil:
		return err
	default:
		if last, again, err = readLast(signed, former); err != nil {
			return err
		}
	}
	now, err := build(ctx, ".")
	if err != nil {
		return err
	}
	if err := write(folder, now); err != nil {
		return err
	}
	all, err := places(ctx, gh)
	if err != nil {
		return err
	}
	where := map[string]string{}
	for _, p := range all {
		if where[p.file] == "" {
			where[p.file] = p.release
		}
	}
	defects, err := readDefects(".")
	if err != nil {
		return err
	}
	out, news, err := next(last, now, defects, where, func(release, file string) ([]byte, error) {
		return update.Asset(ctx, release, file, official.MostArchive)
	}, time.Now().UTC().Truncate(time.Second))
	if err != nil {
		return err
	}
	if again {
		news = append(news, "the versions of before, now signed with the new key")
	}
	if len(news) == 0 {
		fmt.Printf("Nothing changed since the list of %s\n", last.Made.Local().Format("2006-01-02 15:04"))
		return nil // and there is no list to sign
	}
	fmt.Println("\nWhat changes in the list:")
	for _, n := range news {
		fmt.Println("  " + n)
	}
	return save(folder, out)
}

func save(folder string, l official.List) error {
	b, err := json.MarshalIndent(l, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, textFile), append(b, '\n'), 0o644)
}

func readDefects(root string) (out map[string]map[string]string, err error) {
	text, err := os.ReadFile(filepath.Join(root, defectsFile))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		return nil, err
	}
	return out, yaml.Unmarshal(text, &out)
}

// pack joins the list with its signature, and makes the file for who has no
// internet, with the archives of the folder and what is missing of GitHub.
func pack(ctx context.Context, folder string) error {
	text, err := os.ReadFile(filepath.Join(folder, textFile))
	if err != nil {
		return err
	}
	signature, err := os.ReadFile(filepath.Join(folder, signatureFile))
	if err != nil {
		return err
	}
	l, err := official.Read(text, signature)
	if err != nil {
		return err
	}
	signed, err := json.Marshal(official.Signed{Text: string(text), Signature: string(signature)})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(folder, official.ListFile), signed, 0o644); err != nil {
		return err
	}
	var out bytes.Buffer
	z := gzip.NewWriter(&out)
	t := tar.NewWriter(z)
	add := func(name string, b []byte) error {
		err := t.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(b)), ModTime: l.Made})
		if err == nil {
			_, err = t.Write(b)
		}
		return err
	}
	if err := add(official.ListFile, signed); err != nil {
		return err
	}
	for _, m := range l.Modules {
		p, ok := m.Latest()
		if !ok {
			continue
		}
		archive, err := os.ReadFile(filepath.Join(folder, p.File()))
		if errors.Is(err, fs.ErrNotExist) {
			archive, err = update.Asset(ctx, p.Release, p.File(), official.MostArchive)
		}
		if err == nil {
			_, err = p.Checked(archive)
		}
		if err == nil {
			err = add(p.File(), archive)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", p.File(), err)
		}
	}
	if err := errors.Join(t.Close(), z.Close()); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, official.Everything), out.Bytes(), 0o644)
}
