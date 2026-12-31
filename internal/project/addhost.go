package project

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// HostEntry is a host to write in hosts.yaml. The passwords are names of the
// vault.
type HostEntry struct {
	Name, Address, User    string
	Key                    string
	Port                   int
	Groups                 []string
	Password, SudoPassword string
	Access                 string // the name of a credential
}

// CheckAddress refuses what ssh would take as an option, or as something else.
func CheckAddress(address, user string) error {
	if address == "" {
		return errors.New("the address is missing")
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_\[:][A-Za-z0-9_.:%\]-]*$`).MatchString(address) {
		return fmt.Errorf("%q is not an address: use a name or an IP, like 192.0.2.10", address)
	}
	if user != "" && !regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.@\\-]*$`).MatchString(user) {
		return fmt.Errorf("%q is not the name of a user", user)
	}
	return nil
}

// SecretName makes a name that the vault takes: "ssh_web-1" is "ssh_web_1".
func SecretName(s string) string {
	return regexp.MustCompile(`[^a-z0-9_]`).ReplaceAllString(strings.ToLower(s), "_")
}

// AddHost gives the text with one more host. The lines that are there do not
// change.
func AddHost(dir, text string, e HostEntry) (string, error) {
	before, err := ParseHosts(dir, HostsFile, []byte(text))
	if err != nil {
		return "", err
	}
	if !hostName.MatchString(e.Name) || e.Name == "all" {
		return "", fmt.Errorf("%q is not a valid host name: use letters, numbers, - and _, like web1", e.Name)
	}
	if h := before.Hosts[e.Name]; h != nil {
		return "", fmt.Errorf("there is already a host %q, in %s", e.Name, h.File)
	}
	if e.Port < 0 || e.Port > 65535 {
		return "", errors.New("the port goes from 1 to 65535")
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if text == "" {
		lines = nil
	}
	at, indent, head := len(lines), "  ", []string{"", "hosts:"}
	if doc.Kind != 0 && doc.Content[0].Kind == yaml.MappingNode {
		root := doc.Content[0]
		for i := 0; i < len(root.Content); i += 2 {
			k, v := root.Content[i], root.Content[i+1]
			if k.Value != "hosts" {
				continue
			}
			head = nil
			switch {
			case v.Tag == "!!null" && v.Value == "":
				at = k.Line
			case v.Kind != yaml.MappingNode || v.Style&yaml.FlowStyle != 0:
				return "", errors.New("hosts: is written with { } in " + HostsFile + ": add the host in the text")
			default:
				at, indent = last(v), strings.Repeat(" ", v.Content[0].Column-1)
			}
		}
	}
	out := slices.Insert(lines, at, append(head, e.lines(indent)...)...)
	result := strings.TrimLeft(strings.Join(out, "\n"), "\n") + "\n"
	// Read again: a file written in some rare way is refused, never damaged.
	after, err := ParseHosts(dir, HostsFile, []byte(result))
	if err == nil && after.Hosts[e.Name] != nil {
		added := *after.Hosts[e.Name]
		delete(after.Hosts, e.Name)
		for _, g := range added.Groups { // the host can have made a group
			if _, had := before.Groups[g]; !had {
				delete(after.Groups, g)
			}
		}
		if added.Address == e.Address && reflect.DeepEqual(before, after) {
			return result, nil
		}
	}
	return "", errors.Join(errors.New("could not add the host by itself: add it in the text of "+HostsFile), err)
}

func last(n *yaml.Node) int {
	line := n.Line
	if n.Kind == yaml.ScalarNode {
		line += strings.Count(strings.TrimRight(n.Value, "\n"), "\n")
		if n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
			line++
		}
	}
	for _, c := range n.Content {
		line = max(line, last(c))
	}
	return line
}

func (e HostEntry) lines(indent string) []string {
	plain := func(v any) string {
		b, _ := yaml.Marshal(v)
		return strings.TrimSpace(string(b))
	}
	out := []string{indent + e.Name + ":"}
	add := func(name, value string) { out = append(out, indent+"  "+name+": "+value) }
	add("address", plain(e.Address))
	if e.User != "" {
		add("user", plain(e.User))
	}
	if e.Port != 0 && e.Port != 22 {
		add("port", plain(e.Port))
	}
	if e.Key != "" {
		add("key", plain(e.Key))
	}
	if e.Access != "" {
		add("access", e.Access)
	}
	if len(e.Groups) > 0 {
		add("groups", "["+strings.Join(e.Groups, ", ")+"]")
	}
	if e.Password != "" {
		add("password", "${{ vault."+e.Password+" }}")
	}
	if e.SudoPassword != "" {
		add("sudo_password", "${{ vault."+e.SudoPassword+" }}")
	}
	return out
}
