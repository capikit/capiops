// Package service keeps a capiops server open with systemd, as a user of its
// own that can write in one directory and nowhere else.
package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/vault"
)

const (
	Name = "capiops"
	Dir  = "/var/lib/capiops" // the projects, the vault, the settings and the SSH key
	unit = "/etc/systemd/system/capiops.service"
	// Program is where only root changes it.
	Program = "/usr/local/bin/cops"
)

// key has what opens the vault, encrypted by systemd for this computer.
const key = "/etc/credstore.encrypted/" + vault.Credential

// text is the file of the service. A task can run commands on the server itself,
// as this user, so it cannot change the system or see the home of anybody.
func text(sealed bool) string {
	if !sealed {
		return unitText
	}
	return strings.Replace(unitText, "Restart=on-failure\n", "LoadCredentialEncrypted="+vault.Credential+":"+key+"\nRestart=on-failure\n", 1)
}

// KillMode, because the server stops what is running by itself, and says so in the
// history. If its ssh died first, that would be a connection that dropped.
const unitText = `[Unit]
Description=capiops server
Documentation=https://github.com/capikit/capiops
Wants=network-online.target
After=network-online.target
StartLimitIntervalSec=0

[Service]
Type=notify
User=` + Name + `
Group=` + Name + `
Environment=CAPIOPS_HOME=` + Dir + ` SHELL=/bin/sh
WorkingDirectory=` + Dir + `
ExecStart=` + Program + ` server run
Restart=on-failure
RestartSec=5
KillMode=mixed
StateDirectory=` + Name + `
StateDirectoryMode=0700
UMask=0077
NoNewPrivileges=yes
CapabilityBoundingSet=
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
PrivateDevices=yes
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
RestrictSUIDSGID=yes

[Install]
WantedBy=multi-user.target
`

func Installed() bool {
	_, err := os.Stat(unit)
	return err == nil
}

// Ready says what is missing to install it.
func Ready() error {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return errors.New("this computer has no systemd to keep the server open. Use Docker, as in docs/en/server/docker.md")
	}
	if os.Geteuid() != 0 {
		return errors.New("only root installs a service: run it with sudo")
	}
	return nil
}

// During shows a work while it goes on, and then what was done.
type During func(doing, done string, work func() error) error

// Prepare puts everything in its place, without starting. Doing it again only changes what is different.
func Prepare(ctx context.Context, self string, during During) error {
	if err := place(self, during); err != nil {
		return err
	}
	u, err := user.Lookup(Name)
	if errors.As(err, new(user.UnknownUserError)) {
		if err := during("Creating the user "+Name, "Created the user "+Name, func() error {
			return run(ctx, "useradd", "--system", "--user-group", "--home-dir", Dir, "--no-create-home", "--shell", "/usr/sbin/nologin", Name)
		}); err != nil {
			return err
		}
		u, err = user.Lookup(Name)
	}
	if err != nil {
		return err
	}
	if u.HomeDir != Dir {
		return fmt.Errorf("there is already a user called %s here, that is of something else: its home is %s", Name, u.HomeDir)
	}
	uid, gid, err := ids(u)
	if err != nil {
		return err
	}
	// Only the directory itself: what is inside is of the service.
	err = os.Mkdir(Dir, 0o700)
	if err == nil {
		err = os.Lchown(Dir, int(uid), int(gid))
	} else if errors.Is(err, os.ErrExist) {
		info, bad := os.Lstat(Dir)
		if err = bad; err == nil && (!info.IsDir() || info.Sys().(*syscall.Stat_t).Uid != uid) {
			err = fmt.Errorf("%s is not of the user %s, so it is of something else", Dir, Name)
		}
	}
	if err != nil {
		return err
	}
	sealed, err := sealKey(ctx, during)
	if err != nil {
		return err
	}
	want := text(sealed)
	if now, err := os.ReadFile(unit); err != nil || string(now) != want {
		if err := during("Writing "+unit, "Wrote "+unit, func() error { return os.WriteFile(unit, []byte(want), 0o644) }); err != nil {
			return err
		}
	}
	return run(ctx, "systemctl", "daemon-reload")
}

// sealKey gives the vault a key that only systemd in this computer can read. Not
// every one can do it: an older systemd, or one inside of some containers. Then
// the server keeps the key with its data.
func sealKey(ctx context.Context, during During) (sealed bool, err error) {
	if _, err := os.Lstat(key); err == nil {
		return true, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	// One that the server already uses stays the one.
	if _, err := os.Lstat(filepath.Join(Dir, files.Private, files.ServerKey)); err == nil {
		return false, nil
	}
	if _, err := exec.LookPath("systemd-creds"); err != nil {
		return false, nil
	}
	err = during("Preparing the key of the vault", "Prepared the key of the vault", func() (err error) {
		sealed, err = trySeal(ctx, vault.NewServerKey())
		return err
	})
	return sealed, err
}

// trySeal keeps the key only if the service will be able to read it.
func trySeal(ctx context.Context, text string) (bool, error) {
	if err := os.MkdirAll(filepath.Dir(key), 0o700); err != nil {
		return false, err
	}
	trial := key + ".new"
	// Not with the TPM too: an update of the firmware would lose the key.
	c := exec.CommandContext(ctx, "systemd-creds", "encrypt", "--with-key=host", "--name="+vault.Credential, "-", trial)
	c.Stdin = strings.NewReader(text)
	works := c.Run() == nil
	if works {
		out, err := exec.CommandContext(ctx, "systemd-run", "--quiet", "--wait", "--pipe", "--collect", "--property=User="+Name,
			"--property=LoadCredentialEncrypted="+vault.Credential+":"+trial, "/bin/sh", "-c", `cat "$CREDENTIALS_DIRECTORY/`+vault.Credential+`"`).Output()
		works = err == nil && string(out) == text
	}
	if err := ctx.Err(); err != nil {
		return false, errors.Join(err, os.RemoveAll(trial))
	}
	if !works {
		return false, os.RemoveAll(trial)
	}
	return true, errors.Join(os.Chmod(trial, 0o600), os.Rename(trial, key))
}

// place copies this program to where only root changes it.
func place(self string, during During) error {
	text, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	if now, err := os.ReadFile(Program); err == nil && bytes.Equal(now, text) {
		return nil
	}
	return during("Copying the program to "+Program, "Copied the program to "+Program, func() error { return copyTo(text) })
}

func copyTo(text []byte) error {
	if err := os.MkdirAll(filepath.Dir(Program), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(Program), ".capiops-")
	if err != nil {
		return err
	}
	_, err = f.Write(text)
	if err = errors.Join(err, f.Chmod(0o755), f.Close()); err == nil {
		err = os.Rename(f.Name(), Program)
	}
	if err != nil {
		return errors.Join(err, os.Remove(f.Name()))
	}
	return nil
}

func ids(u *user.User) (uid, gid uint32, err error) {
	a, err := strconv.ParseUint(u.Uid, 10, 32)
	b, other := strconv.ParseUint(u.Gid, 10, 32)
	return uint32(a), uint32(b), errors.Join(err, other)
}

// Do runs a command of capiops as the service, because root would leave files
// there that the service could not write, or follow a link that it made.
func Do(ctx context.Context, out io.Writer, args ...string) error {
	return DoWith(ctx, os.Stdin, nil, out, args...)
}

// DoWith is Do for a command that reads something, or needs more variables.
func DoWith(ctx context.Context, in io.Reader, env []string, out io.Writer, args ...string) error {
	u, err := user.Lookup(Name)
	if err != nil {
		return err
	}
	uid, gid, err := ids(u)
	if err != nil {
		return err
	}
	c := exec.CommandContext(ctx, Program, args...)
	c.Dir = Dir
	c.Env = append(slices.Clone(env), "CAPIOPS_HOME="+Dir, "HOME="+Dir, "PATH="+os.Getenv("PATH"), "TERM="+os.Getenv("TERM"))
	if opens, err := unsealed(ctx, int(uid), int(gid)); err != nil {
		return err
	} else if opens != "" {
		defer os.RemoveAll(opens)
		c.Env = append(c.Env, vault.EnvCredentials+"="+opens)
	}
	c.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: gid}}
	c.Stdin, c.Stdout, c.Stderr = in, out, os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("the server could not do `cops %s`: %w", strings.Join(args, " "), err)
	}
	return nil
}

// unsealed gives the command the key of the vault, as systemd gives it to the
// service: in a directory that is only in memory. Empty is when systemd does not
// keep it.
func unsealed(ctx context.Context, uid, gid int) (dir string, err error) {
	if _, err := os.Lstat(key); errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	text, err := exec.CommandContext(ctx, "systemd-creds", "decrypt", "--name="+vault.Credential, key, "-").Output()
	if err != nil {
		return "", fmt.Errorf("the key of the vault, in %s, does not open: %w", key, err)
	}
	if dir, err = os.MkdirTemp(inMemory, "capiops-"); err != nil {
		return "", err
	}
	path := filepath.Join(dir, vault.Credential)
	if err := errors.Join(os.WriteFile(path, text, 0o400), os.Lchown(path, uid, gid), os.Lchown(dir, uid, gid)); err != nil {
		return "", errors.Join(err, os.RemoveAll(dir))
	}
	return dir, nil
}

const inMemory = "/run"

// Opened tells systemd that the server answers now. Outside of it, nothing.
func Opened() {
	at := os.Getenv("NOTIFY_SOCKET")
	if at == "" {
		return
	}
	c, err := net.Dial("unixgram", at)
	if err != nil {
		return
	}
	defer c.Close()
	_, _ = c.Write([]byte("READY=1"))
}

// Start also makes it come back with the computer. It ends when the server
// answers.
func Start(ctx context.Context) error {
	return errors.Join(run(ctx, "systemctl", "enable", "--quiet", Name), run(ctx, "systemctl", "restart", Name))
}

// Renew installs the program that is in its place now, with the unit that it
// brings, and ends when it answers.
func Renew(ctx context.Context) error {
	out, err := exec.CommandContext(ctx, Program, "server", "install").CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Uninstall keeps the data, the user that owns it and the program.
func Uninstall(ctx context.Context) error {
	if err := run(ctx, "systemctl", "disable", "--now", "--quiet", Name); err != nil {
		return err
	}
	if err := os.Remove(unit); err != nil {
		return err
	}
	return run(ctx, "systemctl", "daemon-reload")
}

// Show runs a command of systemd in this terminal.
func Show(ctx context.Context, name string, args ...string) error {
	c := exec.CommandContext(ctx, name, args...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

func run(ctx context.Context, name string, args ...string) error {
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}
