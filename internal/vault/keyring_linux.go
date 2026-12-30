package vault

import (
	"runtime"

	"golang.org/x/sys/unix"
)

// The keyring of the kernel holds a key only in memory, only for this user, and
// drops it by itself when its time ends or the computer restarts.

const (
	keyType = "user"
	// All for who has it at hand, and for the same user: view, read, search and
	// set attributes, which is what renews the time.
	keyPerm = 0x3f2b0000
)

func hold(name string, secret []byte, seconds int) error {
	// The keyring of the process belongs to a thread until it is shared.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// First where it can be changed, and only then where others find it.
	id, err := unix.AddKey(keyType, name, secret, unix.KEY_SPEC_THREAD_KEYRING)
	if err != nil {
		return err
	}
	defer func() { _, _ = unix.KeyctlInt(unix.KEYCTL_UNLINK, id, unix.KEY_SPEC_THREAD_KEYRING, 0, 0) }()
	if err := unix.KeyctlSetperm(id, keyPerm); err != nil {
		return err
	}
	if _, err := unix.KeyctlInt(unix.KEYCTL_SET_TIMEOUT, id, seconds, 0, 0); err != nil {
		return err
	}
	_, err = unix.KeyctlInt(unix.KEYCTL_LINK, id, unix.KEY_SPEC_USER_KEYRING, 0, 0)
	return err
}

func held(name string, seconds int) []byte {
	id, err := unix.KeyctlSearch(unix.KEY_SPEC_USER_KEYRING, keyType, name, 0)
	if err != nil {
		return nil
	}
	buf := make([]byte, 64)
	n, err := unix.KeyctlBuffer(unix.KEYCTL_READ, id, buf, 0)
	if err != nil || n > len(buf) {
		return nil
	}
	_, _ = unix.KeyctlInt(unix.KEYCTL_SET_TIMEOUT, id, seconds, 0, 0)
	return buf[:n]
}

func drop(name string) {
	if id, err := unix.KeyctlSearch(unix.KEY_SPEC_USER_KEYRING, keyType, name, 0); err == nil {
		_, _ = unix.KeyctlInt(unix.KEYCTL_INVALIDATE, id, 0, 0, 0)
	}
}
