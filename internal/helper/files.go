package helper

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/capikit/capiops/internal/proto"
)

// attributes compares a path that exists with what it should have, and gives
// what is different and how to fix it.
func (s *session) attributes(path string, a proto.Attributes) (what []string, fix func() error, err error) {
	uid, gid, err := owner(a)
	if err != nil {
		if s.check { // an earlier step may be the one that creates it
			return []string{err.Error()}, nil, nil
		}
		return nil, nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, nil, err
	}
	st := info.Sys().(*syscall.Stat_t)
	own := uid >= 0 && int(st.Uid) != uid || gid >= 0 && int(st.Gid) != gid
	mode := info.Mode().Perm()
	if a.Mode != 0 {
		mode = fs.FileMode(a.Mode)
	}
	if info.Mode().Perm() != mode {
		what = append(what, fmt.Sprintf("mode %04o → %04o", info.Mode().Perm(), mode))
	}
	if own {
		what = append(what, s.reowned())
	}
	return what, func() error {
		if own || info.Mode().Perm() != mode {
			return setAttributes(path, uid, gid, mode)
		}
		return nil
	}, nil
}

func (s *session) path(p proto.Path) (changed bool, detail string, err error) {
	at, err := placeOf(p.Path, !p.Absent)
	if err != nil {
		return false, "", err
	}
	defer at.done(&err)
	info, err := os.Lstat(at.path)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		return false, "", err
	}
	if p.Absent {
		switch {
		case missing:
			return false, "", nil
		case p.Directory && !info.IsDir():
			return false, "", fmt.Errorf("%s is not a directory", p.Path)
		case !p.Directory && info.IsDir():
			return false, "", fmt.Errorf("%s is a directory: to remove it, use the module directory", p.Path)
		}
		detail = s.removed("it")
		if p.Directory {
			if inside, err := os.ReadDir(at.path); err == nil && len(inside) > 0 {
				detail = s.removed(fmt.Sprintf("it, with %d inside", len(inside)))
			}
		}
		if s.check {
			return true, detail, nil
		}
		if p.Directory {
			return true, detail, os.RemoveAll(at.path)
		}
		return true, detail, os.Remove(at.path)
	}

	var what []string
	if missing {
		what = []string{s.created()}
		if s.check {
			return true, what[0], nil
		}
		if _, _, err := owner(p.Attributes); err != nil {
			return false, "", err // before creating anything
		}
		if err = at.parents(); err == nil && p.Directory {
			err = os.Mkdir(at.path, 0o755)
		} else if err == nil {
			var f *os.File
			if f, err = os.OpenFile(at.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644); err == nil {
				err = f.Close()
			}
		}
		if err != nil {
			return false, "", err
		}
	} else if info.IsDir() != p.Directory {
		return false, "", fmt.Errorf("%s exists and is not a %s", p.Path, map[bool]string{true: "directory", false: "file"}[p.Directory])
	}
	more, fix, err := s.attributes(at.path, p.Attributes)
	if err != nil {
		return false, "", err
	}
	if !missing {
		what = more
	}
	if !s.check {
		err = fix()
	}
	return len(what) > 0, strings.Join(what, ", "), err
}

func (s *session) link(l proto.Link) (changed bool, detail string, err error) {
	at, err := placeOf(l.Path, false)
	if err != nil {
		return false, "", err
	}
	defer at.done(&err)
	info, err := os.Lstat(at.path)
	missing := errors.Is(err, fs.ErrNotExist)
	switch {
	case err != nil && !missing:
		return false, "", err
	case !missing && info.Mode()&fs.ModeSymlink == 0:
		return false, "", fmt.Errorf("%s exists and is not a link", l.Path)
	case l.Absent && missing:
		return false, "", nil
	case l.Absent:
		if !s.check {
			err = os.Remove(at.path)
		}
		return true, s.removed("it"), err
	}
	now, _ := os.Readlink(at.path)
	if !missing && now == l.Target {
		return false, "", nil
	}
	detail = s.created() + ", to " + l.Target
	if !missing {
		detail = now + " → " + l.Target
	}
	if s.check {
		return true, detail, nil
	}
	if err := at.parents(); err != nil {
		return false, "", err
	}
	// Made beside it and moved over, so there is always one in place.
	dir, err := os.MkdirTemp(filepath.Dir(at.path), ".capiops-*")
	if err != nil {
		return false, "", err
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, "link")
	if err := os.Symlink(l.Target, tmp); err != nil {
		return false, "", err
	}
	return true, detail, os.Rename(tmp, at.path)
}

// edit changes the lines of a file that already exists.
func (s *session) edit(path string, change func(lines []string) (after []string, detail string, err error)) (changed bool, detail string, err error) {
	at, err := placeOf(path, true)
	if err != nil {
		return false, "", err
	}
	defer at.done(&err)
	f, err := openHere(at.path)
	if errors.Is(err, fs.ErrNotExist) {
		if s.check { // an earlier step may be the one that creates it
			return true, "the file does not exist yet", nil
		}
		return false, "", fmt.Errorf("%s does not exist: create it first, with copy or file", path)
	}
	if err != nil {
		return false, "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return false, "", err
	}
	before, err := io.ReadAll(f)
	if err != nil {
		return false, "", err
	}
	var lines []string
	if len(before) > 0 {
		lines = strings.Split(strings.TrimSuffix(string(before), "\n"), "\n")
	}
	after, detail, err := change(lines)
	if err != nil || detail == "" {
		return false, "", err
	}
	if s.check {
		return true, detail, nil
	}
	st := info.Sys().(*syscall.Stat_t)
	text := strings.Join(after, "\n")
	if len(after) > 0 {
		text += "\n"
	}
	return true, detail, replace(at.path, []byte(text), info.Mode().Perm(), int(st.Uid), int(st.Gid))
}

func (s *session) lines(l proto.Lines) (bool, string, error) {
	if l.Name != "" {
		return s.marked(l)
	}
	match, err := regexp.Compile(l.Match)
	if err != nil {
		return false, "", err
	}
	return s.edit(l.Path, func(lines []string) ([]string, string, error) {
		matched := -1
		var rest []string
		for i, text := range lines {
			switch {
			case slices.Contains(l.Lines, text):
			case l.Match != "" && match.MatchString(text):
				matched = i
			default:
				rest = append(rest, text)
			}
		}
		var missing []string
		for _, text := range l.Lines {
			if !slices.Contains(lines, text) {
				missing = append(missing, text)
			}
		}
		switch {
		case l.Absent && len(rest) == len(lines):
			return nil, "", nil
		case l.Absent:
			return rest, s.removed(plural(len(lines)-len(rest), "line")), nil
		case len(missing) == 0:
			return nil, "", nil
		case matched >= 0:
			lines[matched] = missing[0]
			return lines, s.did("changed", "change") + fmt.Sprintf(" line %d", matched+1), nil
		}
		return append(lines, missing...), s.did("added ", "add ") + plural(len(missing), "line"), nil
	})
}

// marked are the lines between two comments, which are replaced together.
func (s *session) marked(b proto.Lines) (bool, string, error) {
	first, last := b.Comment+" BEGIN capiops: "+b.Name, b.Comment+" END capiops: "+b.Name
	return s.edit(b.Path, func(lines []string) ([]string, string, error) {
		from, to := -1, -1
		for i, text := range lines {
			if text == first && from < 0 {
				from = i
			}
			if text == last && from >= 0 && to < 0 {
				to = i
			}
		}
		if from >= 0 && to < 0 {
			return nil, "", fmt.Errorf("%s starts in line %d, but the line that ends it is gone: %s", b.Name, from+1, last)
		}
		var block []string
		if !b.Absent {
			block = append(append([]string{first}, b.Lines...), last)
		}
		switch {
		case from < 0 && b.Absent:
			return nil, "", nil
		case from < 0:
			return append(lines, block...), s.did("added ", "add ") + plural(len(b.Lines), "line"), nil
		case strings.Join(lines[from:to+1], "\n") == strings.Join(block, "\n"):
			return nil, "", nil
		}
		detail := s.did("replaced", "replace") + " its lines"
		if b.Absent {
			detail = s.removed("its lines")
		}
		return append(append(append([]string{}, lines[:from]...), block...), lines[to+1:]...), detail, nil
	})
}

func (s *session) download(d proto.Download) (changed bool, detail, output string, err error) {
	at, err := placeOf(d.To, true)
	if err != nil {
		return false, "", "", err
	}
	defer at.done(&err)
	info, err := os.Lstat(at.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		detail = s.did("downloaded it", "download it")
	case err != nil:
		return false, "", "", err
	case !info.Mode().IsRegular():
		return false, "", "", fmt.Errorf("%s is not a regular file", d.To)
	case d.SHA256 != "":
		sum, err := digest(s.ctx, at.path)
		if err != nil {
			return false, "", "", err
		}
		if sum != d.SHA256 {
			detail = s.replaced()
		}
	}
	if detail == "" {
		what, fix, err := s.attributes(at.path, d.Attributes)
		if err == nil && !s.check {
			err = fix()
		}
		return len(what) > 0, strings.Join(what, ", "), "", err
	}
	if s.check {
		return true, detail, "", nil
	}
	uid, gid, err := owner(d.Attributes)
	if err != nil {
		return false, "", "", err
	}
	mode := fs.FileMode(0o644)
	if info != nil {
		mode = info.Mode().Perm()
	}
	if d.Mode != 0 {
		mode = fs.FileMode(d.Mode)
	}
	if err := at.parents(); err != nil {
		return false, "", "", err
	}
	dir, err := os.MkdirTemp(filepath.Dir(at.path), ".capiops-*")
	if err != nil {
		return false, "", "", err
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, "file")
	if err := s.save(d.HTTP, tmp); err != nil {
		return false, "", "", fmt.Errorf("downloading: %w", err)
	}
	if d.SHA256 != "" {
		sum, err := digest(s.ctx, tmp)
		if err != nil {
			return false, "", "", err
		}
		if sum != d.SHA256 {
			return false, "", "", fmt.Errorf("what came is not the expected file: its sha256 is %s", sum)
		}
	}
	if err := setAttributes(tmp, uid, gid, mode); err != nil {
		return false, "", "", err
	}
	return true, detail, "", os.Rename(tmp, at.path)
}

// restoreContext gives new files the label that SELinux expects, where there is one.
func (s *session) restoreContext(path string) {
	if on, err := os.ReadFile("/sys/fs/selinux/enforce"); err == nil && len(bytes.TrimSpace(on)) > 0 {
		_, _ = command(s.ctx, nil, "restorecon", "-R", path)
	}
}

func (s *session) save(h proto.HTTP, to string) error {
	res, err := s.request(h)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if !right(h, res.StatusCode) {
		return wrong(res.StatusCode)
	}
	f, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, res.Body)
	return plainURL(errors.Join(err, f.Close()))
}
