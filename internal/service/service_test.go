package service

import (
	"strings"
	"testing"
)

func TestText(t *testing.T) {
	const line = "LoadCredentialEncrypted=capiops.server_key:/etc/credstore.encrypted/capiops.server_key\n"
	if n := strings.Count(text(true), line); n != 1 || strings.Index(text(true), line) > strings.Index(text(true), "[Install]") {
		t.Error(text(true))
	}
	if strings.Contains(text(false), "Credential") {
		t.Error("an older systemd does not know it")
	}
	if !strings.Contains(unitText, "\nKillMode=mixed\n") {
		t.Error("systemd would stop the ssh of a run before the server does")
	}
}
