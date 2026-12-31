package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"github.com/capikit/capiops/pkg/sdk"
)

type netState struct {
	CIDR      string `sdk:"cidr,fixed"`
	Mode      string `sdk:"mode,fixed"`
	Active    *bool  `sdk:"active"`
	Autostart *bool  `sdk:"autostart"`
}

type netXML struct {
	XMLName  xml.Name  `xml:"network"`
	Name     string    `xml:"name"`
	Metadata *netMeta  `xml:"metadata"`
	Forward  *forward  `xml:"forward"`
	IPs      []address `xml:"ip"`
}

type netMeta struct {
	Mark *struct{} `xml:"https://github.com/capikit/capiops/modules/libvirt network"`
}

type forward struct {
	Mode string `xml:"mode,attr"`
}

type address struct {
	Family  string    `xml:"family,attr,omitempty"`
	Address string    `xml:"address,attr"`
	Prefix  string    `xml:"prefix,attr,omitempty"`
	Netmask string    `xml:"netmask,attr,omitempty"`
	DHCP    *struct{} `xml:"dhcp"`
}

func (n netXML) mine() bool { return n.Metadata != nil && n.Metadata.Mark != nil }

func (n netXML) mode() string {
	switch {
	case n.Forward == nil:
		return "isolated"
	case n.Forward.Mode == "":
		return "nat"
	}
	return n.Forward.Mode
}

// inside is the address of this computer there, with the size of the network.
func (n netXML) inside() (at netip.Prefix, dhcp bool) {
	for _, a := range n.IPs {
		ip, err := netip.ParseAddr(a.Address)
		if err != nil || !ip.Is4() {
			continue
		}
		if a.Prefix != "" {
			if p, err := netip.ParsePrefix(a.Address + "/" + a.Prefix); err == nil {
				return p, a.DHCP != nil
			}
		}
		if mask, err := netip.ParseAddr(a.Netmask); err == nil && mask.Is4() {
			bits := 0
			for _, b := range mask.As4() {
				for ; b != 0; b <<= 1 {
					bits++
				}
			}
			return netip.PrefixFrom(ip, bits), a.DHCP != nil
		}
	}
	return netip.Prefix{}, false
}

// network gives one by its name, or nil.
func (h host) network(name string) (*netXML, error) {
	all, err := h.names("net-list", "--all", "--name")
	if err != nil || !slices.Contains(all, name) {
		return nil, err
	}
	n := &netXML{}
	return n, h.read(n, "net-dumpxml", "--inactive", name)
}

func parseCIDR(text string) (netip.Prefix, error) {
	p, err := netip.ParsePrefix(text)
	switch {
	case err != nil || !p.Addr().Is4():
		return p, fmt.Errorf("cidr: %q is not a network like 192.168.150.0/24", text)
	case p != p.Masked():
		return p, fmt.Errorf("cidr: %s is an address inside of a network: write %s", text, p.Masked())
	case p.Bits() < 8 || p.Bits() > 29:
		return p, fmt.Errorf("cidr: %s has to be between /8 and /29", text)
	}
	return p, nil
}

func network(r *sdk.Request) error {
	h, name := host{r}, r.Text("name")
	if err := checkName("name", name); err != nil {
		return err
	}
	now, err := h.network(name)
	if err != nil {
		return err
	}
	if now != nil && !now.mine() {
		return fmt.Errorf("%w. To put a machine in it, write only its name in `network`", notMine("the network "+name))
	}
	yes := true
	want := &netState{Active: &yes, Autostart: &yes}
	if err := r.Options(want); err != nil {
		return err
	}
	var cidr netip.Prefix
	switch {
	case r.Text("state") == "absent":
		want = nil
		if now != nil {
			if err := h.unless(h.unused(name)); err != nil {
				return err
			}
		}
	case want.CIDR != "":
		if cidr, err = parseCIDR(want.CIDR); err != nil {
			return err
		}
	case now == nil:
		return errors.New("cidr: say the addresses of the new network, like 192.168.150.0/24")
	}
	err = sdk.Keep(r, sdk.Resource[netState]{
		Name: "the network " + name,
		Want: want,
		Find: func() (*netState, error) {
			if now == nil {
				return nil, nil
			}
			return h.netState(name, *now)
		},
		Create: func() error { return h.createNetwork(name, cidr, want.Mode) },
		Change: func(_ *netState, names []string) error {
			if slices.Contains(names, "active") {
				if err := h.do("net-start", name); err != nil {
					return err
				}
			}
			return h.do("net-autostart", name)
		},
		Delete: func(now *netState) error {
			if *now.Active {
				if err := h.do("net-destroy", name); err != nil {
					return err
				}
			}
			return h.do("net-undefine", name)
		},
	})
	if fixed := (sdk.Fixed{}); errors.As(err, &fixed) {
		return fmt.Errorf("%w. The machines in it would lose their addresses: delete them and the network first, with `state: absent`", err)
	}
	if err != nil || want == nil {
		return err
	}
	if now != nil {
		at, _ := now.inside()
		cidr = at.Masked()
	}
	r.Return("name", name)
	r.Return("cidr", cidr.String())
	r.Return("gateway", cidr.Addr().Next().String())
	return nil
}

func (h host) netState(name string, n netXML) (*netState, error) {
	info, err := h.virsh("net-info", name)
	if err != nil {
		return nil, err
	}
	is := func(what string) *bool {
		for line := range strings.Lines(info) {
			if k, v, _ := strings.Cut(line, ":"); k == what {
				yes := strings.TrimSpace(v) == "yes"
				return &yes
			}
		}
		return new(bool)
	}
	at, _ := n.inside()
	return &netState{CIDR: at.Masked().String(), Mode: n.mode(), Active: is("Active"), Autostart: is("Autostart")}, nil
}

func (h host) createNetwork(name string, cidr netip.Prefix, mode string) (err error) {
	n := netXML{Name: name, Metadata: &netMeta{Mark: &struct{}{}}}
	n.IPs = []address{{Address: cidr.Addr().Next().String(), Prefix: fmt.Sprint(cidr.Bits())}}
	if mode != "isolated" {
		n.Forward = &forward{Mode: "nat"}
	}
	if err := h.giveXML(n, "net-define", "@"); err != nil {
		return err
	}
	defer func() { // nothing half done stays
		if err != nil {
			err = errors.Join(err, h.do("net-undefine", name))
		}
	}()
	if err := h.do("net-start", name); err != nil {
		return err
	}
	if err := h.do("net-autostart", name); err != nil {
		return errors.Join(err, h.do("net-destroy", name))
	}
	return nil
}

// unused is an error when a machine is in the network.
func (h host) unused(name string) error {
	all, err := h.machines()
	if err != nil {
		return err
	}
	var in []string
	for _, m := range all {
		for _, i := range m.Devices.Interfaces {
			if i.Source.Network == name && !slices.Contains(in, m.Name) {
				in = append(in, m.Name)
			}
		}
	}
	if len(in) > 0 {
		return fmt.Errorf("the network %s is used by the machine %s", name, strings.Join(in, ", "))
	}
	return nil
}
