package main

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// birth is what a cloud image reads the first time that it starts.
type birth struct {
	name, id, mac string
	keys          []string
	ip            string       // empty is by DHCP
	at            netip.Prefix // this computer, in the network
	isolated      bool
}

type group map[string]any

func (b birth) files() (map[string][]byte, error) {
	card := group{"match": group{"macaddress": b.mac}, "set-name": "eth0"}
	if b.ip == "" {
		card["dhcp4"] = true
	} else {
		card["addresses"] = []string{fmt.Sprintf("%s/%d", b.ip, b.at.Bits())}
		card["nameservers"] = group{"addresses": []string{b.at.Addr().String()}}
		if !b.isolated {
			card["routes"] = []group{{"to": "0.0.0.0/0", "via": b.at.Addr().String()}}
		}
	}
	user, err1 := json.Marshal(group{"ssh_pwauth": false, "ssh_authorized_keys": b.keys, "manage_etc_hosts": "localhost"})
	meta, err2 := json.Marshal(group{"instance-id": b.id, "local-hostname": b.name})
	network, err3 := json.Marshal(group{"version": 2, "ethernets": group{"eth0": card}})
	// JSON is also YAML.
	return map[string][]byte{
		"user-data": append([]byte("#cloud-config\n"), user...), "meta-data": meta, "network-config": network,
	}, errors.Join(err1, err2, err3)
}

// newMAC is one of the range of QEMU.
func newMAC() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return fmt.Sprintf("52:54:00:%02x:%02x:%02x", b[0], b[1], b[2])
}

// readKeys takes public keys, each one as a file or as its text.
func readKeys(all []string) ([]string, error) {
	var out []string
	for _, k := range all {
		text := k
		if !strings.Contains(k, " ") || strings.HasPrefix(k, "~/") || strings.HasPrefix(k, "/") {
			path := k
			if rest, ok := strings.CutPrefix(k, "~/"); ok {
				home, err := os.UserHomeDir()
				if err != nil {
					return nil, err
				}
				path = filepath.Join(home, rest)
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return nil, fmt.Errorf("ssh_key: %w", err)
			}
			text = string(b)
		}
		if strings.Contains(text, "PRIVATE KEY") {
			return nil, fmt.Errorf("ssh_key: %s is a private key. Give the public one, which ends in .pub", k)
		}
		for line := range strings.Lines(text) {
			line = strings.TrimSpace(line)
			if line == "" || line[0] == '#' {
				continue
			}
			if kind, _, _ := strings.Cut(line, " "); !strings.HasPrefix(kind, "ssh-") && !strings.HasPrefix(kind, "ecdsa-") && !strings.HasPrefix(kind, "sk-") {
				return nil, errors.New("ssh_key: this is not a public key of SSH")
			}
			out = append(out, line)
		}
	}
	return out, nil
}

const sector = 2048

// iso is a disc with the files in its root, in ISO 9660. It has just what Linux
// needs to read it.
func iso(label string, files map[string][]byte) []byte {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)

	const table, tableBig, root = 18, 19, 20
	next := uint32(root + 1)
	var dir, data []byte
	dir = append(dir, record("\x00", root, sector, true)...)
	dir = append(dir, record("\x01", root, sector, true)...)
	for _, name := range names {
		text := files[name]
		dir = append(dir, record(name, next, uint32(len(text)), false)...)
		block := pad(text)
		data = append(data, block...)
		next += uint32(len(block) / sector)
	}

	// The volume, where numbers go in the two orders of bytes.
	v := make([]byte, sector)
	copy(v, "\x01CD001\x01")
	for i := 8; i < 72; i++ {
		v[i] = ' '
	}
	copy(v[40:], label)
	both32(v[80:], next)
	both16(v[120:], 1)
	both16(v[124:], 1)
	both16(v[128:], sector)
	path := []byte{1, 0, root, 0, 0, 0, 1, 0, 0, 0}
	both32(v[132:], uint32(len(path)))
	binary.LittleEndian.PutUint32(v[140:], table)
	binary.BigEndian.PutUint32(v[148:], tableBig)
	copy(v[156:], record("\x00", root, sector, true))
	for i := 190; i < 813; i++ {
		v[i] = ' '
	}
	for _, at := range []int{813, 830, 847, 864} { // no dates
		copy(v[at:], "0000000000000000\x00")
	}
	v[881] = 1

	out := make([]byte, 16*sector)
	out = append(out, v...)
	out = append(out, pad([]byte("\xffCD001\x01"))...)
	out = append(out, pad(path)...)
	out = append(out, pad([]byte{1, 0, 0, 0, 0, root, 0, 1, 0, 0})...)
	out = append(out, pad(dir)...)
	return append(out, data...)
}

func record(name string, at, size uint32, dir bool) []byte {
	length := 33 + len(name)
	length += length % 2
	r := make([]byte, length)
	r[0] = byte(length)
	both32(r[2:], at)
	both32(r[10:], size)
	copy(r[18:], []byte{100, 1, 1, 0, 0, 0, 0}) // the first day of 2000
	if dir {
		r[25] = 2
	}
	both16(r[28:], 1)
	r[32] = byte(len(name))
	copy(r[33:], name)
	return r
}

func both16(to []byte, n uint16) {
	binary.LittleEndian.PutUint16(to, n)
	binary.BigEndian.PutUint16(to[2:], n)
}

func both32(to []byte, n uint32) {
	binary.LittleEndian.PutUint32(to, n)
	binary.BigEndian.PutUint32(to[4:], n)
}

// pad fills the last sector.
func pad(b []byte) []byte {
	return append(slices.Clone(b), make([]byte, (sector-len(b)%sector)%sector)...)
}
