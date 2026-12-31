package app

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/proto"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
	"golang.org/x/crypto/ssh"
)

// answers is a server that only says who it is.
func answers(t *testing.T, at string) (port int, stop func()) {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	conf := &ssh.ServerConfig{NoClientAuth: true}
	conf.AddHostKey(signer)
	l, err := net.Listen("tcp", at)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() { _, _, _, _ = ssh.NewServerConn(c, conf); _ = c.Close() }()
		}
	}()
	_, p, _ := net.SplitHostPort(l.Addr().String())
	port, _ = strconv.Atoi(p)
	return port, func() { _ = l.Close() }
}

func TestKeepHost(t *testing.T) {
	h := at(t, t.TempDir(), false)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(t.TempDir(), "conf")
	save(t, conf, "UserKnownHostsFile "+conf+".none\n")
	save(t, filepath.Join(a.Dir, "config.yaml"), "ssh_config: "+conf+"\n")
	save(t, filepath.Join(a.Dir, "hosts.yaml"), "hosts:\n  mine: # do not touch\n")
	save(t, filepath.Join(a.Dir, "hosts/hand.yaml"), "hosts: {hand: }\n")
	port, stop := answers(t, "127.0.0.1:0")
	one := proto.Host{Name: "vm1", Address: "127.0.0.1", Port: port, User: "root", Groups: []string{"k3s"}, Trust: true}
	gone := proto.Host{Name: "vm1", Absent: true}
	step := func(h proto.Host, check, changed bool, want string) {
		t.Helper()
		got, detail, err := a.keepHost(t.Context(), h, check)
		if err != nil {
			detail = err.Error()
		}
		if got != changed || !strings.Contains(detail, want) || want == "" && detail != "" {
			t.Errorf("%v %q", got, detail)
		}
	}
	file := filepath.Join(a.Dir, "hosts/vm1.yaml")

	step(one, true, true, "in hosts/vm1.yaml")
	if _, err := os.Stat(file); err == nil {
		t.Fatal("--check wrote it")
	}
	step(one, false, true, "in hosts/vm1.yaml")
	step(one, false, false, "")
	step(one, true, false, "")
	p, err := a.Project()
	if err != nil {
		t.Fatal(err)
	}
	if x := p.Hosts["vm1"]; x == nil || x.Port != port || x.User != "root" || !slices.Contains(x.Groups, "k3s") || x.File != "hosts/vm1.yaml" {
		t.Errorf("%+v", x)
	}
	if id, err := a.HostIdentity(t.Context(), "vm1"); err != nil || !id.Known {
		t.Errorf("%+v %v", id, err)
	}
	one.User = "ana"
	step(one, false, true, "in hosts/vm1.yaml")

	// Another machine in the same place is refused, until the old one is gone.
	stop()
	_, stop = answers(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	defer stop()
	step(one, false, false, "another identity")
	step(gone, true, true, "from hosts/vm1.yaml")
	step(gone, false, true, "from hosts/vm1.yaml")
	step(gone, false, false, "")
	if _, err := os.Stat(file); err == nil {
		t.Error("it is still there")
	}
	step(one, false, true, "in hosts/vm1.yaml")

	// A credential has to be there, and to open hosts.
	if err := a.Vault.Create(t.Context(), "a long password"); err != nil {
		t.Fatal(err)
	}
	one.Access = "production"
	step(one, true, false, "no credential called production")
	if _, err := a.SaveSecret(t.Context(), Owner.In("shop"), "production", SecretEdit{Kind: secret.SSHKey, Generate: true}); err != nil {
		t.Fatal(err)
	}
	step(one, false, true, "in hosts/vm1.yaml")
	if p, err := a.Project(); err != nil || p.Hosts["vm1"].Credential != "production" {
		t.Error(p, err)
	}
	if x, err := a.Secret(t.Context(), "production"); err != nil || len(x.Uses) != 1 || x.Uses[0].Name != "vm1" {
		t.Errorf("%+v %v", x, err)
	}

	// What a person wrote stays.
	for _, name := range []string{"mine", "hand"} {
		for _, absent := range []bool{true, false} {
			step(proto.Host{Name: name, Address: "x", Absent: absent}, false, false, "does not change")
		}
	}
	var said []string
	all, err := a.home.Store.Changes(t.Context(), store.WhichChanges{Project: "shop"}, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range all {
		said = append(said, c.Action+" "+c.Target)
	}
	if got := strings.Join(said, ", "); !strings.Contains(got, "host create vm1") || !strings.Contains(got, "host edit vm1") || !strings.Contains(got, "host delete vm1") || !strings.Contains(got, "host trust vm1") {
		t.Error(got)
	}
}

// An agent cannot take a host out of the protection by another file.
func TestAgentHostFiles(t *testing.T) {
	h := at(t, t.TempDir(), true)
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	a, err := h.Project("shop")
	if err != nil {
		t.Fatal(err)
	}
	made := project.HostText(project.HostEntry{Name: "vm1", Address: "192.0.2.1", Groups: []string{"production"}})
	save(t, filepath.Join(a.Dir, "hosts/vm1.yaml"), made)
	save(t, filepath.Join(a.Dir, "config.yaml"), "approval: [production]\n")
	agent := Asking(context.WithoutCancel(t.Context()), Asker{Name: "ana", Agent: true})
	if err := a.agentGuard(agent, "hosts/vm1.yaml", "hosts: {vm1: {address: 192.0.2.1}}"); err == nil {
		t.Error("out of the group")
	}
	if err := a.agentGuard(agent, "hosts/other.yaml", "hosts: {b: }"); err != nil {
		t.Error(err)
	}
	if err := a.agentGuard(agent, "config.yaml", "approval: [production]\nhost_dirs: [/tmp]\n"); err == nil {
		t.Error("other directories")
	}
	if err := a.SetSetting(agent, "host_dirs", "/tmp"); err == nil {
		t.Error("the setting")
	}
	for _, x := range []proto.Host{{Name: "vm1", Absent: true}, {Name: "vm1", Address: "192.0.2.9", Groups: []string{"production"}}} {
		if _, _, err := a.keepHost(agent, x, false); err == nil {
			t.Errorf("%+v", x)
		}
	}
}
