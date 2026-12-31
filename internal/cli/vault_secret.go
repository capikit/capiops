package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"charm.land/huh/v2"
	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/vault"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
	"golang.org/x/term"
)

// aSecret is what the options say of one. None of them has what is secret: that
// comes from stdin, from a file or from a question, and never stays in the
// history of the shell.
type aSecret struct {
	kind, user, description, expires string
	file, passwordFile               string
	certificate, chain               string
	fields                           []string
	generate, tasks, force           bool
}

func kindHelp() (out []string) {
	for _, k := range secret.Kinds {
		out = append(out, string(k.Kind)+"\t"+k.Help)
	}
	return out
}

func (x *aSecret) flags(c *cobra.Command) {
	f := c.Flags()
	f.StringVar(&x.user, "user", "", "who it is of, for a login or an ssh_key")
	f.StringVar(&x.description, "description", "", "what it is for, in one line. It is not secret")
	f.StringVar(&x.expires, "expires", "", "the last `day` that it is good, like 2030-01-31")
	f.BoolVar(&x.tasks, "allow-tasks", false, "the tasks can use the private key of this ssh_key too, and not only the hosts")
}

// into puts in a request what was said. An empty one is said too: it takes it out.
func (x *aSecret) into(c *cobra.Command, e *app.SecretEdit) (said bool) {
	is := func(name string) bool { return c.Flags().Changed(name) }
	if e.Fields == nil {
		e.Fields = map[string]string{}
	}
	if is("user") {
		e.Fields[secret.User], said = x.user, true
	}
	if is("description") {
		e.Description, said = &x.description, true
	}
	if is("expires") {
		e.Expires, said = &x.expires, true
	}
	if is("allow-tasks") {
		e.Tasks, said = &x.tasks, true
	}
	return said
}

func vaultSetCmd(o *options) *cobra.Command {
	var x aSecret
	c := &cobra.Command{
		Use: "set NAME", Short: "Save a secret (asks for the value, or reads it from stdin)", Args: takes("NAME"),
		Long: "Save a secret, or put another value in one that exists. The value is asked for, or comes from\nstdin or from a file. It is never an option: that would stay in the history of the shell.\n\n" +
			"--kind says what it is. Without it, it is a text, or what it already was:\n\n" +
			"  text         one secret text, or a whole file\n  token        the key of an API\n  login        a user and a password\n  ssh_key      a private SSH key, to get in the hosts\n  certificate  a certificate for HTTPS, with its key\n  fields       several secrets, with the names that you choose\n\n" +
			"--generate makes a key or a password that nobody sees.",
		Example:           "  cops vault set db_password\n  cops vault set production --kind ssh_key --user deploy --generate\n  cops vault set production --kind ssh_key --file ~/keys/production\n  cops vault set registry --kind login --user robot\n  cops vault set site --kind certificate --certificate site.crt --file site.key\n  cops vault set storage --kind fields --field access_key,secret_key",
		ValidArgsFunction: o.secretNames(),
	}
	c.RunE = o.with(func(ctx context.Context, cl *client, args []string) error {
		if err := cl.ready(ctx); err != nil {
			return err
		}
		name, e := args[0], app.SecretEdit{Kind: secret.Kind(x.kind), Generate: x.generate, Force: x.force}
		if e.Kind == "" {
			switch was, err := cl.secret(ctx, name); {
			case err == nil:
				e.Kind = was.Kind
			case !isNotFound(err):
				return err
			default:
				e.Kind = secret.Text
			}
		}
		info := secret.InfoOf(e.Kind)
		if info == nil {
			return fmt.Errorf("unknown kind %q: use %s", x.kind, strings.Join(secret.Names(), ", "))
		}
		x.into(c, &e)
		if err := x.read(ctx, cl, name, info, &e); err != nil {
			return err
		}
		var one app.SecretView
		save := func() error {
			return cl.unlocked(ctx, func() error { return cl.Do(ctx, http.MethodPut, "/secrets/"+url.PathEscape(name), e, &one) })
		}
		err := save()
		var used *api.Error
		if errors.As(err, &used) && used.Code == api.CodeUsed {
			if !interactive() {
				return fmt.Errorf("%w. To do it even so: the same command with --force", err)
			}
			ok, no := confirm("Lock capiops out of the hosts that use "+name+"?", "They only know the key of now. The safe way is to make another one with another name, put it on the hosts, change `access` to it, and then delete this one.\n\nWhere it is used:\n\n  "+strings.Join(atMost(usedBy(used.Uses)), "\n  "), "Replace it even so")
			if no != nil || !ok {
				return cmp.Or(no, errUnchanged)
			}
			e.Force = true
			err = save()
		}
		if err != nil {
			return err
		}
		o.say().done("Secret "+name+" saved", string(one.Kind))
		sayUse(o.say(), &one)
		return o.result(outcome{Kind: "secret", Name: name, Result: "saved", Detail: one})
	})
	f := c.Flags()
	f.StringVar(&x.kind, "kind", "", strings.Join(secret.Names(), ", "))
	f.BoolVar(&x.generate, "generate", false, "make a key, for an ssh_key, or a password, that nobody sees")
	f.BoolVar(&x.force, "force", false, "replace the key of an ssh_key without asking, also when hosts get in with it. They only know the one of before")
	f.StringVar(&x.file, "file", "", "read the value, or the private key, from this `file`")
	f.StringVar(&x.passwordFile, "password-file", "", "read the password of the private key from this `file`")
	f.StringVar(&x.certificate, "certificate", "", "the `file` of the certificate")
	f.StringVar(&x.chain, "chain", "", "the `file` with the certificates between this one and the authority")
	f.StringSliceVar(&x.fields, "field", nil, "the `names` of the fields, for the kind fields. Their values are asked for, or come from stdin as name: value")
	x.flags(c)
	for _, name := range []string{"file", "password-file", "certificate", "chain"} {
		_ = c.MarkFlagFilename(name)
	}
	c.MarkFlagsMutuallyExclusive("generate", "file")
	_ = c.RegisterFlagCompletionFunc("kind", cobra.FixedCompletions(kindHelp(), noFiles))
	return c
}

func vaultEditCmd(o *options) *cobra.Command {
	var x aSecret
	c := &cobra.Command{
		Use: "edit NAME", Short: "Change what is said of a secret, and not its value", Args: takes("NAME"),
		Example:           "  cops vault edit production --description \"the servers of the shop\"\n  cops vault edit github --expires 2030-01-31\n  cops vault edit github --expires \"\"",
		ValidArgsFunction: o.secretNames(),
	}
	c.RunE = o.with(func(ctx context.Context, cl *client, args []string) error {
		var e app.SecretEdit
		if !x.into(c, &e) {
			return errors.New("say what changes: --description, --expires, --user or --allow-tasks. For another value: `cops vault set " + args[0] + "`")
		}
		if _, err := cl.secret(ctx, args[0]); err != nil {
			return err
		}
		var one app.SecretView
		if err := cl.unlocked(ctx, func() error {
			return cl.Do(ctx, http.MethodPut, "/secrets/"+url.PathEscape(args[0]), e, &one)
		}); err != nil {
			return err
		}
		o.say().done("Secret "+args[0]+" changed", "its value is the same")
		return o.result(outcome{Kind: "secret", Name: args[0], Result: "changed", Detail: one})
	})
	x.flags(c)
	return c
}

func isNotFound(err error) bool {
	var e *api.Error
	return errors.As(err, &e) && e.Code == "not_found"
}

func (c *client) secret(ctx context.Context, name string) (one app.SecretView, err error) {
	return one, c.Do(ctx, http.MethodGet, "/secrets/"+url.PathEscape(name), nil, &one)
}

func (c *client) allSecrets(ctx context.Context) (all []app.SecretView, err error) {
	return all, c.Do(ctx, http.MethodGet, "/secrets", nil, &all)
}

// ready makes the vault, when there is none yet.
func (c *client) ready(ctx context.Context) error {
	var st vault.Status
	if err := c.home.Do(ctx, http.MethodGet, "/vault", nil, &st); err != nil {
		return err
	}
	if !st.Exists {
		return c.create(ctx)
	}
	return nil
}

// read finds the secret fields of a kind.
func (x *aSecret) read(ctx context.Context, c *client, name string, info *secret.Info, e *app.SecretEdit) error {
	for flag, on := range map[string]bool{"--certificate": x.certificate != "", "--chain": x.chain != ""} {
		if on && info.Kind != secret.Certificate {
			return fmt.Errorf("%s is only for the kind certificate", flag)
		}
	}
	if x.passwordFile != "" && info.Kind != secret.SSHKey {
		return errors.New("--password-file is only for the kind ssh_key")
	}
	if len(x.fields) > 0 && !info.Free {
		return errors.New("--field is only for the kind fields")
	}
	var err error
	if info.Kind == secret.Login && e.Fields[secret.User] == "" {
		if was, missing := c.secret(ctx, name); missing != nil || was.Kind != secret.Login {
			if !interactive() {
				return errors.New("say of which user it is, with --user")
			}
			var user string
			if err := ask(huh.NewInput().Title("User of " + name).Validate(filled).Value(&user)); err != nil {
				return err
			}
			e.Fields[secret.User] = user
		}
	}
	if x.generate {
		return nil
	}
	switch info.Kind {
	case secret.Fields:
		if x.file != "" {
			return errors.New("--file has one value: give the ones of the fields in stdin, as name: value, or type them")
		}
		return x.readFields(e)
	case secret.SSHKey:
		key, err := x.readKey("File with the private key")
		if err != nil {
			return err
		}
		e.Fields[secret.PrivateKey] = key
		if x.passwordFile != "" {
			password, err := readFile(x.passwordFile)
			e.Fields[secret.Password] = strings.TrimRight(password, "\r\n")
			return err
		}
		// Looked at here only to know whether to ask.
		if _, err := secret.OpenKey(key, ""); !errors.Is(err, secret.ErrLocked) {
			return nil // what else is wrong, the API says
		}
		if !interactive() {
			return errors.New("this key has a password: say the file that has it, with --password-file")
		}
		e.Fields[secret.Password], err = askPassword("Password of the key")
		return err
	case secret.Certificate:
		if x.certificate == "" {
			return errors.New("say where the certificate is: --certificate FILE. Its private key comes from --file or from stdin")
		}
		if e.Fields[string(secret.Certificate)], err = readFile(x.certificate); err != nil {
			return err
		}
		if x.chain != "" {
			if e.Fields[secret.Chain], err = readFile(x.chain); err != nil {
				return err
			}
		}
		e.Fields[secret.PrivateKey], err = x.readKey("File with the private key of the certificate")
		return err
	}
	field := info.Generates // the one that is secret in the others
	var value string
	if x.file != "" {
		value, err = readFile(x.file)
		value = strings.TrimRight(value, "\r\n")
	} else {
		value, err = readSecret(name)
	}
	if err == nil && value == "" {
		err = errors.New("the value is empty")
	}
	e.Fields[field] = value
	return err
}

func readFile(name string) (string, error) {
	if rest, ok := strings.CutPrefix(name, "~/"); ok { // typed in a question, where there is no shell
		if home, err := os.UserHomeDir(); err == nil {
			name = home + "/" + rest
		}
	}
	f, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, secret.Most+1))
	if err == nil && len(b) > secret.Most {
		err = fmt.Errorf("%s is too big for the vault, that takes up to %d KB", name, secret.Most>>10)
	}
	return string(b), err
}

// readKey never takes a key by typing: it has many lines, and a terminal would
// show them.
func (x *aSecret) readKey(question string) (string, error) {
	if x.file != "" {
		return readFile(x.file)
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return readStdin()
	}
	var path string
	if err := ask(huh.NewInput().Title(question).Description("Or run it again with --generate, for capiops to make a new one.").Placeholder("~/keys/production").Validate(filled).Value(&path)); err != nil {
		return "", err
	}
	return readFile(strings.TrimSpace(path))
}

func (x *aSecret) readFields(e *app.SecretEdit) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		text, err := readStdin()
		if err != nil {
			return err
		}
		if len(x.fields) == 1 {
			e.Fields[x.fields[0]] = strings.TrimRight(text, "\r\n")
			return nil
		}
		given := map[string]string{}
		if yaml.Unmarshal([]byte(text), &given) != nil { // the error would have a piece of it
			return errors.New("stdin has to have one field in each line, as name: value")
		}
		for f, v := range given {
			if len(x.fields) > 0 && !slices.Contains(x.fields, f) {
				return fmt.Errorf("stdin has the field %q, that --field does not", f)
			}
			e.Fields[f] = v
		}
		return nil
	}
	if len(x.fields) == 0 {
		var names string
		if err := ask(huh.NewInput().Title("Names of the fields, with commas").Placeholder("access_key,secret_key").Validate(filled).Value(&names)); err != nil {
			return err
		}
		for n := range strings.SplitSeq(names, ",") {
			x.fields = append(x.fields, strings.TrimSpace(n))
		}
	}
	for _, f := range x.fields {
		v, err := askPassword("Value of " + f)
		if err != nil {
			return err
		}
		e.Fields[f] = v
	}
	return nil
}

// sayUse is what to do now with a secret.
func sayUse(s *say, one *app.SecretView) {
	if one.Kind == secret.SSHKey {
		s.print("\n")
		s.letIn("each host", one.Fields[secret.User], one.Fields[secret.PublicKey])
	}
	if info := secret.InfoOf(one.Kind); info != nil && info.Access {
		s.text("To get in a host with it, in hosts.yaml: `access: %s`", one.Name)
	}
	if one.Kind != secret.SSHKey && len(one.Refs) > 0 {
		s.text("In a task: `${{ vault.%s }}`", strings.Join(one.Refs, " }}`, `${{ vault."))
	}
}

func dayOf(at *time.Time) string {
	if at == nil {
		return ""
	}
	return at.Local().Format(time.DateOnly)
}

func vaultListCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List the secrets, without the values", Args: takes(),
		RunE: o.with(func(ctx context.Context, c *client, _ []string) error {
			all, err := c.allSecrets(ctx)
			if err != nil {
				return err
			}
			rows := [][]string{{"NAME", "KIND", "USER", "USED BY", "EXPIRES", "UPDATED"}}
			for _, s := range all {
				used := "nothing"
				if n := len(usedBy(s.Uses)); n > 0 {
					used = count(n, "place")
				}
				rows = append(rows, []string{s.Name, string(s.Kind), cmp.Or(s.Fields[secret.User], "-"), used, cmp.Or(dayOf(s.Expires), "never"), s.Updated.Local().Format("2006-01-02 15:04")})
			}
			if err := o.list(all, rows, "No secrets yet. Save one with `cops vault set NAME`"); err != nil {
				return err
			}
			for _, s := range all {
				if s.Warning != "" {
					aside().warn("the secret %s %s", s.Name, s.Warning)
				}
			}
			return nil
		}),
	}
}

// atMost cuts a long list.
func atMost(places []string) []string {
	if len(places) > 10 {
		return append(places[:10:10], fmt.Sprintf("and %d more", len(places)-10))
	}
	return places
}

// usedBy are the places where a secret is used, each one once.
func usedBy(uses []project.Use) (out []string) {
	for _, u := range uses {
		if p := u.String(); !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

func vaultShowCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use: "show NAME", Short: "Show what is known of a secret, and where it is used. Never its value", Args: takes("NAME"),
		ValidArgsFunction: o.secretNames(),
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			x, err := c.secret(ctx, args[0])
			if err != nil {
				return err
			}
			if o.data() {
				return o.write(x)
			}
			when := func(at *time.Time, by string) string {
				if at == nil {
					return "not known"
				}
				text := at.Local().Format("2006-01-02 15:04")
				if by != "" {
					text += ", by " + by
				}
				return text
			}
			rows := [][]string{{"name", x.Name}, {"kind", string(x.Kind)}}
			if x.Description != "" {
				rows = append(rows, []string{"description", x.Description})
			}
			for _, f := range []string{secret.User, secret.Fingerprint} {
				if v := x.Fields[f]; v != "" {
					rows = append(rows, []string{f, v})
				}
			}
			rows = append(rows, []string{"secret", strings.Join(x.Hidden, ", "), "never shown"})
			if x.Kind == secret.SSHKey {
				rows = append(rows, []string{"tasks", map[bool]string{true: "can use the private key", false: "cannot use the private key"}[x.Tasks]})
			}
			expires := []string{"expires", cmp.Or(dayOf(x.Expires), "never")}
			rows = append(rows, expires, []string{"created", when(x.Created, x.CreatedBy)}, []string{"updated", when(&x.Updated, x.UpdatedBy)}, []string{"last used", lastUsed(x.Used)})
			if x.About().ForAccess() == nil {
				rows = append(rows, []string{"in a host", "`access: " + x.Name + "`"})
			}
			if len(x.Refs) > 0 {
				rows = append(rows, []string{"in a task", "`${{ vault." + strings.Join(x.Refs, " }}`, `${{ vault.") + " }}`"})
			}
			s := o.say()
			s.fields(rows)
			if where := usedBy(x.Uses); len(where) > 0 {
				s.section("Used by")
				for _, p := range where {
					s.text("  %s", p)
				}
			} else {
				s.text("\nNothing uses it.")
			}
			if key := x.Fields[secret.PublicKey]; key != "" {
				s.print("\n")
				s.value("The public key, for the ~/.ssh/authorized_keys of the hosts:", key)
			}
			if x.Warning != "" {
				aside().warn("it %s", x.Warning)
			}
			return nil
		}),
	}
}

func vaultDeleteCmd(o *options) *cobra.Command {
	var force bool
	c := &cobra.Command{
		Use: "delete NAME", Aliases: []string{"rm"}, Short: "Delete a secret. One that is used stays, unless you insist", Args: takes("NAME"),
		ValidArgsFunction: o.secretNames(),
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			sure := force
			if interactive() && !force {
				x, err := c.secret(ctx, args[0])
				if err != nil {
					return err
				}
				about := "This cannot be undone. Nothing uses it."
				if where := usedBy(x.Uses); len(where) > 0 {
					sure = true // that is what is asked
					about = "This cannot be undone, and what uses it stops working:\n\n  " + strings.Join(atMost(where), "\n  ")
				}
				ok, err := confirm("Delete "+args[0]+"?", about, "Delete")
				if err != nil || !ok {
					return cmp.Or(err, errUnchanged)
				}
			}
			err := c.Do(ctx, http.MethodDelete, fmt.Sprintf("/secrets/%s?force=%t", url.PathEscape(args[0]), sure), nil, nil)
			var e *api.Error
			if errors.As(err, &e) && e.Code == api.CodeUsed {
				return fmt.Errorf("%w. To delete it even so: `cops vault delete %s --force`", err, args[0])
			}
			if err != nil {
				return err
			}
			o.say().done("Secret "+args[0]+" deleted", "")
			return o.result(outcome{Kind: "secret", Name: args[0], Result: "deleted"})
		}),
	}
	c.Flags().BoolVar(&force, "force", false, "delete it without asking, also when something uses it")
	return c
}
