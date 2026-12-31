package remote

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/project"
)

// Identity is who a server says it is. Nobody but its owner can say whether that
// is true: that is why it is shown.
type Identity struct {
	Known bool `json:"known"` // this computer already trusts it
	// Changed is another identity than the one that this computer knew.
	Changed bool `json:"changed"`
	// Forget are the commands that make this computer forget the old one.
	Forget      []string `json:"forget,omitempty"`
	Type        string   `json:"type"`
	Fingerprint string   `json:"fingerprint"` // as ssh shows it

	key  ssh.PublicKey
	at   place
	host string // as it was asked for
	port int
}

// Of says whether it was asked for with this address.
func (i Identity) Of(address string, port int) bool { return i.host == address && i.port == port }

// Address is where it was seen.
func (i Identity) Address() string { return i.at.address() }

// place is where ssh would go, after reading its settings.
type place struct {
	name, port string
	known      []string // the files with the servers that it trusts
	jump       bool
}

func (p place) address() string { return net.JoinHostPort(p.name, p.port) }

func whereIs(ctx context.Context, h *project.Host, o Options) (p place, err error) {
	args := append(append([]string{"-G"}, access(h, o)...), "--", h.Address)
	out, err := exec.CommandContext(ctx, "ssh", args...).Output()
	if err != nil {
		return p, fmt.Errorf("could not read the settings of ssh: %w", err)
	}
	lines := bufio.NewScanner(bytes.NewReader(out))
	alias := ""
	for lines.Scan() {
		k, v, _ := strings.Cut(lines.Text(), " ")
		switch k {
		case "hostname":
			p.name = v
		case "port":
			p.port = v
		case "hostkeyalias":
			alias = v
		case "proxyjump", "proxycommand":
			p.jump = p.jump || v != "none"
		case "userknownhostsfile", "globalknownhostsfile":
			for _, f := range strings.Fields(v) {
				if rest, ok := strings.CutPrefix(f, "~/"); ok {
					if home, err := os.UserHomeDir(); err == nil {
						f = filepath.Join(home, rest)
					}
				}
				p.known = append(p.known, f)
			}
		}
	}
	if alias != "" {
		p.jump = true // it is known by a name that only its owner understands
	}
	p.known = append(p.known, o.KnownHosts)
	return p, nil
}

// Err is for a server that is not the one that was known.
func (i Identity) Err() error {
	if !i.Changed {
		return nil
	}
	return fmt.Errorf("this server has another identity than the one that was known. If it was not installed again, find out why before connecting. If it was, forget the old one and try again:\n%s", strings.Join(i.Forget, "\n"))
}

var errByHand = errors.New("this server is reached in a special way, by the settings of ssh: connect to it once in the terminal, with `cops ssh`")

// algorithms are the ones of the identity of a server, the best ones first.
var algorithms = []string{ssh.KeyAlgoED25519, ssh.KeyAlgoECDSA256, ssh.KeyAlgoECDSA384, ssh.KeyAlgoECDSA521, ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSASHA512}

var errSeen = errors.New("the key was seen")

// Identify asks a server for its key, without getting into it. It is only one
// connection: servers stop answering for a while to who makes many without
// getting in.
func Identify(ctx context.Context, h *project.Host, o Options) (id Identity, err error) {
	id.host, id.port = h.Address, h.Port
	if id.at, err = whereIs(ctx, h, o); err != nil {
		return id, err
	}
	if id.at.jump {
		return id, errByHand
	}
	old := id.at.keys()
	var before []ssh.PublicKey
	for _, k := range old {
		before = append(before, k.Key)
	}
	c := &ssh.ClientConfig{
		User: "capiops", Timeout: 10 * time.Second, HostKeyAlgorithms: slices.Clone(algorithms),
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error { id.key = key; return errSeen },
	}
	// A server has a key of each type. As ssh does, it is asked for one that is
	// known, to compare.
	slices.SortStableFunc(c.HostKeyAlgorithms, func(a, b string) int {
		known := func(algorithm string) int {
			if slices.ContainsFunc(before, func(k ssh.PublicKey) bool {
				return k.Type() == algorithm || k.Type() == ssh.KeyAlgoRSA && strings.HasPrefix(algorithm, "rsa-")
			}) {
				return 0
			}
			return 1
		}
		return cmp.Compare(known(a), known(b))
	})
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", id.at.address())
	if err != nil {
		return id, fmt.Errorf("%s did not answer. Check the address, the port, and whether it is on", id.at.address())
	}
	defer conn.Close()
	if d, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(d)
	}
	if _, _, _, err := ssh.NewClientConn(conn, id.at.address(), c); id.key == nil {
		return id, fmt.Errorf("%s answered, but not as an SSH server that this computer understands: %w", id.at.address(), err)
	}
	id.Type, id.Fingerprint = strings.TrimPrefix(id.key.Type(), "ssh-"), ssh.FingerprintSHA256(id.key)
	id.Known = slices.ContainsFunc(before, func(k ssh.PublicKey) bool { return bytes.Equal(k.Marshal(), id.key.Marshal()) })
	// Also when it is of another type: who pretends to be the server would not
	// show the type that is known.
	if id.Changed = len(before) > 0 && !id.Known; id.Changed {
		for _, k := range old {
			if c := "ssh-keygen -R " + quote(knownhosts.Normalize(id.at.address())) + " -f " + quote(k.Filename); !slices.Contains(id.Forget, c) {
				id.Forget = append(id.Forget, c)
			}
		}
	}
	return id, nil
}

// keys are the ones that this computer knows for the place.
func (p place) keys() (out []knownhosts.KnownKey) {
	for _, f := range p.known {
		check, err := knownhosts.New(f)
		if err != nil {
			continue // it does not exist
		}
		var other *knownhosts.KeyError
		if err := check(p.address(), &net.TCPAddr{}, noKey{}); errors.As(err, &other) {
			out = append(out, other.Want...)
		}
	}
	return out
}

// noKey is not the one of any server, so that comparing it gives the ones that
// are known.
type noKey struct{}

func (noKey) Type() string                        { return "none" }
func (noKey) Marshal() []byte                     { return nil }
func (noKey) Verify([]byte, *ssh.Signature) error { return errors.New("not a key") }

// Trust writes down the identity of a server, if it is the one that a person
// confirmed.
func Trust(id Identity, o Options, fingerprint string) error {
	switch {
	case id.Known:
		return nil
	case id.Changed:
		return id.Err()
	case id.key == nil || id.Fingerprint != fingerprint:
		return errors.New("the identity of the server is not the one that you confirmed: look at it again")
	}
	unlock, err := files.Lock(filepath.Dir(filepath.Dir(o.KnownHosts)))
	if err != nil {
		return err
	}
	defer unlock()
	f, err := os.OpenFile(o.KnownHosts, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(knownhosts.Line([]string{knownhosts.Normalize(id.at.address())}, id.key) + "\n")
	return errors.Join(err, f.Close())
}

// Forget takes a host out of the ones that capiops trusts. What ssh itself knows
// stays as it is.
func Forget(ctx context.Context, h *project.Host, o Options) error {
	at, err := whereIs(ctx, h, o)
	if err != nil {
		return err
	}
	dir := filepath.Dir(o.KnownHosts)
	unlock, err := files.Lock(filepath.Dir(dir))
	if err != nil {
		return err
	}
	defer unlock()
	text, err := os.ReadFile(o.KnownHosts)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	name, out := knownhosts.Normalize(at.address()), ""
	for line := range strings.Lines(string(text)) {
		if first, _, _ := strings.Cut(line, " "); first != name { // as Trust writes it
			out += line
		}
	}
	if out == string(text) {
		return nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return files.Replace(root, filepath.Base(o.KnownHosts), []byte(out), 0o600)
}
