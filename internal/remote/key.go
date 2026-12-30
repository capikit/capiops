package remote

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
)

// keyName is the one that ssh looks for by itself.
const keyName = "id_ed25519"

func sshDir() (string, error) {
	user, err := os.UserHomeDir()
	return filepath.Join(user, ".ssh"), err
}

// PublicKey is what goes in the authorized_keys of the hosts, for who runs this
// program to get in. It is empty when there is none with the usual name.
func PublicKey() string {
	dir, err := sshDir()
	if err != nil {
		return ""
	}
	for _, name := range []string{keyName, "id_ecdsa", "id_rsa"} {
		if text, err := os.ReadFile(filepath.Join(dir, name+".pub")); err == nil {
			return strings.TrimSpace(string(text))
		}
	}
	return ""
}

// MakeKey makes one for a server that has none, as ssh-keygen would. A key that
// is there is never touched.
func MakeKey(comment string) error {
	dir, err := sshDir()
	if err != nil {
		return err
	}
	if have, err := filepath.Glob(filepath.Join(dir, "id_*")); err != nil || len(have) > 0 {
		return err
	}
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	block, err := ssh.MarshalPrivateKey(private, comment)
	if err != nil {
		return err
	}
	open, err := ssh.NewPublicKey(public)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(dir, keyName)
	if err := create(path, pem.EncodeToMemory(block), 0o600); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return nil
		}
		return err
	}
	return create(path+".pub", []byte(strings.TrimSpace(string(ssh.MarshalAuthorizedKey(open)))+" "+comment+"\n"), 0o644)
}

func create(path string, text []byte, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = f.Write(text)
	return errors.Join(err, f.Close())
}
