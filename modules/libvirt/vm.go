package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/capikit/capiops/pkg/sdk"
)

type vmState struct {
	Image     string   `sdk:"image,fixed"`
	Network   string   `sdk:"network,fixed"`
	IP        string   `sdk:"ip,fixed"`
	Pool      string   `sdk:"pool,fixed"`
	Keys      string   `sdk:"ssh_key,fixed,secret"` // too long to be told
	CPUs      int      `sdk:"cpus"`
	Memory    sdk.Size `sdk:"memory"`
	Disk      sdk.Size `sdk:"disk,grows"`
	Autostart *bool    `sdk:"autostart"`
	State     string   `sdk:"state"`
}

// mark is what is kept with a machine, because libvirt does not know it.
type mark struct {
	Image string `json:"image"` // the path
	IP    string `json:"ip,omitempty"`
	Pool  string `json:"pool"`
	Keys  string `json:"keys"` // the SHA-256 of them
}

type vmXML struct {
	XMLName  xml.Name `xml:"domain"`
	Type     string   `xml:"type,attr"`
	Name     string   `xml:"name"`
	UUID     string   `xml:"uuid"`
	Metadata *vmMeta  `xml:"metadata"`
	Memory   amount   `xml:"memory"`
	CPUs     int      `xml:"vcpu"`
	OS       struct {
		Firmware string `xml:"firmware,attr,omitempty"`
		Type     struct {
			Arch    string `xml:"arch,attr"`
			Machine string `xml:"machine,attr"`
			Value   string `xml:",chardata"`
		} `xml:"type"`
		Boot struct {
			Dev string `xml:"dev,attr"`
		} `xml:"boot"`
	} `xml:"os"`
	Features struct {
		ACPI struct{}  `xml:"acpi"`
		APIC *struct{} `xml:"apic"`
	} `xml:"features"`
	CPU struct {
		Mode string `xml:"mode,attr"`
	} `xml:"cpu"`
	Devices devices `xml:"devices"`
}

type vmMeta struct {
	Mark *string `xml:"https://github.com/capikit/capiops/modules/libvirt vm"`
}

type amount struct {
	Unit  string `xml:"unit,attr"`
	Value int64  `xml:",chardata"`
}

type devices struct {
	Disks      []disk `xml:"disk"`
	Controller *struct {
		Type  string `xml:"type,attr"`
		Model string `xml:"model,attr"`
	} `xml:"controller"`
	Interfaces []card `xml:"interface"`
	Serial     *port  `xml:"serial"`
	Console    *port  `xml:"console"`
	Balloon    *struct {
		Model string `xml:"model,attr"`
		Free  string `xml:"freePageReporting,attr,omitempty"`
	} `xml:"memballoon"`
}

type port struct {
	Type string `xml:"type,attr"`
}

// disk is given by its path, and not by its pool: where AppArmor watches the
// machines, as in Ubuntu, only the path works.
type disk struct {
	Type   string `xml:"type,attr"`
	Device string `xml:"device,attr"`
	Driver struct {
		Name    string `xml:"name,attr"`
		Type    string `xml:"type,attr"`
		Discard string `xml:"discard,attr,omitempty"`
	} `xml:"driver"`
	Source struct {
		File string `xml:"file,attr"`
	} `xml:"source"`
	Target struct {
		Dev string `xml:"dev,attr"`
		Bus string `xml:"bus,attr"`
	} `xml:"target"`
	ReadOnly *struct{} `xml:"readonly"`
}

type card struct {
	Type string `xml:"type,attr"`
	MAC  struct {
		Address string `xml:"address,attr"`
	} `xml:"mac"`
	Source struct {
		Network string `xml:"network,attr"`
	} `xml:"source"`
	Model struct {
		Type string `xml:"type,attr"`
	} `xml:"model"`
}

type volume struct {
	XMLName  xml.Name `xml:"volume"`
	Name     string   `xml:"name"`
	Capacity amount   `xml:"capacity"`
	Path     string   `xml:"target>path,omitempty"`
	Format   struct {
		Type string `xml:"type,attr"`
	} `xml:"target>format"`
	Backing *backing `xml:"backingStore"`
}

type backing struct {
	Path   string `xml:"path"`
	Format struct {
		Type string `xml:"type,attr"`
	} `xml:"format"`
}

func (m vmXML) mark() *mark {
	if m.Metadata == nil || m.Metadata.Mark == nil {
		return nil
	}
	out := &mark{}
	if json.Unmarshal([]byte(*m.Metadata.Mark), out) != nil {
		return nil
	}
	return out
}

func (h host) machines() (out []vmXML, err error) {
	all, err := h.names("list", "--all", "--name")
	if err != nil {
		return nil, err
	}
	for _, name := range all {
		var m vmXML
		if err := h.read(&m, "dumpxml", "--inactive", "--domain", name); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// label is a name of a machine that is also good as a hostname.
var label = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

const (
	running = "running"
	stopped = "stopped"
	absent  = "absent"
)

// machine is one step: what it asks, and what was found.
type machine struct {
	host
	name string
	want *vmState
	now  *vmXML
	was  *vmState
	keys []string
	at   *netXML // the network of a new one, once it is known
	base backing // the image of a new one
}

func vm(r *sdk.Request) error {
	m := &machine{host: host{r}, name: r.Text("name"), want: &vmState{}}
	if !label.MatchString(m.name) {
		return fmt.Errorf("name: %q can only have small letters, digits and hyphens, because it is also the hostname", m.name)
	}
	if err := errors.Join(r.Options(m.want), m.look()); err != nil {
		return err
	}
	if m.now != nil && m.now.mark() == nil {
		return notMine("the machine " + m.name)
	}
	if m.want.State == absent {
		m.want = nil
	} else if err := m.ready(); err != nil {
		return err
	}
	rebuild, err := r.Flag("rebuild")
	if err != nil {
		return err
	}
	err = sdk.Keep(r, sdk.Resource[vmState]{
		Name: "the machine " + m.name, Want: m.want, Rebuild: rebuild,
		Find:   func() (*vmState, error) { return m.was, nil },
		Create: m.create, Change: m.change, Delete: m.delete,
	})
	if fixed := (sdk.Fixed{}); errors.As(err, &fixed) {
		return fmt.Errorf("%w. With `rebuild: true`, it is deleted and created again, and all that is in it is lost", err)
	}
	if err != nil || m.want == nil {
		return err
	}
	if m.restarts() {
		r.Say("it restarts for the new size")
	}
	if changed, _ := r.Result(); changed && r.Check {
		return nil
	}
	return m.tell()
}

func (m *machine) look() error {
	all, err := m.machines()
	if err != nil {
		return err
	}
	for _, x := range all {
		if x.Name == m.name {
			m.now = &x
		} else if k := x.mark(); k != nil && k.IP != "" && k.IP == m.want.IP && len(x.Devices.Interfaces) > 0 && m.want.State != absent &&
			x.Devices.Interfaces[0].Source.Network == orDefault(m.want.Network, "default") {
			return fmt.Errorf("ip: %s is already of the machine %s", k.IP, x.Name)
		}
	}
	if m.now == nil || m.now.mark() == nil {
		return nil
	}
	k := m.now.mark()
	m.was = &vmState{Image: k.Image, IP: k.IP, Pool: k.Pool, Keys: k.Keys, CPUs: m.now.CPUs, Memory: sdk.Size(m.now.Memory.bytes())}
	if len(m.now.Devices.Interfaces) > 0 {
		m.was.Network = m.now.Devices.Interfaces[0].Source.Network
	}
	info, err := m.virsh("dominfo", m.name)
	if err != nil {
		return err
	}
	on := false
	for line := range strings.Lines(info) {
		k, v, _ := strings.Cut(line, ":")
		on = on || k == "Autostart" && strings.TrimSpace(v) == "enable"
	}
	m.was.Autostart = &on
	if m.was.State, err = m.state(); err != nil {
		return err
	}
	if m.want.State == absent { // one without its disk can still be deleted
		return nil
	}
	v := volume{}
	if err := m.read(&v, "vol-dumpxml", "--pool", k.Pool, m.disk()); err != nil {
		return err
	}
	m.was.Disk = sdk.Size(v.Capacity.bytes())
	return nil
}

func (a amount) bytes() int64 {
	switch a.Unit {
	case "bytes", "b", "B":
		return a.Value
	case "MiB", "M":
		return a.Value << 20
	case "GiB", "G":
		return a.Value << 30
	}
	return a.Value << 10 // KiB, which is what libvirt tells
}

func (m *machine) disk() string { return m.name + ".qcow2" }
func (m *machine) seed() string { return m.name + "-seed.iso" }

func (m *machine) state() (string, error) {
	said, err := m.virsh("domstate", m.name)
	switch said {
	case running, "idle", "in shutdown", "no state":
		return running, err
	case "shut off", "crashed":
		return stopped, err
	}
	return said, err // paused, pmsuspended
}

func (m *machine) restarts() bool {
	return m.want != nil && m.was != nil && m.was.State != stopped && m.want.State == running && m.resizes()
}

func (m *machine) resizes() bool {
	return m.want.CPUs != 0 && m.want.CPUs != m.was.CPUs || m.want.Memory != 0 && m.want.Memory != m.was.Memory
}

// ready looks at what was asked, before anything is changed.
func (m *machine) ready() (err error) {
	w := m.want
	if w.CPUs < 0 || w.Memory != 0 && w.Memory < 128<<20 {
		return errors.New("cpus is at least 1, and memory at least 128MB")
	}
	if err := checkName("pool", w.Pool); err != nil {
		return err
	}
	if w.Network != "" {
		if err := checkName("network", w.Network); err != nil {
			return err
		}
	}
	// The IP is written in the mark as libvirt would write it.
	if w.IP != "" {
		ip, err := netip.ParseAddr(w.IP)
		if err != nil || !ip.Is4() {
			return fmt.Errorf("ip: %q is not an address like 192.168.150.10", w.IP)
		}
		w.IP = ip.String()
	}
	if w.Keys != "" {
		all, err := m.List("ssh_key")
		if err == nil {
			m.keys, err = readKeys(all)
		}
		if err != nil {
			return err
		}
		w.Keys = fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(m.keys, "\n"))))
	}
	if w.Image != "" {
		if w.Image, err = m.image(w.Image); err != nil {
			return err
		}
	}
	if m.now != nil {
		if rebuild, _ := m.Flag("rebuild"); !rebuild {
			return nil
		}
		m.inherit()
	}

	// What a new one needs.
	switch {
	case kinds[runtime.GOARCH].arch == "":
		return fmt.Errorf("no machine can be created on a computer of %s", runtime.GOARCH)
	case w.Image == "":
		return errors.New("image: say from which cloud image the machine is created")
	case len(m.keys) == 0:
		return errors.New("ssh_key: say which public key gets into the machine, like ~/.ssh/id_ed25519.pub")
	}
	if err := m.source(); err != nil {
		return err
	}
	w.Network = orDefault(w.Network, "default")
	if m.at, err = m.network(w.Network); err != nil {
		return err
	}
	if m.at == nil {
		return m.unless(fmt.Errorf("there is no network %s", w.Network))
	}
	return m.fits()
}

// inherit gives what was not asked to the one that comes in place of this one.
func (m *machine) inherit() {
	w, was := m.want, m.was
	if w.Network == "" || w.Network == was.Network {
		w.Network = was.Network
		w.IP = orDefault(w.IP, was.IP)
	}
	w.Image = orDefault(w.Image, was.Image)
	if w.CPUs == 0 {
		w.CPUs = was.CPUs
	}
	if w.Memory == 0 {
		w.Memory = was.Memory
	}
	if w.Disk == 0 {
		w.Disk = was.Disk
	}
	if w.Autostart == nil {
		w.Autostart = was.Autostart
	}
}

// source looks at the image of a new machine. It comes before an old one is
// deleted, because without a good image there would be none.
func (m *machine) source() error {
	m.base = backing{Path: m.want.Image}
	m.base.Format.Type = "qcow2"
	from := volume{}
	if m.read(&from, "vol-dumpxml", m.want.Image) != nil { // it is in no pool
		if _, err := os.Stat(m.want.Image); errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("image: %w", err)
		}
		return nil
	}
	if from.Format.Type != "" && from.Format.Type != "iso" {
		m.base.Format.Type = from.Format.Type
	}
	small := sdk.Size(from.Capacity.bytes())
	if m.want.Disk != 0 && m.want.Disk < small {
		return fmt.Errorf("disk: the image has %s, so the disk cannot be smaller", small)
	}
	if m.want.Disk == 0 {
		m.want.Disk = max(10<<30, small)
	}
	return nil
}

func orDefault(text, or string) string {
	if text == "" {
		return or
	}
	return text
}

// fits says whether the address is right for the network.
func (m *machine) fits() error {
	at, dhcp := m.at.inside()
	if m.want.IP == "" {
		if !dhcp {
			return fmt.Errorf("ip: the network %s does not give addresses, so choose one of %s", m.want.Network, at.Masked())
		}
		return nil
	}
	ip := netip.MustParseAddr(m.want.IP)
	if !at.IsValid() || !at.Contains(ip) {
		return fmt.Errorf("ip: %s is not in the network %s, which is %s", ip, m.want.Network, at.Masked())
	}
	if ip == at.Addr() || ip == at.Masked().Addr() || !at.Contains(ip.Next()) {
		return fmt.Errorf("ip: %s is not for a machine in the network %s", ip, m.want.Network)
	}
	return nil
}

// image gives the path of a cloud image.
func (m *machine) image(name string) (string, error) {
	if rest, ok := strings.CutPrefix(name, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		name = filepath.Join(home, rest)
	}
	if strings.HasPrefix(name, "/") {
		return filepath.Clean(name), nil
	}
	if err := checkName("image", name); err != nil {
		return "", err
	}
	all, err := m.volumes(m.want.Pool)
	if err != nil {
		return "", err
	}
	if all[name] == "" {
		return "", fmt.Errorf("image: there is no %s in the pool %s. See what it has with `virsh vol-list %s`", name, m.want.Pool, m.want.Pool)
	}
	return all[name], nil
}

// volumes are the paths of what is in a pool, by name. One that came after the
// last look of libvirt is there too.
func (h host) volumes(pool string) (map[string]string, error) {
	if !h.Check {
		_ = h.do("pool-refresh", pool) // it fails while another one is being made
	}
	said, err := h.virsh("vol-list", "--pool", pool)
	out := map[string]string{}
	for line := range strings.Lines(said) {
		if name, path, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			out[name] = strings.TrimSpace(path)
		}
	}
	return out, err
}

func (m *machine) create() (err error) {
	w := *m.want
	if m.at == nil {
		return fmt.Errorf("there is no network %s", w.Network)
	}
	if w.CPUs == 0 {
		w.CPUs = 2
	}
	if w.Memory == 0 {
		w.Memory = 2 << 30
	}
	if w.Disk == 0 {
		w.Disk = 10 << 30
	}
	there, err := m.volumes(w.Pool)
	if err != nil {
		return err
	}
	for _, name := range []string{m.disk(), m.seed()} { // somebody may need it
		if there[name] != "" {
			return fmt.Errorf("there is already a volume %s in the pool %s. Take it away or choose another name", name, w.Pool)
		}
	}

	at, _ := m.at.inside()
	born := birth{name: m.name, id: rand.Text(), mac: newMAC(), keys: m.keys, ip: w.IP, at: at, isolated: m.at.mode() == "isolated"}
	files, err := born.files()
	if err != nil {
		return err
	}
	var undo [][]string
	defer func() { // nothing half done stays
		if err == nil {
			return
		}
		for _, args := range slices.Backward(undo) {
			err = errors.Join(err, m.do(args...))
		}
	}()

	m.Progress("creating the disk")
	content := iso("cidata", files)
	if err := m.do("vol-create-as", "--pool", w.Pool, "--name", m.seed(), "--capacity", fmt.Sprintf("%db", len(content)), "--format", "raw"); err != nil {
		return err
	}
	undo = append(undo, []string{"vol-delete", "--pool", w.Pool, m.seed()})
	if err := m.give(content, "vol-upload", "--pool", w.Pool, m.seed(), "@"); err != nil {
		return err
	}
	root := volume{Name: m.disk(), Capacity: amount{"bytes", int64(w.Disk)}, Backing: &m.base}
	root.Format.Type = "qcow2"
	if err := m.giveXML(root, "vol-create", "--pool", w.Pool, "@"); err != nil {
		return err
	}
	undo = append(undo, []string{"vol-delete", "--pool", w.Pool, m.disk()})
	paths, err := m.volumes(w.Pool)
	if err != nil {
		return err
	}
	text, err := json.Marshal(mark{Image: w.Image, IP: w.IP, Pool: w.Pool, Keys: w.Keys})
	if err != nil {
		return err
	}
	if err := m.giveXML(define(kinds[runtime.GOARCH], m.name, string(text), w, born.mac, paths[m.disk()], paths[m.seed()]), "define", "@"); err != nil {
		return err
	}
	undo = append(undo, []string{"undefine", m.name})
	if w.Autostart != nil && *w.Autostart {
		if err := m.do("autostart", m.name); err != nil {
			return err
		}
	}
	if w.State == running {
		m.Progress("starting it")
		return m.do("start", m.name)
	}
	return nil
}

// kind is what changes with the processor.
type kind struct {
	arch, machine, firmware string
	disc                    [2]string // where the disc with the first configuration is
}

var kinds = map[string]kind{
	"amd64": {"x86_64", "q35", "", [2]string{"sda", "sata"}},
	"arm64": {"aarch64", "virt", "efi", [2]string{"sda", "scsi"}}, // it has no BIOS and no SATA
}

func define(k kind, name, kept string, w vmState, mac, root, seed string) vmXML {
	x := vmXML{Type: "kvm", Name: name, UUID: newUUID(), CPUs: w.CPUs}
	x.Metadata = &vmMeta{Mark: &kept}
	x.Memory = amount{"KiB", int64(w.Memory) >> 10}
	x.OS.Firmware = k.firmware
	x.OS.Type.Arch, x.OS.Type.Machine, x.OS.Type.Value = k.arch, k.machine, "hvm"
	if k.arch == "x86_64" {
		x.Features.APIC = &struct{}{}
	}
	x.OS.Boot.Dev = "hd"
	x.CPU.Mode = "host-passthrough"
	hd := disk{Type: "file", Device: "disk"}
	hd.Driver.Name, hd.Driver.Type, hd.Driver.Discard = "qemu", "qcow2", "unmap"
	hd.Source.File, hd.Target.Dev, hd.Target.Bus = root, "vda", "virtio"
	cd := disk{Type: "file", Device: "cdrom", ReadOnly: &struct{}{}}
	cd.Driver.Name, cd.Driver.Type = "qemu", "raw"
	cd.Source.File, cd.Target.Dev, cd.Target.Bus = seed, k.disc[0], k.disc[1]
	x.Devices.Disks = []disk{hd, cd}
	if k.disc[1] == "scsi" { // the one of libvirt is too old for many images
		x.Devices.Controller = &struct {
			Type  string `xml:"type,attr"`
			Model string `xml:"model,attr"`
		}{"scsi", "virtio-scsi"}
	}
	net := card{Type: "network"}
	net.MAC.Address, net.Source.Network, net.Model.Type = mac, w.Network, "virtio"
	x.Devices.Interfaces = []card{net}
	x.Devices.Serial, x.Devices.Console = &port{"pty"}, &port{"pty"}
	x.Devices.Balloon = &struct {
		Model string `xml:"model,attr"`
		Free  string `xml:"freePageReporting,attr,omitempty"`
	}{"virtio", "on"}
	return x
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func (m *machine) change(_ *vmState, names []string) error {
	w, off := m.want, m.was.State == stopped
	has := func(name string) bool { return slices.Contains(names, name) }
	if has("autostart") {
		args := []string{"autostart", m.name}
		if !*w.Autostart {
			args = append(args, "--disable")
		}
		if err := m.do(args...); err != nil {
			return err
		}
	}
	if !off && (w.State == stopped || m.resizes()) {
		if err := m.shutdown(); err != nil {
			return err
		}
		off = true
	}
	if has("cpus") {
		// In this order, as what it has is never more than the most that it can have.
		up := [][]string{{"setvcpus", m.name, fmt.Sprint(w.CPUs), "--maximum", "--config"}, {"setvcpus", m.name, fmt.Sprint(w.CPUs), "--config"}}
		if w.CPUs < m.was.CPUs {
			slices.Reverse(up)
		}
		if err := errors.Join(m.do(up[0]...), m.do(up[1]...)); err != nil {
			return err
		}
	}
	if has("memory") {
		size := fmt.Sprint(int64(w.Memory) >> 10)
		up := [][]string{{"setmaxmem", m.name, size, "--config"}, {"setmem", m.name, size, "--config"}}
		if w.Memory < m.was.Memory {
			slices.Reverse(up)
		}
		if err := errors.Join(m.do(up[0]...), m.do(up[1]...)); err != nil {
			return err
		}
	}
	if has("disk") {
		var err error
		if size := fmt.Sprintf("%db", int64(w.Disk)); off {
			err = m.do("vol-resize", "--pool", m.was.Pool, m.disk(), size)
		} else {
			err = m.do("blockresize", m.name, "vda", size)
		}
		if err != nil {
			return err
		}
	}
	switch {
	case w.State != running || !off && m.was.State == running:
		return nil
	case off:
		return m.do("start", m.name)
	case m.was.State == "pmsuspended":
		return m.do("dompmwakeup", m.name)
	}
	return m.do("resume", m.name)
}

// Changed in a test, so that it does not wait.
var (
	sleep   = time.Sleep
	patient = 45 // times of two seconds
)

// shutdown asks the machine to turn off, as with the button of a computer. It
// never pulls the plug.
func (m *machine) shutdown() error {
	m.Progress("waiting for it to turn off")
	if m.was.State != running {
		if err := m.do("resume", m.name); err != nil {
			return err
		}
	}
	for i := range patient {
		if i%8 == 0 { // one that is still starting does not hear it
			if err := m.do("shutdown", m.name); err != nil {
				if now, _ := m.state(); now != stopped {
					return err
				}
			}
		}
		if now, err := m.state(); err != nil || now == stopped {
			return err
		}
		sleep(2 * time.Second)
	}
	return fmt.Errorf("the machine %s did not turn off in time, and nothing else was changed. See what holds it, or turn it off with `virsh destroy %s`", m.name, m.name)
}

// delete takes the disk away first: if it stops in the middle, the machine is
// still there with its mark, and the next time goes on.
func (m *machine) delete(*vmState) error {
	if m.was.State != stopped {
		if err := m.do("destroy", m.name); err != nil {
			return err
		}
	}
	there, err := m.volumes(m.was.Pool)
	if err != nil {
		return err
	}
	for _, name := range []string{m.disk(), m.seed()} {
		if there[name] == "" {
			continue
		}
		if err := m.do("vol-delete", "--pool", m.was.Pool, name); err != nil {
			return err
		}
	}
	return m.do("undefine", m.name, "--managed-save", "--snapshots-metadata", "--checkpoints-metadata", "--nvram")
}

// tell gives back what the next steps can need.
func (m *machine) tell() error {
	var x vmXML
	if err := m.read(&x, "dumpxml", "--inactive", "--domain", m.name); err != nil {
		return err
	}
	ip := ""
	if k := x.mark(); k != nil {
		ip = k.IP
	}
	for i := 0; ip == "" && m.want.State == running && i < patient; i++ {
		said, err := m.virsh("domifaddr", m.name)
		if err != nil {
			return err
		}
		for word := range strings.FieldsSeq(said) {
			if p, err := netip.ParsePrefix(word); err == nil && p.Addr().Is4() {
				ip = p.Addr().String()
			}
		}
		if ip == "" {
			m.Progress("waiting for its address")
			sleep(2 * time.Second)
		}
	}
	m.Return("name", m.name)
	m.Return("ip", ip)
	m.Return("id", x.UUID)
	return nil
}
