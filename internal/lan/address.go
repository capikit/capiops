package lan

import (
	"net"
	"strings"
)

// Address is the one of this computer that its network reaches, or nil. The
// route is asked to the system: nothing is sent to that address.
func Address() net.IP {
	c, err := net.Dial("udp4", "192.0.2.1:9")
	if err != nil {
		return nil
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP
}

// Place is one address of this computer, and the network that it is on.
type Place struct {
	IP      net.IP
	Network string
}

// Places are the addresses where others can reach this computer, without the
// ones of containers.
func Places() (out []Place) {
	all, _ := net.Interfaces()
	for _, i := range all {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || ofContainers(i.Name) {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLinkLocalUnicast() {
				out = append(out, Place{n.IP.To4(), i.Name})
			}
		}
	}
	return out
}

func ofContainers(name string) bool {
	for _, start := range []string{"docker", "br-", "veth", "virbr", "podman", "cni", "flannel"} {
		if strings.HasPrefix(name, start) {
			return true
		}
	}
	return false
}

// IsPrivate says whether an address is of a network at home, of a company or of
// a VPN, and not of the internet.
func IsPrivate(ip net.IP) bool {
	for _, r := range private {
		if _, n, err := net.ParseCIDR(r); err == nil && n.Contains(ip) {
			return true
		}
	}
	return false
}
