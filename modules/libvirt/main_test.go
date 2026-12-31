package main

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/pkg/sdk"
)

const (
	uri = "qemu:///system"
	key = "ssh-ed25519 AAAAC3Nz test"
	mib = 1 << 20
)

// fake is a libvirt in memory: what virsh would say, and what it did.
type fake struct {
	t        *testing.T
	nets     map[string]*fakeNet
	vms      map[string]*fakeVM
	vols     map[string]*volume
	did      []string
	fails    string // the first word of what goes wrong
	deaf     bool   // it does not turn off
	uploaded []byte
}

type fakeNet struct {
	xml       string
	on, start bool
}

type fakeVM struct {
	xml   vmXML
	state string
	start bool
}

func newFake(t *testing.T) *fake {
	sleep = func(time.Duration) {}
	image := &volume{Name: "ubuntu.img", Capacity: amount{"bytes", 3 << 30}, Path: "/pool/ubuntu.img"}
	image.Format.Type = "qcow2"
	return &fake{t: t, vms: map[string]*fakeVM{}, vols: map[string]*volume{"ubuntu.img": image}, nets: map[string]*fakeNet{
		"default": {on: true, start: true, xml: `<network><name>default</name><forward mode='nat'/><ip address='192.168.122.1' netmask='255.255.255.0'><dhcp><range start='192.168.122.2' end='192.168.122.254'/></dhcp></ip></network>`},
	}}
}

func lines[V any](m map[string]V) string {
	return strings.Join(slices.Sorted(maps.Keys(m)), "\n")
}

func (f *fake) run(program string, args ...string) (string, error) {
	if program != "virsh" || !slices.Equal(args[:3], []string{"-q", "-c", uri}) {
		f.t.Fatal(program, args)
	}
	args = args[3:]
	if !slices.Contains([]string{"list", "net-list", "dumpxml", "net-dumpxml", "net-info", "dominfo", "domstate", "vol-list", "vol-dumpxml", "domifaddr", "pool-refresh"}, args[0]) {
		f.did = append(f.did, args[0])
	}
	if args[0] == f.fails {
		return "", errors.New("virsh: it went wrong")
	}
	last := args[len(args)-1]
	file := func() []byte {
		b, err := os.ReadFile(last)
		if err != nil {
			f.t.Fatal(err)
		}
		return b
	}
	number := func(s string) int64 {
		n, err := strconv.ParseInt(strings.TrimSuffix(s, "b"), 10, 64)
		if err != nil {
			f.t.Fatal(err)
		}
		return n
	}
	domain := func(name string) *fakeVM {
		if f.vms[name] == nil {
			f.t.Fatalf("%v: there is no machine %s", args, name)
		}
		return f.vms[name]
	}
	switch args[0] {
	case "list":
		return lines(f.vms) + "\n", nil
	case "net-list":
		return lines(f.nets) + "\n\n", nil
	case "net-dumpxml":
		return f.nets[last].xml, nil
	case "net-info":
		yes := map[bool]string{true: "yes", false: "no"}
		return fmt.Sprintf("Name: %s\nActive:         %s\nPersistent:     yes\nAutostart:      %s\n", last, yes[f.nets[last].on], yes[f.nets[last].start]), nil
	case "net-define":
		var n netXML
		if err := xml.Unmarshal(file(), &n); err != nil {
			f.t.Fatal(err)
		}
		f.nets[n.Name] = &fakeNet{xml: string(file())}
	case "net-start":
		f.nets[last].on = true
	case "net-autostart":
		f.nets[last].start = true
	case "net-destroy":
		f.nets[last].on = false
	case "net-undefine":
		delete(f.nets, last)
	case "vol-list":
		out := ""
		for name, v := range f.vols {
			out += " " + name + "   " + v.Path + "\n"
		}
		return out, nil
	case "vol-dumpxml":
		for name, v := range f.vols {
			if last == name || last == v.Path {
				b, err := xml.Marshal(v)
				return string(b), err
			}
		}
		return "", errors.New("virsh: no storage vol")
	case "vol-create-as":
		f.vols[args[4]] = &volume{Name: args[4], Path: "/pool/" + args[4]}
	case "vol-upload":
		f.uploaded = file()
	case "vol-create":
		v := &volume{}
		if err := xml.Unmarshal(file(), v); err != nil || v.Backing == nil {
			f.t.Fatal(err, v)
		}
		v.Path = "/pool/" + v.Name
		f.vols[v.Name] = v
	case "vol-resize":
		f.vols[args[3]].Capacity = amount{"bytes", number(last)}
	case "blockresize":
		f.vols[args[1]+".qcow2"].Capacity = amount{"bytes", number(last)}
	case "vol-delete":
		delete(f.vols, last)
	case "define":
		m := &fakeVM{state: "shut off"}
		if err := xml.Unmarshal(file(), &m.xml); err != nil {
			f.t.Fatal(err)
		}
		f.vms[m.xml.Name] = m
	case "dumpxml":
		b, err := xml.Marshal(domain(last).xml)
		return string(b), err
	case "dominfo":
		return "Name: x\nAutostart:      " + map[bool]string{true: "enable", false: "disable"}[domain(last).start] + "\n", nil
	case "domstate":
		return domain(last).state + "\n", nil
	case "domifaddr":
		return " vnet0      52:54:00:00:00:01    ipv4         192.168.122.77/24\n", nil
	case "start", "resume", "dompmwakeup":
		domain(last).state = "running"
	case "shutdown":
		if !f.deaf {
			domain(last).state = "shut off"
		}
	case "destroy":
		domain(last).state = "shut off"
	case "autostart":
		domain(args[1]).start = last != "--disable"
	case "setvcpus":
		domain(args[1]).xml.CPUs = int(number(args[2]))
	case "setmaxmem", "setmem":
		domain(args[1]).xml.Memory = amount{"KiB", number(args[2])}
	case "undefine":
		delete(f.vms, args[1])
	case "pool-refresh":
	default:
		f.t.Fatal(args)
	}
	return "", nil
}

// step does one, with the defaults of module.yaml, as capiops gives them.
func (f *fake) step(check bool, part func(*sdk.Request) error, params map[string]string) (string, map[string]any, error) {
	all := map[string]string{"uri": uri, "state": "present"}
	if name := fmt.Sprintf("%p", part); name == fmt.Sprintf("%p", vm) {
		all["state"], all["pool"], all["rebuild"] = "running", "default", "false"
	}
	maps.Copy(all, params)
	f.did = nil
	r := sdk.New(check, all)
	r.Exec = f.run
	err := part(r)
	changed, said := r.Result()
	if changed != (len(f.did) > 0) && !check && err == nil {
		f.t.Errorf("changed is %v, and it did %v", changed, f.did)
	}
	if check && len(f.did) > 0 {
		f.t.Errorf("--check did %v", f.did)
	}
	return said, r.Returned(), err
}

// with adds to some options.
func with(base map[string]string, more ...string) map[string]string {
	out := maps.Clone(base)
	for i := 0; i < len(more); i += 2 {
		out[more[i]] = more[i+1]
	}
	return out
}

var (
	lab = map[string]string{"name": "lab", "cidr": "10.9.0.0/24"}
	one = map[string]string{"name": "one", "network": "lab", "ip": "10.9.0.10", "image": "ubuntu.img", "ssh_key": key}
)

func (f *fake) good(part func(*sdk.Request) error, params map[string]string, want string) map[string]any {
	f.t.Helper()
	planned, _, err := f.step(true, part, params)
	if err != nil {
		f.t.Fatal("check: ", err)
	}
	said, data, err := f.step(false, part, params)
	if err != nil || said != want || planned != want {
		f.t.Fatalf("%q, and --check %q, %v, and not %q", said, planned, err, want)
	}
	if again, _, err := f.step(false, part, params); err != nil || again != "" {
		f.t.Fatalf("again: %q %v", again, err)
	}
	return data
}

func (f *fake) bad(part func(*sdk.Request) error, params map[string]string, want string) {
	f.t.Helper()
	if _, _, err := f.step(false, part, params); err == nil || !strings.Contains(err.Error(), want) {
		f.t.Errorf("%v is not %q", err, want)
	}
}

func TestNetwork(t *testing.T) {
	f := newFake(t)
	if data := f.good(network, lab, "created the network lab"); fmt.Sprint(data) != "map[cidr:10.9.0.0/24 gateway:10.9.0.1 name:lab]" {
		t.Error(data)
	}
	if n := f.nets["lab"]; !n.on || !n.start || !strings.Contains(n.xml, `mode="nat"`) {
		t.Error(n)
	}
	f.nets["lab"].on = false
	f.good(network, with(lab, "cidr", ""), "changed the network lab (active: from false to true)")
	f.bad(network, with(lab, "cidr", "10.8.0.0/24"), "cidr: from 10.9.0.0/24 to 10.8.0.0/24. The machines in it")
	f.good(network, map[string]string{"name": "alone", "cidr": "10.7.0.0/24", "mode": "isolated"}, "created the network alone")

	for cidr, why := range map[string]string{"": "say the addresses", "10.1.0.5/24": "write 10.1.0.0/24", "x": "is not a network", "fd00::/64": "is not a network", "10.1.0.0/30": "between"} {
		f.bad(network, map[string]string{"name": "new", "cidr": cidr}, why)
	}
	f.bad(network, map[string]string{"name": "--all"}, "can only have")
	f.bad(network, map[string]string{"name": "default", "state": "absent"}, "not made by this module")
	f.bad(network, map[string]string{"name": "default"}, "not made by this module")

	f.good(vm, one, "created the machine one")
	f.bad(network, with(lab, "state", "absent"), "is used by the machine one")
	if said, _, err := f.step(true, network, with(lab, "state", "absent")); err != nil || !strings.HasPrefix(said, "for now, the network lab is used") {
		t.Error(said, err)
	}
	f.good(vm, map[string]string{"name": "one", "state": "absent"}, "deleted the machine one")
	f.good(network, with(lab, "state", "absent"), "deleted the network lab")

	f.fails = "net-start"
	f.bad(network, lab, "it went wrong")
	if f.nets["lab"] != nil {
		t.Error("half of a network stayed")
	}
}

func TestMachine(t *testing.T) {
	f := newFake(t)
	f.good(network, lab, "created the network lab")
	data := f.good(vm, one, "created the machine one")
	m := f.vms["one"]
	if data["ip"] != "10.9.0.10" || data["name"] != "one" || data["id"] != m.xml.UUID || len(m.xml.UUID) != 36 {
		t.Error(data)
	}
	disk := f.vols["one.qcow2"]
	if m.state != "running" || m.xml.CPUs != 2 || m.xml.Memory.bytes() != 2<<30 || disk.Capacity.Value != 10<<30 || disk.Backing.Path != "/pool/ubuntu.img" || m.xml.Devices.Disks[0].Source.File != "/pool/one.qcow2" {
		t.Errorf("%+v %+v", m, disk)
	}
	for _, want := range []string{key, `"addresses":["10.9.0.10/24"]`, `"via":"10.9.0.1"`, m.xml.Devices.Interfaces[0].MAC.Address, `"local-hostname":"one"`} {
		if !bytes.Contains(f.uploaded, []byte(want)) {
			t.Error("the disc does not have", want)
		}
	}

	did := func(want string) {
		t.Helper()
		if len(f.did) != 0 {
			t.Error("the second time did", f.did)
		}
		if want != m.state {
			t.Error(m.state)
		}
	}
	f.good(vm, with(one, "memory", "4GB", "cpus", "1"), "changed the machine one (cpus: from 2 to 1, memory: from 2GB to 4GB), it restarts for the new size")
	did("running")
	f.good(vm, with(one, "disk", "20GB"), "changed the machine one (disk: from 10GB to 20GB)")
	f.good(vm, map[string]string{"name": "one", "state": "stopped"}, "changed the machine one (state: from running to stopped)")
	did("shut off")
	f.good(vm, map[string]string{"name": "one", "state": "stopped", "memory": "1GB", "disk": "21GB", "autostart": "true"},
		"changed the machine one (memory: from 4GB to 1GB, disk: from 20GB to 21GB, autostart: from false to true)")
	did("shut off")
	f.good(vm, map[string]string{"name": "one"}, "changed the machine one (state: from stopped to running)")
	for _, asleep := range []string{"paused", "pmsuspended"} {
		m.state = asleep
		f.good(vm, map[string]string{"name": "one"}, "changed the machine one (state: from "+asleep+" to running)")
	}

	f.deaf = true
	f.bad(vm, map[string]string{"name": "one", "memory": "3GB"}, "did not turn off in time")
	if m.state != "running" || m.xml.Memory.bytes() != 1<<30 || slices.Contains(f.did, "destroy") {
		t.Error("it did not stay as it was:", f.did)
	}
	f.deaf = false

	// What is on the disk is only lost when the step says so.
	old := m.xml.UUID
	for _, x := range [][2]string{{"ip", "10.9.0.11"}, {"disk", "5GB"}, {"ssh_key", key + "2"}, {"network", "default"}} {
		f.bad(vm, with(one, x[0], x[1]), "With `rebuild: true`")
	}
	f.bad(vm, map[string]string{"name": "one", "ip": "10.9.0.11", "rebuild": "true"}, "ssh_key: say which")
	f.bad(vm, with(one, "ip", "10.8.0.11", "rebuild", "true"), "is not in the network")
	f.bad(vm, with(one, "image", "/none.img", "rebuild", "true"), "no such file")
	if f.vms["one"] == nil || f.vms["one"].xml.UUID != old {
		t.Fatal("it was lost before the new one could be made")
	}
	f.good(vm, map[string]string{"name": "one", "ip": "10.9.0.11", "ssh_key": key, "rebuild": "true"}, "rebuilt the machine one (ip: from 10.9.0.10 to 10.9.0.11)")
	if m = f.vms["one"]; m.xml.UUID == old || m.xml.Memory.bytes() != 1<<30 || !m.start || f.vols["one.qcow2"].Capacity.Value != 21<<30 {
		t.Errorf("it did not come back with what it had: %+v", m)
	}

	f.vols["one-data.qcow2"] = &volume{Name: "one-data.qcow2", Path: "/pool/one-data.qcow2"}
	f.good(vm, map[string]string{"name": "one", "state": "absent"}, "deleted the machine one")
	if got := lines(f.vols); got != "one-data.qcow2\nubuntu.img" {
		t.Error(got)
	}
}

func TestMachineRefuses(t *testing.T) {
	f := newFake(t)
	f.good(network, lab, "created the network lab")
	for _, x := range [][3]string{
		{"name", "One", "small letters"}, {"name", "-x", "small letters"},
		{"image", "", "from which cloud image"}, {"image", "debian.img", "there is no debian.img in the pool default"}, {"image", "--all", "can only have"},
		{"ssh_key", "", "which public key"}, {"ssh_key", "/none.pub", "no such file"}, {"ssh_key", "hello you", "not a public key"},
		{"ip", "", "does not give addresses, so choose one of 10.9.0.0/24"}, {"ip", "x", "is not an address"},
		{"ip", "10.9.0.1", "is not for a machine"}, {"ip", "10.9.0.255", "is not for a machine"}, {"ip", "10.9.1.1", "is not in the network"},
		{"disk", "1GB", "the image has 3GB"}, {"memory", "1MB", "at least 128MB"}, {"cpus", "-1", "at least 1"}, {"network", "none", "there is no network none"},
	} {
		f.bad(vm, with(one, x[0], x[1]), x[2])
		if len(f.did) > 0 {
			t.Error(x, f.did)
		}
	}
	private := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(private, []byte("-----BEGIN OPENSSH PRIVATE KEY-----"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.bad(vm, with(one, "ssh_key", private), "Give the public one")
	// In --check, the network can be of a step before.
	if said, _, err := f.step(true, vm, with(one, "network", "soon")); err != nil || said != "for now, there is no network soon, created the machine one" {
		t.Error(said, err)
	}

	f.good(vm, one, "created the machine one")
	f.bad(vm, with(one, "name", "two"), "10.9.0.10 is already of the machine one")
	f.vols["three.qcow2"] = &volume{Name: "three.qcow2", Path: "/pool/three.qcow2"}
	f.bad(vm, with(one, "name", "three", "ip", "10.9.0.12"), "already a volume three.qcow2")
	f.vms["theirs"] = &fakeVM{state: "running", xml: vmXML{Name: "theirs"}}
	for _, state := range []string{"running", "stopped", "absent"} {
		f.bad(vm, map[string]string{"name": "theirs", "state": state}, "not made by this module")
	}
	delete(f.vols, "three.qcow2")

	before := lines(f.vols)
	for _, step := range []string{"vol-create-as", "vol-upload", "vol-create", "define", "start"} {
		f.fails = step
		f.bad(vm, with(one, "name", "three", "ip", "10.9.0.12"), "it went wrong")
		if lines(f.vols) != before || f.vms["three"] != nil {
			t.Errorf("%s: half of a machine stayed: %s", step, lines(f.vols))
		}
	}
	f.fails = ""
	if data := f.good(vm, map[string]string{"name": "four", "image": "ubuntu.img", "ssh_key": key}, "created the machine four"); data["ip"] != "192.168.122.77" {
		t.Error(data)
	}
}

func TestProcessors(t *testing.T) {
	for processor, want := range map[string][]string{
		"amd64": {`<os><type arch="x86_64" machine="q35">hvm`, "<apic>", `dev="sda" bus="sata"`},
		"arm64": {`<os firmware="efi"><type arch="aarch64" machine="virt">hvm`, `dev="sda" bus="scsi"`, `model="virtio-scsi"`},
	} {
		text, err := xml.Marshal(define(kinds[processor], "a", "{}", vmState{CPUs: 1, Memory: 256 * mib, Network: "default"}, newMAC(), "/pool/a.qcow2", "/pool/a-seed.iso"))
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !strings.Contains(string(text), w) {
				t.Errorf("%s has no %s", processor, w)
			}
		}
		if processor == "arm64" && strings.Contains(string(text), "apic") {
			t.Error("arm64 has no apic")
		}
	}
}

func TestKeys(t *testing.T) {
	file := filepath.Join(t.TempDir(), "keys.pub")
	if err := os.WriteFile(file, []byte("# mine\n"+key+"\n\necdsa-sha2-nistp256 AAAA b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := readKeys([]string{file, key + "2"})
	if err != nil || len(got) != 3 || got[0] != key {
		t.Error(got, err)
	}
}

// The disc has its files where Linux looks for them.
func TestISO(t *testing.T) {
	files := map[string][]byte{"user-data": bytes.Repeat([]byte("x"), 3000), "meta-data": []byte("{}"), "empty": nil}
	d := iso("cidata", files)
	if len(d)%sector != 0 || string(d[16*sector:16*sector+7]) != "\x01CD001\x01" || strings.TrimSpace(string(d[16*sector+40:16*sector+72])) != "cidata" {
		t.Fatal("it is not a disc")
	}
	if n := binary.LittleEndian.Uint32(d[16*sector+80:]); int(n)*sector != len(d) {
		t.Error(n, len(d))
	}
	root := d[20*sector : 21*sector]
	seen := map[string][]byte{}
	for at := 0; root[at] != 0; at += int(root[at]) {
		r := root[at:]
		start, size := binary.LittleEndian.Uint32(r[2:]), binary.BigEndian.Uint32(r[14:])
		if r[25] == 0 {
			seen[string(r[33:33+int(r[32])])] = d[start*sector : start*sector+size]
		}
	}
	if len(seen) != len(files) {
		t.Fatal(seen)
	}
	for name, text := range files {
		if !bytes.Equal(seen[name], text) {
			t.Error(name)
		}
	}
}
