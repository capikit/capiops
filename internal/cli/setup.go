package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/dnscert"
	"github.com/capikit/capiops/internal/service"
	"github.com/capikit/capiops/internal/vault"
	"github.com/spf13/cobra"
)

// What setup.yaml needs and never has in it.
const (
	envDNSToken = "CAPIOPS_DNS_TOKEN"
	envGitToken = "CAPIOPS_GIT_TOKEN"

	envOIDCSecret   = "CAPIOPS_OIDC_SECRET"
	envLDAPPassword = "CAPIOPS_LDAP_PASSWORD"
)

const setupHelp = "a `file` that says how a new server begins: its name, its projects and its users, or a backup"

// beginning is setup.yaml with all that it needs, already checked.
type beginning struct {
	Text    []byte           `json:"text"`
	Secrets app.SetupSecrets `json:"secrets"`

	setup  *app.Setup
	backup *os.File
}

func (b *beginning) Close() {
	if b.backup != nil {
		_ = b.backup.Close()
	}
}

// readBeginning asks for what is missing, before anything is done. password is the
// one that the environment had, before the vault took it out of there.
func readBeginning(path, password string) (b *beginning, err error) {
	b = &beginning{}
	if b.Text, err = os.ReadFile(path); err != nil {
		return nil, err
	}
	if b.setup, err = app.ReadSetup(b.Text); err != nil {
		return nil, err
	}
	need := func(name, question string, must bool) (string, error) {
		value, err := secretFromEnv(name)
		if err != nil || value != "" || !must {
			return value, err
		}
		if !fancy(os.Stdin) || !fancy(os.Stderr) {
			return "", fmt.Errorf("something that setup.yaml needs is missing: set %s", name)
		}
		return askPassword(question)
	}
	if name := b.setup.Domain; name != "" {
		if b.Secrets.DNSToken, err = need(envDNSToken, "Token of your account in "+dnscert.SiteOf(name), true); err != nil {
			return nil, err
		}
	}
	if b.Secrets.OIDCSecret, b.Secrets.LDAPPassword, err = companySecrets(b.setup.SignIn, need); err != nil {
		return nil, err
	}
	// A public repository needs none, and a wrong one is only known later.
	if b.Secrets.GitToken, err = need(envGitToken, "", false); err != nil {
		return nil, err
	}
	if hosts := b.setup.GitHosts(); b.Secrets.GitToken != "" && len(hosts) > 1 {
		return nil, fmt.Errorf("%s would go to %s, and a token is only for one place: bring the projects of one of them, and the others later", envGitToken, strings.Join(hosts, " and "))
	}
	if at := b.setup.Restore; at != "" {
		if !filepath.IsAbs(at) {
			at = filepath.Join(filepath.Dir(path), at)
		}
		if b.backup, err = os.Open(at); err != nil {
			return nil, fmt.Errorf("the backup of setup.yaml: %w", err)
		}
		if b.Secrets.Password = password; password != "" {
			return b, nil
		}
		if b.Secrets.Password, err = need(vault.EnvPassword, "Password of the backup", true); err != nil {
			b.Close()
			return nil, err
		}
	}
	return b, nil
}

// begin does it in the directory of the server, that nobody has open.
func (b *beginning) begin(ctx context.Context, h *app.Home, from io.Reader) (out app.Begun, err error) {
	if err := h.Vault.Serve(ctx); err != nil {
		return out, err
	}
	err = during("Doing what setup.yaml says", "Did what setup.yaml says", func() error {
		out, err = h.Begin(ctx, b.setup, b.Secrets, from)
		return err
	})
	return out, err
}

// send gives all of it to beginCmd, that runs as the service: the files can be of
// somebody else, and the secrets are seen by nobody on the way.
func (b *beginning) send(ctx context.Context) error {
	line, err := json.Marshal(b)
	if err != nil {
		return err
	}
	in := io.Reader(bytes.NewReader(append(line, '\n')))
	if b.backup != nil {
		in = io.MultiReader(in, b.backup)
	}
	if err := service.DoWith(ctx, in, nil, os.Stdout, "server", "begin"); err != nil {
		return errFailed // it was said there
	}
	return nil
}

// beginCmd is the other side of send.
func beginCmd() *cobra.Command {
	return &cobra.Command{
		Use: "begin", Short: "Do what setup.yaml says, for `cops server install`", Hidden: true, Args: takes(),
		RunE: func(cmd *cobra.Command, _ []string) (err error) {
			if os.Getenv(envHome) == "" {
				return errors.New("this is a part of `sudo cops server install --setup setup.yaml`")
			}
			in := bufio.NewReader(os.Stdin)
			line, err := in.ReadBytes('\n')
			if err != nil {
				return err
			}
			b := &beginning{}
			if err := json.Unmarshal(line, b); err != nil {
				return err
			}
			if b.setup, err = app.ReadSetup(b.Text); err != nil {
				return err
			}
			h, err := openHome(true)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, h.Close()) }()
			did, err := b.begin(cmd.Context(), h, in)
			if err != nil {
				return err
			}
			where, print, err := whereItIs(cmd.Context(), h)
			if err != nil {
				return err
			}
			sayBegun(did, where, print, true)
			return nil
		},
	}
}

// sayBegun shows the codes only to a person: this can go to a log.
func sayBegun(x app.Begun, where, print string, codes bool) {
	s := out()
	s.print("\n")
	if x.Restored {
		s.text("The backup is back: %s, with its users and its vault.\n", strings.Join(x.Projects, ", "))
	} else if len(x.Projects) > 0 {
		s.text("Projects: %s\n", strings.Join(x.Projects, ", "))
	}
	for _, p := range x.Problems {
		aside().warn("%s", p)
	}
	if !codes {
		return
	}
	s.value("The address:", where)
	if len(x.Invitations) > 0 {
		rows := [][]string{{"NAME", "ROLE", "CODE"}}
		for _, i := range x.Invitations {
			rows = append(rows, []string{i.Name, i.Role, i.Code})
		}
		showTable(os.Stdout, fancy(os.Stdout), rows)
		s.text("\nGive each one their code, in a private way. They open the address, choose \"I have a code\", and\nchoose a password that only they know. A code is good only once, and until %s.", x.Invitations[0].Until.Local().Format("2006-01-02 15:04"))
	}
	if print != "" {
		s.text("The browser warns that it does not know the certificate: that is expected, because this server\nmade it. To check it: `%s`", statusCommand())
	}
}

// setUp is for a server that opens in this process. One that is not new goes on as
// it is, because a container has the same command every time.
func (s *server) setUp(ctx context.Context, h *app.Home, password string) error {
	if s.setup == "" {
		return nil
	}
	if empty, err := h.IsNew(ctx); err != nil {
		return err
	} else if !empty {
		out().text("This server began already, so %s was not read.", s.setup)
		return nil
	}
	b, err := readBeginning(s.setup, password)
	if err != nil {
		return err
	}
	defer b.Close()
	did, err := b.begin(ctx, h, b.backup)
	if err != nil {
		return err
	}
	where, print, err := whereItIs(ctx, h)
	if err != nil {
		return err
	}
	sayBegun(did, where, print, interactive())
	return nil
}
