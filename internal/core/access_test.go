package core

import (
	"testing"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/secret"
)

// A credential is all that gets in the host, and what it has is never shown, not
// even when nobody of the task uses it: the host can print what it was given.
func TestCredentialOfAHost(t *testing.T) {
	text, err := secret.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	key, err := secret.OpenKey(text, "")
	if err != nil {
		t.Fatal(err)
	}
	opened := 0
	hide := &hidden{}
	open := hide.credentials(func(string) (Credential, error) {
		opened++
		return Credential{User: "robot", Password: "p4ss-word", Key: &key, Revision: "7", Hide: []string{"p4ss-word", text}}, nil
	})
	vault := project.Secrets(func(ref string) (string, error) { return "of " + ref, nil })
	h := &project.Host{Name: "a"}
	h.Credential, h.SudoPassword = "production", "sudo"
	for range 2 {
		o, err := Access(h, remote.Options{Sudo: true}, vault, open)
		if err != nil || o.User != "robot" || o.Password != "p4ss-word" || o.Key != &key || !o.Only || o.Revision != "7" || o.SudoPassword != "of sudo" || o.KeyPassword != "" {
			t.Errorf("%+v %v", o, err)
		}
	}
	if opened != 1 {
		t.Errorf("it was opened %d times", opened)
	}
	if got := hide.in("I got p4ss-word and\n" + text); got != "I got *** and\n***\n" && got != "I got *** and\n***" {
		t.Errorf("%q", got)
	}
	if _, err := Access(h, remote.Options{}, vault, nil); err == nil {
		t.Error("without the vault, it goes in some other way")
	}
	// This computer gets the credentials of nobody.
	h.Here = true
	if o, err := Access(h, remote.Options{Sudo: true}, vault, open); err != nil || o.Only || o.Password+o.SudoPassword != "" || o.Key != nil {
		t.Errorf("%+v %v", o, err)
	}
}
