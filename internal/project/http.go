package project

import (
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/data"
	"github.com/capikit/capiops/internal/proto"
	"go.yaml.in/yaml/v3"
)

type httpArgs struct {
	URL      string            `yaml:"url" help:"Address, with http or https. Required."`
	Method   string            `yaml:"method" values:"GET,POST,PUT,PATCH,DELETE,HEAD" help:"Default: GET, or POST when something is sent."`
	Query    map[string]string `yaml:"query" help:"What goes after the ? of the address."`
	Headers  map[string]string `yaml:"headers" help:"Headers, like Authorization."`
	User     string            `yaml:"user" help:"User, for basic authentication."`
	Password string            `yaml:"password" help:"Password, for basic authentication."`
	JSON     yaml.Node         `yaml:"send_json" help:"Sends this as JSON."`
	Form     map[string]string `yaml:"send_form" help:"Sends this as a form."`
	Text     *string           `yaml:"send_text" help:"Sends this text."`
	Expect   List              `yaml:"expect_status" values:"200,201,204,404" help:"The status codes that are right. Default: any from 200 to 299."`
	Timeout  string            `yaml:"timeout" help:"Seconds to wait before giving up. Default: 30, or no limit for a download."`
	Verify   *bool             `yaml:"verify_certificate" help:"false accepts any certificate. Only for an address that you trust. Default: true."`
	ReadOnly *bool             `yaml:"read_only" help:"It changes nothing, so --check does it too. Default: true for GET and HEAD."`

	To         string `yaml:"download_to" help:"Saves the answer in this file, full path."`
	SHA256     string `yaml:"sha256" help:"What the downloaded file must be. Without it, a file that is already there is never replaced."`
	attributes `yaml:",inline"`
}

var (
	httpMethod = regexp.MustCompile(`^[A-Z]+$`)
	httpHeader = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]+$")
	hexDigest  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func checkURL(text string) error {
	if u, err := url.Parse(text); err != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("`url` must start with http:// or https://")
	}
	return nil
}

func buildHTTP(_ *builder, n yaml.Node, sc scope, out *proto.Step) (err error) {
	var a httpArgs
	if n.Kind == yaml.ScalarNode {
		a.URL = n.Value
	} else if err := options(n, &a, "http: { url: https://example.com }"); err != nil {
		return err
	}
	if err := expandAll(sc, &a.URL, &a.Method, &a.User, &a.Timeout, &a.SHA256); err != nil {
		return err
	}
	if err := checkURL(a.URL); err != nil {
		return err
	}
	shown, _, _ := strings.Cut(a.URL, "?") // what comes after can be a key
	if u, err := url.Parse(a.URL); err == nil && u.User != nil {
		return errors.New("do not write the password in `url`: use `user` and `password`")
	}
	if a.URL, err = withQuery(sc, a.URL, a.Query); err != nil {
		return err
	}
	h := &proto.HTTP{URL: a.URL, Insecure: a.Verify != nil && !*a.Verify}

	sent := 0
	for _, given := range []bool{!a.JSON.IsZero(), a.Form != nil, a.Text != nil} {
		if given {
			sent++
		}
	}
	if sent > 1 {
		return errors.New("use only one of `send_json`, `send_form` and `send_text`")
	}
	h.Method = strings.ToUpper(a.Method)
	if h.Method == "" {
		h.Method = map[bool]string{true: "POST", false: "GET"}[sent > 0]
	}
	if !httpMethod.MatchString(h.Method) {
		return fmt.Errorf("invalid `method`: %q", a.Method)
	}
	kind := ""
	switch {
	case !a.JSON.IsZero():
		kind = "application/json"
		v, err := tree(&a.JSON, sc.whole)
		if err != nil {
			return err
		}
		h.Body, h.Send = data.JSON(v), true
	case a.Form != nil:
		kind = "application/x-www-form-urlencoded"
		v, err := sc.formOf(a.Form)
		if err != nil {
			return err
		}
		h.Body, h.Send = v.Encode(), true
	case a.Text != nil:
		if h.Body, err = sc.expand(*a.Text); err != nil {
			return err
		}
		h.Send = true
	}
	for _, name := range slices.Sorted(maps.Keys(a.Headers)) {
		value, err := sc.expand(a.Headers[name])
		if err != nil {
			return err
		}
		if !httpHeader.MatchString(name) || strings.ContainsAny(value, "\r\n\x00") {
			return fmt.Errorf("invalid header %q", name)
		}
		if strings.EqualFold(name, "Content-Type") {
			kind = ""
		}
		h.Headers = append(h.Headers, name+": "+value)
	}
	if kind != "" {
		h.Headers = append(h.Headers, "Content-Type: "+kind)
	}
	if a.User != "" || a.Password != "" {
		password, err := sc.expand(a.Password)
		if err != nil {
			return err
		}
		if a.User == "" || strings.Contains(a.User, ":") {
			return errors.New("`user` is needed with `password`, and cannot have a colon")
		}
		h.Headers = append(h.Headers, "Authorization: Basic "+base64.StdEncoding.EncodeToString([]byte(a.User+":"+password)))
	}
	for _, text := range a.Expect {
		if err := expandAll(sc, &text); err != nil {
			return err
		}
		code, err := strconv.Atoi(text)
		if err != nil || code < 100 || code > 599 {
			return fmt.Errorf("invalid `expect_status`: %q is not a status code", text)
		}
		h.Expect = append(h.Expect, code)
	}
	if h.Seconds = 30; a.To != "" {
		h.Seconds = 0
	}
	if a.Timeout != "" {
		if h.Seconds, err = strconv.Atoi(a.Timeout); err != nil || h.Seconds < 1 {
			return fmt.Errorf("invalid `timeout`: %q", a.Timeout)
		}
	}
	h.ReadOnly = h.Method == "GET" || h.Method == "HEAD"
	if a.ReadOnly != nil {
		h.ReadOnly = *a.ReadOnly
	}
	if a.To != "" {
		if h.Method != "GET" || a.ReadOnly != nil || a.Expect != nil {
			return errors.New("with `download_to`, `method`, `expect_status` and `read_only` cannot be used")
		}
		return sc.download(a, h, out)
	}
	if a.SHA256 != "" || a.attributes != (attributes{}) {
		return errors.New("`sha256`, `mode`, `owner` and `group` are of the file: use them with `download_to`")
	}
	name(out, h.Method+" "+shown)
	out.HTTP = h
	return nil
}

func (sc scope) download(a httpArgs, h *proto.HTTP, out *proto.Step) (err error) {
	d := &proto.Download{HTTP: *h, SHA256: strings.ToLower(a.SHA256)}
	if d.SHA256 != "" && !hexDigest.MatchString(d.SHA256) {
		return errors.New("`sha256` has 64 letters and numbers, like the output of `sha256sum`")
	}
	if sc.here { // the file is of this computer
		if err := sc.local(&a.To); err != nil {
			return err
		}
	} else if err := expandAll(sc, &a.To); err != nil {
		return err
	}
	if strings.HasSuffix(a.To, "/") {
		return errors.New("`download_to` is the path of the file, not of the directory")
	}
	if d.To, err = fullPath("download_to", a.To); err != nil {
		return err
	}
	if d.Attributes, err = a.build(sc); err != nil {
		return err
	}
	name(out, a.To)
	out.Download = d
	return nil
}

func (sc scope) formOf(form map[string]string) (url.Values, error) {
	out := url.Values{}
	for k, v := range form {
		text, err := sc.expand(v)
		if err != nil {
			return nil, err
		}
		out.Set(k, text)
	}
	return out, nil
}

func withQuery(sc scope, address string, query map[string]string) (string, error) {
	if len(query) == 0 {
		return address, nil
	}
	v, err := sc.formOf(query)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(address)
	if err != nil {
		return "", err
	}
	if u.RawQuery != "" {
		u.RawQuery += "&"
	}
	u.RawQuery += v.Encode()
	return u.String(), nil
}
