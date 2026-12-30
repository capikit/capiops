package helper

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"slices"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/proto"
)

// account is a line of /etc/passwd.
type account struct {
	uid, gid             int
	comment, home, shell string
}

func findAccount(name string) (*account, error) {
	b, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return nil, err
	}
	for line := range strings.Lines(string(b)) {
		f := strings.Split(strings.TrimRight(line, "\n"), ":")
		if len(f) < 7 || f[0] != name {
			continue
		}
		uid, err := strconv.Atoi(f[2])
		if err != nil {
			return nil, err
		}
		gid, err := strconv.Atoi(f[3])
		return &account{uid, gid, f[4], f[5], f[6]}, err
	}
	return nil, nil
}

// tool runs a program that manages users.
func (s *session) tool(name string, args ...string) (string, error) {
	if _, err := exec.LookPath(name); err != nil {
		return "", fmt.Errorf("this host does not have %s", name)
	}
	out, err := command(s.ctx, map[string]string{"LC_ALL": "C"}, name, args...)
	if err != nil {
		err = fmt.Errorf("%s: %w", name, err)
	}
	return out, err
}

func (s *session) userGroup(g proto.UserGroup) (changed bool, detail, output string, err error) {
	_, err = user.LookupGroup(g.Name)
	if exists := err == nil; exists != g.Absent {
		return false, "", "", nil
	}
	detail, tool, args := s.created(), "groupadd", []string{}
	if g.Absent {
		detail, tool = s.removed("it"), "groupdel"
	} else if g.System {
		args = append(args, "-r")
	}
	if !s.check {
		output, err = s.tool(tool, append(args, g.Name)...)
	} else {
		err = nil
	}
	return true, detail, output, err
}

func (s *session) user(u proto.User) (changed bool, detail, output string, err error) {
	now, err := findAccount(u.Name)
	if err != nil {
		return false, "", "", err
	}
	if u.Absent {
		if now == nil {
			return false, "", "", nil
		}
		args := []string{u.Name}
		detail = s.removed("it")
		if u.RemoveHome {
			args, detail = []string{"-r", u.Name}, s.removed("it, with its files")
		}
		if !s.check {
			output, err = s.tool("userdel", args...)
		}
		return true, detail, output, err
	}

	var what []string
	var args []string
	set := func(option, name, now, want string) {
		if want != "" && now != want {
			args = append(args, option, want)
			what = append(what, s.did("changed the ", "change the ")+name)
		}
	}
	if now == nil {
		if u.Shell == "" && !u.System {
			if _, err := os.Stat("/bin/bash"); err == nil {
				u.Shell = "/bin/bash"
			}
		}
		set("-s", "", "", u.Shell)
		set("-d", "", "", u.Home)
		set("-c", "", "", u.Comment)
		if u.System {
			args = append(args, "-r")
		} else {
			args = append(args, "-m")
		}
		what = []string{s.created()}
	} else {
		set("-s", "shell", now.shell, u.Shell)
		set("-d", "home", now.home, u.Home)
		set("-c", "comment", now.comment, u.Comment)
	}
	in := s.groupsOf(u.Name, now)
	var groups []string
	for _, g := range u.Groups {
		if !slices.Contains(in, g) {
			groups = append(groups, g)
		}
	}
	if len(groups) > 0 {
		what = append(what, s.did("put it in ", "put it in ")+strings.Join(groups, ", "))
	}
	if s.check {
		if now == nil && len(u.SSHKeys) > 0 {
			what = append(what, s.did("added the SSH key", "add the SSH key"))
		} else if now != nil {
			missing, err := s.keys(now, u.SSHKeys)
			if err != nil {
				return false, "", "", err
			}
			if missing > 0 {
				what = append(what, s.did("added the SSH key", "add the SSH key"))
			}
		}
		return len(what) > 0, strings.Join(what, ", "), "", nil
	}

	if now == nil {
		output, err = s.tool("useradd", append(args, u.Name)...)
	} else if len(args) > 0 {
		output, err = s.tool("usermod", append(args, u.Name)...)
	}
	if err == nil && len(groups) > 0 {
		output, err = s.tool("usermod", "-a", "-G", strings.Join(groups, ","), u.Name)
	}
	if err != nil {
		return false, "", output, err
	}
	if len(u.SSHKeys) > 0 {
		if now, err = findAccount(u.Name); err != nil || now == nil {
			return false, "", "", errors.Join(err, errors.New("the user was not created"))
		}
		missing, err := s.keys(now, u.SSHKeys)
		if err != nil {
			return false, "", "", err
		}
		if missing > 0 {
			what = append(what, s.did("added the SSH key", "add the SSH key"))
		}
	}
	return len(what) > 0, strings.Join(what, ", "), output, nil
}

// groupsOf has the names of the groups that a user is in.
func (s *session) groupsOf(name string, now *account) (out []string) {
	if now == nil {
		return nil
	}
	b, err := os.ReadFile("/etc/group")
	if err != nil {
		return nil
	}
	for line := range strings.Lines(string(b)) {
		f := strings.Split(strings.TrimRight(line, "\n"), ":")
		if len(f) == 4 && (f[2] == strconv.Itoa(now.gid) || slices.Contains(strings.Split(f[3], ","), name)) {
			out = append(out, f[0])
		}
	}
	return out
}

// keys puts the ones that are missing in authorized_keys. The home belongs to
// the user, who could have put a link there: a Root does not leave it.
func (s *session) keys(u *account, keys []string) (missing int, err error) {
	if len(keys) == 0 {
		return 0, nil
	}
	const file = ".ssh/authorized_keys"
	root, err := os.OpenRoot(u.home)
	if errors.Is(err, fs.ErrNotExist) && s.check {
		return len(keys), nil
	}
	if err != nil {
		return 0, err
	}
	defer root.Close()
	b, err := root.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return 0, err
	}
	text := string(b)
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	known := map[string]bool{}
	for line := range strings.Lines(text) {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			known[blob(line)] = true
		}
	}
	for _, k := range keys {
		if !known[blob(k)] {
			known[blob(k)] = true
			text += k + "\n"
			missing++
		}
	}
	if missing == 0 || s.check {
		return missing, nil
	}
	if err := root.Mkdir(".ssh", 0o700); err == nil {
		if err := root.Lchown(".ssh", u.uid, u.gid); err != nil {
			return 0, err
		}
	} else if !errors.Is(err, fs.ErrExist) {
		return 0, err
	}
	// Written aside and moved over: nobody is locked out by half a file.
	const tmp = file + ".capiops"
	if err := root.Remove(tmp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return 0, err
	}
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	_, err = f.WriteString(text)
	if err = errors.Join(err, f.Chown(u.uid, u.gid), f.Sync(), f.Close()); err != nil {
		return 0, errors.Join(err, root.Remove(tmp))
	}
	if err := root.Rename(tmp, file); err != nil {
		return 0, err
	}
	s.restoreContext(u.home + "/.ssh")
	return missing, nil
}

// blob is what identifies a public key: not its options nor its comment.
func blob(line string) string {
	f := strings.Fields(line)
	for i, w := range f[:max(len(f)-1, 0)] {
		if strings.HasPrefix(w, "ssh-") || strings.HasPrefix(w, "ecdsa-") || strings.HasPrefix(w, "sk-") {
			return f[i+1]
		}
	}
	return ""
}
