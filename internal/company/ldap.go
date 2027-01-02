package company

import (
	"cmp"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"
)

// ErrNotThere is for who the directory does not know, or whose password is another.
var ErrNotThere = errors.New("the directory did not take the name and the password")

// open connects, always with TLS: the password of a person goes in it.
func (l *LDAP) open(ctx context.Context) (*ldap.Conn, error) {
	conf, err := trusting(l.CA)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(l.Address)
	if err != nil {
		return nil, err
	}
	conf.ServerName = u.Hostname()
	c, err := ldap.DialURL(l.Address, ldap.DialWithTLSConfig(conf), ldap.DialWithDialer(&net.Dialer{Timeout: wait}))
	if err != nil {
		return nil, fmt.Errorf("could not connect: %w", err)
	}
	c.SetTimeout(wait)
	if u.Scheme == "ldap" {
		if err := c.StartTLS(conf); err != nil {
			_ = c.Close()
			return nil, fmt.Errorf("the directory has to use TLS, and it did not work: %w", err)
		}
	}
	if err := ctx.Err(); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

// reading connects as the account that can search.
func (l *LDAP) reading(ctx context.Context, password string) (*ldap.Conn, error) {
	if password == "" { // it would be taken as nobody
		return nil, errors.New("the password of the account is missing")
	}
	c, err := l.open(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.Bind(l.Account, password); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("it did not take the account %s with its password: %w", l.Account, err)
	}
	return c, nil
}

// Try finds out whether an admin wrote it well.
func (l *LDAP) Try(ctx context.Context, password string) error {
	c, err := l.reading(ctx, password)
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = c.Search(ldap.NewSearchRequest(l.Base, ldap.ScopeBaseObject, ldap.NeverDerefAliases, 1, int(wait/time.Second), false, "(objectClass=*)", []string{"1.1"}, nil))
	if err != nil {
		return fmt.Errorf("it did not find the base %s: %w", l.Base, err)
	}
	// Any person shows whether the account can see who they are.
	some, err := c.Search(ldap.NewSearchRequest(l.Base, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 1, int(wait/time.Second), false, "("+l.Login+"=*)", unchanging, nil))
	if err != nil && !ldap.IsErrorWithCode(err, ldap.LDAPResultSizeLimitExceeded) {
		return fmt.Errorf("could not search: %w", err)
	}
	if some != nil && len(some.Entries) > 0 && subjectOf(some.Entries[0]) == "" {
		return errNoID
	}
	return nil
}

// unchanging are the attributes that are of one person forever, in the directories
// that people use.
var unchanging = []string{"entryUUID", "objectGUID", "nsUniqueId", "ipaUniqueID"}

var errNoID = errors.New("the account cannot see what never changes of a person, and capiops needs one of these attributes: entryUUID, objectGUID, nsUniqueId, ipaUniqueID")

func subjectOf(e *ldap.Entry) string {
	for _, a := range unchanging {
		if v := e.GetEqualFoldRawAttributeValue(a); len(v) > 0 {
			return a + " " + hex.EncodeToString(v)
		}
	}
	return ""
}

// Provider is its name in what is kept.
func (l *LDAP) Provider() string { return "ldap " + strings.ToLower(l.Base) }

// Find looks for who has this name. It proves nothing yet: that is Prove.
func (l *LDAP) Find(ctx context.Context, account, name string) (out Person, err error) {
	if name == "" {
		return out, ErrNotThere
	}
	c, err := l.reading(ctx, account)
	if err != nil {
		return out, err
	}
	defer c.Close()
	search := func(filter string, most int, attributes ...string) (*ldap.SearchResult, error) {
		return c.Search(ldap.NewSearchRequest(l.Base, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, most, int(wait/time.Second), false, filter, attributes, nil))
	}
	found, err := search("("+l.Login+"="+ldap.EscapeFilter(name)+")", 2, append([]string{l.Login, "memberOf", "displayName", "cn", "mail"}, unchanging...)...)
	if ldap.IsErrorWithCode(err, ldap.LDAPResultSizeLimitExceeded) || err == nil && len(found.Entries) != 1 {
		return out, ErrNotThere // nobody, or more than one
	}
	if err != nil {
		return out, fmt.Errorf("could not search: %w", err)
	}
	e := found.Entries[0]
	if e.DN == "" {
		return out, ErrNotThere
	}
	out = Person{DN: e.DN, Provider: l.Provider(), Name: e.GetEqualFoldAttributeValue(l.Login), Email: e.GetEqualFoldAttributeValue("mail"),
		FullName: cmp.Or(e.GetEqualFoldAttributeValue("displayName"), e.GetEqualFoldAttributeValue("cn")), How: "with LDAP"}
	// The DN is a name, that another person can have later.
	if out.Subject = subjectOf(e); out.Subject == "" {
		return out, errNoID
	}
	out.Groups = groupNames(e.GetEqualFoldAttributeValues("memberOf"))
	// Many directories say it only in the group.
	dn, uid := ldap.EscapeFilter(e.DN), ldap.EscapeFilter(out.Name)
	in, err := search("(|(member="+dn+")(uniqueMember="+dn+")(memberUid="+uid+"))", 0, "cn")
	if err != nil && !ldap.IsErrorWithCode(err, ldap.LDAPResultSizeLimitExceeded) {
		return out, fmt.Errorf("could not search the groups: %w", err)
	}
	if in != nil {
		var all []string
		for _, g := range in.Entries {
			all = append(all, g.DN)
		}
		out.Groups = append(out.Groups, groupNames(all)...)
	}
	return out, nil
}

// Prove tries the password in the name of that person, in a connection that does
// nothing else. In many directories some wrong ones close the account, so who calls
// it limits the tries.
func (l *LDAP) Prove(ctx context.Context, p Person, password string) error {
	if p.DN == "" || password == "" { // an empty one is taken as nobody, and that is not a proof
		return ErrNotThere
	}
	theirs, err := l.open(ctx)
	if err != nil {
		return err
	}
	defer theirs.Close()
	err = theirs.Bind(p.DN, password)
	if e := (*ldap.Error)(nil); errors.As(err, &e) && e.ResultCode < ldap.ErrorNetwork && e.ResultCode != ldap.LDAPResultUnavailable && e.ResultCode != ldap.LDAPResultBusy {
		return ErrNotThere // wrong, blocked, or expired
	}
	return err
}

// groupNames gives, of each group, the whole name and the short one: an admin can
// write cn=infra,ou=groups,dc=example,dc=com or only infra. A short one with = is not
// used: who makes a group could write there the whole name of another.
func groupNames(dns []string) (out []string) {
	for _, text := range dns {
		out = append(out, text)
		if dn, err := ldap.ParseDN(text); err == nil && len(dn.RDNs) > 0 && len(dn.RDNs[0].Attributes) == 1 {
			if short := dn.RDNs[0].Attributes[0].Value; !strings.Contains(short, "=") {
				out = append(out, short)
			}
		}
	}
	return out
}
