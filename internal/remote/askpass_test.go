package remote

import "testing"

func TestAnswerTo(t *testing.T) {
	for question, want := range map[string]string{
		"root@10.0.0.1's password: ":                                            "senha",
		"(root@10.0.0.1) Password: ":                                            "senha",
		"root@10.0.0.10's password: ":                                           "",
		"root@salto's password: ":                                               "",
		"Enter passphrase for key '/x/id_ed25519': ":                            "chave",
		"Are you sure you want to continue connecting (yes/no/[fingerprint])? ": "",
		// Written by a server on the way, that wants what is not its own.
		"(root@salto) root@10.0.0.1's password: ":       "",
		"(root@salto) (root@10.0.0.1) Password: ":       "",
		"password for x@10.0.0.1'":                      "",
		"(root@10.0.0.1) Enter passphrase for key '/x'": "",
		"(root@salto) Enter passphrase for key '/x': ":  "",
		"Your passphrase, please: ":                     "",
		"(root@salto) x\nroot@10.0.0.1's password: ":    "",
	} {
		if got := answerTo(question, "10.0.0.1", "senha", "chave"); got != want {
			t.Errorf("%q: %q", question, got)
		}
	}
}
