package remote

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMakeKey(t *testing.T) {
	user := t.TempDir()
	t.Setenv("HOME", user)
	if got := PublicKey(); got != "" {
		t.Error(got)
	}
	if err := MakeKey("capiops@test"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(user, ".ssh", keyName)
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Error(info, err)
	}
	mine := PublicKey()
	if !strings.HasPrefix(mine, "ssh-ed25519 ") || !strings.HasSuffix(mine, " capiops@test") {
		t.Error(mine)
	}
	// The one of the system reads it, and the two halves are of each other.
	if _, err := exec.LookPath("ssh-keygen"); err == nil {
		out, err := exec.Command("ssh-keygen", "-y", "-P", "", "-f", path).CombinedOutput()
		if err != nil || strings.Fields(string(out))[1] != strings.Fields(mine)[1] {
			t.Error(string(out), err)
		}
	}
	if err := MakeKey("other"); err != nil || PublicKey() != mine {
		t.Error("the key was changed", err)
	}
}
