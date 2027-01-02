package app

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/dnscert"
	"github.com/capikit/capiops/internal/lan"
	"github.com/capikit/capiops/internal/store"
)

// The name of a server on a private network, like my-home.duckdns.org, with a
// certificate that every browser trusts. All of it is in the database, so that who
// changes it, in the terminal of the server or by the network, sees the same. Only
// the server works on it: it points the name, asks for the certificate and renews it.
//
// Without it, or when it fails, the server goes on with its address and with the
// certificate that it makes by itself.

// HTTPS is the name of a server, and how its certificate is.
type HTTPS struct {
	Enabled  bool   `json:"enabled"`
	Provider string `json:"provider,omitempty"`
	Domain   string `json:"domain,omitempty"`
	// URL is where to open it.
	URL string `json:"url,omitempty"`
	IP  string `json:"ip,omitempty"` // where the name leads
	// AutoIP is when it follows the address of the server.
	AutoIP bool `json:"auto_ip,omitempty"`
	// State is off, pending, issued or error.
	State    string     `json:"state"`
	Error    string     `json:"error,omitempty"` // also of a renewal, with a certificate that is still good
	NextTry  *time.Time `json:"next_try,omitempty"`
	NotAfter *time.Time `json:"not_after,omitempty"`
	Issuer   string     `json:"issuer,omitempty"`
	// Resolves is false when the DNS of the server does not give this address for
	// the name, as with a router that hides private ones.
	Resolves *bool `json:"resolves,omitempty"`
	// Places are the addresses of the server, to choose one.
	Places []HTTPSPlace `json:"places"`
}

// HTTPSPlace is one address of the server, and the network that it is on.
type HTTPSPlace struct {
	IP      string `json:"ip"`
	Network string `json:"network"`
	// Usual is the one that the name follows when nobody chooses.
	Usual bool `json:"usual,omitempty"`
}

// The states of HTTPS.
const (
	HTTPSOff     = "off"
	HTTPSPending = "pending"
	HTTPSIssued  = "issued"
	HTTPSError   = "error"
)

// NewHTTPS is what an admin chooses.
type NewHTTPS struct {
	// Domain also says which DNS service it is of: my-home.duckdns.org is of DuckDNS.
	Domain string `json:"domain"`
	// Token is of the account in the DNS service. Empty keeps the one that is there.
	Token string `json:"token,omitempty"`
	// IP is where the name leads. Empty follows the address of the server.
	IP string `json:"ip,omitempty"`
}

var (
	errNoName       = Invalid(errors.New("this server has no name yet"))
	errHTTPSCentral = &Error{Message: "only a server has a name: `cops server --help`", Code: codeNotCentral}
)

const (
	// The authority takes only a few mistakes an hour, so each try waits longer.
	httpsFirstTry = 5 * time.Minute
	httpsLastTry  = 12 * time.Hour
	httpsLook     = 10 * time.Minute // the address of the server is looked at this often
	httpsEach     = 2 * time.Second  // and the choices of the admin
	longestToken  = 500
)

// naming is the part of a Home that looks after the name.
type naming struct {
	provider func(domain, token string) dnscert.Provider
	issue    func(ctx context.Context, account []byte, name string, p dnscert.Provider) ([]byte, error)
	resolve  func(ctx context.Context, name string) ([]string, error)
	address  func() net.IP

	mu     sync.Mutex
	domain string
	cert   *tls.Certificate
	sealed []byte // what cert was read from
	token  []byte // of the choice that was looked at last
	looked time.Time
}

func newNaming() *naming {
	return &naming{provider: dnscert.NewProvider, issue: dnscert.Issuer{}.Issue, resolve: net.DefaultResolver.LookupHost, address: lan.Address}
}

// Certificate is the one of the name, for who came by it, or nil.
func (h *Home) Certificate(hello *tls.ClientHelloInfo) *tls.Certificate {
	n := h.names
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.cert == nil || !strings.EqualFold(strings.TrimSuffix(hello.ServerName, "."), n.domain) || time.Now().After(n.cert.Leaf.NotAfter) {
		return nil
	}
	return n.cert
}

// isServer says whether these are the data of a server, also for who is in its
// terminal.
func (h *Home) isServer(ctx context.Context) error {
	if h.Central {
		return nil
	}
	if v, err := h.Vault.Status(ctx); err != nil || !v.Alone {
		return cmp.Or[error](err, errHTTPSCentral)
	}
	return nil
}

// listens is the address and the port that the settings give.
func (h *Home) listens() (net.IP, string, error) {
	conf, err := config.Load(config.Home, h.Conf)
	if err != nil {
		return nil, "", err
	}
	host, port, err := net.SplitHostPort(conf.GetString(config.Listen))
	if err != nil {
		return nil, "", err
	}
	ip := net.ParseIP(host)
	if ip != nil && ip.IsUnspecified() {
		ip = nil
	}
	return ip, port, nil
}

// ownIP is the address that the name follows.
func (h *Home) ownIP() (net.IP, error) {
	ip, _, err := h.listens()
	if err != nil {
		return nil, err
	}
	if ip == nil {
		ip = h.names.address()
	}
	if ip == nil || ip.To4() == nil {
		return nil, errors.New("this server has no address on a network right now")
	}
	return ip, nil
}

// HTTPS says how the name is.
func (h *Home) HTTPS(ctx context.Context) (out HTTPS, err error) {
	if err := h.isServer(ctx); err != nil {
		return out, err
	}
	out.State, out.Places = HTTPSOff, []HTTPSPlace{}
	usual, _ := h.ownIP()
	listens, port, err := h.listens()
	if err != nil {
		return out, err
	}
	for _, p := range lan.Places() {
		if listens == nil || listens.Equal(p.IP) { // nobody reaches it by another one
			out.Places = append(out.Places, HTTPSPlace{IP: p.IP.String(), Network: p.Network, Usual: p.IP.Equal(usual)})
		}
	}
	x, err := h.Store.HTTPS(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Enabled, out.Provider, out.Domain, out.IP, out.AutoIP, out.Resolves = true, x.Provider, x.Domain, cmp.Or(x.IP, x.Pointed), x.IP == "", x.Resolves
	out.URL = "https://" + x.Domain + "/"
	if port != "443" {
		out.URL = "https://" + net.JoinHostPort(x.Domain, port) + "/"
	}
	out.State, out.Error = HTTPSPending, x.Error
	if x.Error != "" {
		out.State = HTTPSError
		if next := time.UnixMilli(x.Next); x.Next > 0 {
			out.NextTry = &next
		}
	}
	if c := h.certificateOf(ctx, x); c != nil {
		out.State, out.NotAfter = HTTPSIssued, &c.Leaf.NotAfter
		out.Issuer = strings.Join(c.Leaf.Issuer.Organization, ", ")
		out.Issuer = cmp.Or(out.Issuer, c.Leaf.Issuer.CommonName)
	}
	return out, nil
}

const (
	aboutToken       = "https token"
	aboutAccount     = "https account"
	aboutCertificate = "https certificate"
)

// certificateOf is nil when there is none that is good for the name.
func (h *Home) certificateOf(ctx context.Context, x *store.HTTPS) *tls.Certificate {
	if x.Certificate == nil {
		return nil
	}
	text, err := h.Vault.Unseal(ctx, x.Certificate, aboutCertificate)
	if err != nil {
		return nil
	}
	c, err := dnscert.Parse(text)
	if err != nil || c.Leaf.VerifyHostname(x.Domain) != nil || time.Now().After(c.Leaf.NotAfter) {
		return nil
	}
	return c
}

// SetHTTPS gives the server a name, or another one. It points the name first, which
// is how a wrong token is found out at once. The certificate comes later, by the
// server itself.
func (h *Home) SetHTTPS(ctx context.Context, in NewHTTPS) error {
	if err := h.isServer(ctx); err != nil {
		return err
	}
	before, err := h.Store.HTTPS(ctx)
	if errors.Is(err, store.ErrNotFound) {
		before = &store.HTTPS{}
	} else if err != nil {
		return err
	}
	domain, err := dnscert.FullName(in.Domain)
	if err != nil {
		return Wrong("domain", err)
	}
	service := dnscert.ServiceOf(domain)
	token := strings.TrimSpace(in.Token)
	switch {
	case len(token) > longestToken:
		return Wrong("token", errors.New("this is too long to be the token of an account"))
	case token == "" && before.Provider == service:
		old, err := h.Vault.Unseal(ctx, before.Token, aboutToken)
		if err != nil {
			return err
		}
		token = string(old)
	case token == "":
		return Wrong("token", errors.New("the token of your account in the DNS service is missing"))
	}
	to, err := h.ownIP()
	if in.IP = strings.TrimSpace(in.IP); in.IP != "" {
		if to = net.ParseIP(in.IP).To4(); to == nil || to.IsUnspecified() {
			return Wrong("ip", errors.New("this is an address like 192.0.2.10"))
		}
		in.IP = to.String()
	} else if err != nil {
		return Wrong("ip", err)
	}
	if to.IsLoopback() {
		return Wrong("ip", errors.New("only this computer reaches this address. Change the setting listen to the one of a network first"))
	}
	if err := h.names.provider(domain, token).SetAddress(ctx, to.String()); err != nil {
		return Wrong("token", err)
	}
	x := store.HTTPS{Provider: service, Domain: domain, IP: in.IP, Pointed: to.String(), Account: before.Account}
	if before.Domain == domain {
		x.Certificate = before.Certificate
	}
	if x.Token, err = h.Vault.Seal(ctx, []byte(token), aboutToken); err != nil {
		return err
	}
	c := store.Change{Action: "domain set", Target: domain, Before: before.Domain, After: domain, Detail: "by " + service + ", to " + to.String()}
	return h.changing(ctx, c, func(ctx context.Context) error { return h.Store.SetHTTPS(ctx, x) })
}

// DeleteHTTPS forgets the name, the token and the certificate. What is in the DNS
// service stays there.
func (h *Home) DeleteHTTPS(ctx context.Context) error {
	if err := h.isServer(ctx); err != nil {
		return err
	}
	x, err := h.Store.HTTPS(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return errNoName
	}
	if err != nil {
		return err
	}
	return h.changing(ctx, store.Change{Action: "domain delete", Target: x.Domain}, h.Store.DeleteHTTPS)
}

// RunHTTPS looks after the name until the end of ctx. It is only for the server.
func (h *Home) RunHTTPS(ctx context.Context) {
	h.lookAtName(ctx)
	each := time.NewTicker(httpsEach)
	defer each.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-each.C:
			h.lookAtName(ctx)
		}
	}
}

// lookAtName does what is missing now.
func (h *Home) lookAtName(ctx context.Context) {
	n := h.names
	x, err := h.Store.HTTPS(ctx)
	if errors.Is(err, store.ErrNotFound) {
		n.mu.Lock()
		n.domain, n.cert, n.sealed, n.token = "", nil, nil, nil
		n.mu.Unlock()
		return
	}
	if err != nil {
		if ctx.Err() == nil {
			h.Log.Error("could not see the name of the server", "error", err)
		}
		return
	}
	h.useCertificate(ctx, x)
	n.mu.Lock()
	again := !bytes.Equal(n.token, x.Token) || time.Since(n.looked) >= httpsLook
	if again {
		n.token, n.looked = x.Token, time.Now()
	}
	n.mu.Unlock()
	if !again {
		return
	}
	before := x.Error
	h.workOnName(ctx, x)
	if ctx.Err() != nil {
		return
	}
	if x.Error != "" && x.Error != before {
		h.Log.Error("the certificate of the name", "name", x.Domain, "error", x.Error, "next", time.UnixMilli(x.Next).Format(time.DateTime))
	}
	if err := h.Store.WorkedHTTPS(ctx, *x); err != nil {
		if !errors.Is(err, store.ErrNotFound) { // the admin chose again meanwhile
			h.Log.Error("could not keep the certificate of the name", "name", x.Domain, "error", err)
		}
		return
	}
	h.useCertificate(ctx, x)
}

func (h *Home) useCertificate(ctx context.Context, x *store.HTTPS) {
	n := h.names
	n.mu.Lock()
	same := n.domain == x.Domain && bytes.Equal(n.sealed, x.Certificate)
	n.mu.Unlock()
	if same {
		return
	}
	c := h.certificateOf(ctx, x)
	n.mu.Lock()
	defer n.mu.Unlock()
	n.domain, n.cert, n.sealed = x.Domain, c, x.Certificate
}

// workOnName points the name and gets the certificate, and writes in x how it went.
func (h *Home) workOnName(ctx context.Context, x *store.HTTPS) {
	now := time.Now()
	wrong := func(err error) {
		wait := min(httpsFirstTry<<min(x.Failures, 10), httpsLastTry)
		x.Failures++
		x.Next, x.Error = now.Add(wait).UnixMilli(), oneLine(dnscert.Short(err))
	}
	token, err := h.Vault.Unseal(ctx, x.Token, aboutToken)
	if err != nil {
		wrong(err)
		return
	}
	p := h.names.provider(x.Domain, string(token))
	to := x.IP
	if to == "" {
		if ip, err := h.ownIP(); err == nil && !ip.IsLoopback() {
			to = ip.String()
		}
	}
	if to != "" && to != x.Pointed {
		if err := p.SetAddress(ctx, to); err != nil {
			h.Log.Error("could not point the name to the server", "name", x.Domain, "error", err)
		} else {
			h.Log.Info("the name follows the server", "name", x.Domain, "address", to)
			x.Pointed = to
		}
	}
	x.Resolves = h.resolves(ctx, x)
	if c := h.certificateOf(ctx, x); c != nil {
		// With less than a third of its life, it is time for another one.
		if life := c.Leaf.NotAfter.Sub(c.Leaf.NotBefore); time.Until(c.Leaf.NotAfter) > life/3 {
			x.Failures, x.Next, x.Error = 0, 0, ""
			return
		}
	}
	if x.Next > now.UnixMilli() {
		return
	}
	text, err := h.issue(ctx, x, p)
	if err != nil {
		wrong(err)
		return
	}
	x.Certificate, x.Failures, x.Next, x.Error = text, 0, 0, ""
	h.Log.Info("the server has a certificate for its name", "name", x.Domain)
}

// issue gives a new certificate, sealed.
func (h *Home) issue(ctx context.Context, x *store.HTTPS, p dnscert.Provider) ([]byte, error) {
	var account []byte
	var err error
	if x.Account != nil {
		account, err = h.Vault.Unseal(ctx, x.Account, aboutAccount)
	} else if account, err = dnscert.NewAccount(); err == nil {
		x.Account, err = h.Vault.Seal(ctx, account, aboutAccount)
	}
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	text, err := h.names.issue(ctx, account, x.Domain, p)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", x.Domain, err)
	}
	return h.Vault.Seal(ctx, text, aboutCertificate)
}

// resolves asks the DNS of this computer for the name.
func (h *Home) resolves(ctx context.Context, x *store.HTTPS) *bool {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	all, _ := h.names.resolve(ctx, x.Domain)
	is := false
	for _, a := range all {
		is = is || a == cmp.Or(x.IP, x.Pointed)
	}
	return &is
}
