package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
)

func withVault(t *testing.T) (*App, func(name string, e SecretEdit)) {
	t.Helper()
	h := at(t, t.TempDir(), false)
	if err := errors.Join(h.Create("shop", ""), h.Vault.Create(t.Context(), "a long password")); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	return a, func(name string, e SecretEdit) {
		t.Helper()
		if _, err := a.SaveSecret(t.Context(), Owner.In("shop"), name, e); err != nil {
			t.Fatal(err)
		}
	}
}

// What is known of a secret: who changed it, when it was used, more or less, and
// what needs it, also in what the server runs by itself.
func TestWhatIsKnown(t *testing.T) {
	a, set := withVault(t)
	ctx := Asking(t.Context(), Asker{Name: "ana"})
	set("x", SecretEdit{Value: new("1"), Expires: new(time.Now().AddDate(0, 0, 3).Format(time.DateOnly))})
	if _, err := a.SaveSecret(ctx, Owner.In("shop"), "x", SecretEdit{Value: new("2")}); err != nil {
		t.Fatal(err)
	}
	if err := a.Store.AddSchedule(ctx, store.Schedule{Name: "nightly", Task: "t", When: "every day at 03:00", Next: new(time.Now().Add(time.Hour)), Vars: map[string]string{"p": "${{ vault.x }}"}}); err != nil {
		t.Fatal(err)
	}
	x, err := a.Secret(ctx, "x")
	if err != nil || x.UpdatedBy != "ana" || x.CreatedBy == "ana" || x.Used != nil || !strings.HasPrefix(x.Warning, "expires on ") {
		t.Errorf("%+v %v", x, err)
	}
	var used *UsedError
	if err := a.DeleteSecret(ctx, "x", false); !errors.As(err, &used) || !strings.HasSuffix(err.Error(), "stop working: schedule nightly") {
		t.Error(err)
	}
	if err := a.Store.UseSecrets(ctx, []string{"x"}); err != nil {
		t.Fatal(err)
	}
	first, _ := a.Secret(ctx, "x")
	time.Sleep(5 * time.Millisecond)
	if err := a.Store.UseSecrets(ctx, []string{"x"}); err != nil {
		t.Fatal(err)
	}
	if again, _ := a.Secret(ctx, "x"); first.Used == nil || !again.Used.Equal(*first.Used) {
		t.Error("each use is written, and not only one in an hour")
	}
}

// An open credential says to ssh who gets in, and never what ssh would take as an
// option. It is another one after it is written again.
func TestCredential(t *testing.T) {
	a, set := withVault(t)
	set("site", SecretEdit{Kind: secret.Login, Fields: map[string]string{"user": "robot", "password": "one"}})
	open := a.credential(t.Context(), &opened{})
	one, err := open("site")
	if err != nil || one.User != "robot" || one.Password != "one" || one.Key != nil {
		t.Fatalf("%+v %v", one, err)
	}
	revise := a.revise(t.Context())
	before := revise("site.password")
	set("site", SecretEdit{Fields: map[string]string{"password": "one"}})
	if two, err := open("site"); err != nil || two.Revision == one.Revision || revise("site.password") == before || revise("nope") != "" {
		t.Error("the connection of before would be used", err)
	}
	set("bad", SecretEdit{Kind: secret.Login, Fields: map[string]string{"user": "-oProxyCommand=id", "password": "one"}})
	if _, err := open("bad"); err == nil {
		t.Error("an option of ssh as a user")
	}
	set("text", SecretEdit{Value: new("x")})
	if _, err := open("text"); err == nil || !strings.Contains(err.Error(), "of the kind text") {
		t.Error(err)
	}
	set("key", SecretEdit{Kind: secret.SSHKey, Generate: true})
	if k, err := open("key"); err != nil || k.Key == nil || len(k.Hide) != 1 || !strings.Contains(k.Hide[0], "PRIVATE KEY") {
		t.Errorf("%v", err)
	}
}

// A password goes to nobody before a person confirms who the server is, and what
// is only a trial is not trusted later.
func TestTryAccess(t *testing.T) {
	a, set := withVault(t)
	ctx, none := t.Context(), filepath.Join(t.TempDir(), "none")
	conf := filepath.Join(t.TempDir(), "conf")
	save(t, conf, "UserKnownHostsFile "+none+"\n")
	save(t, filepath.Join(a.Dir, "config.yaml"), "ssh_config: "+conf+"\n")
	set("site", SecretEdit{Kind: secret.Login, Fields: map[string]string{"user": "robot", "password": "one"}})
	port, stop := answers(t, "127.0.0.1:0")
	defer stop()
	in := Try{Address: "127.0.0.1", Port: port, Access: "site"}
	refused := func(want string, in Try) {
		t.Helper()
		if got, err := a.TryAccess(ctx, in); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v %v", got, err)
		}
	}
	refused("nobody confirmed", in)
	in.Trust = "SHA256:another"
	refused("", in)
	id, err := a.Identity(ctx, NewHost{Address: in.Address, Port: port})
	if err != nil {
		t.Fatal(err)
	}
	in.Trust = id.Fingerprint
	in.Access = "nope"
	refused("no credential called nope", in)
	in.Access, in.Address = "site", "-oProxyCommand=id"
	refused("", in)
	in.Address = "127.0.0.1"
	if got, err := a.TryAccess(ctx, in); err != nil || got.OK || got.Message == "" { // it lets in, and closes
		t.Errorf("%+v %v", got, err)
	}
	if id, err := a.Identity(ctx, NewHost{Address: in.Address, Port: port}); err != nil || id.Known {
		t.Error("the trial was kept as trust", err)
	}
	if _, err := os.Stat(none); err == nil {
		t.Error("something was written in the known hosts of the person")
	}
}
