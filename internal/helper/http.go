package helper

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/proto"

	// The certificates of the known authorities, for a host without any.
	_ "golang.org/x/crypto/x509roots/fallback"
)

// request needs nothing from the host, which can be one that has just been
// installed. Who calls closes the body.
func (s *session) request(h proto.HTTP) (*http.Response, error) {
	var body io.Reader
	if h.Send {
		body = strings.NewReader(h.Body)
	}
	req, err := http.NewRequestWithContext(s.ctx, h.Method, h.URL, body)
	if err != nil {
		return nil, plainURL(err)
	}
	req.Header.Set("User-Agent", "capiops")
	for _, line := range h.Headers {
		name, value, _ := strings.Cut(line, ": ")
		if strings.EqualFold(name, "Host") {
			req.Host = value
			continue
		}
		req.Header.Set(name, value)
	}
	client := &http.Client{
		Timeout: time.Duration(h.Seconds) * time.Second,
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: 20 * time.Second}).DialContext,
			TLSHandshakeTimeout:   20 * time.Second,
			ResponseHeaderTimeout: 2 * time.Minute,
			ForceAttemptHTTP2:     true,
			DisableKeepAlives:     true,
			DisableCompression:    true, // a file arrives as it is
			TLSClientConfig:       &tls.Config{InsecureSkipVerify: h.Insecure},
		},
		CheckRedirect: func(next *http.Request, before []*http.Request) error {
			// The others would send the same thing twice, or to somewhere else.
			if h.Method != "GET" && h.Method != "HEAD" {
				return http.ErrUseLastResponse
			}
			if len(before) >= 10 {
				return errors.New("it sends from one address to another without end")
			}
			// Any header can be a key, and it is only for the site it was written for.
			if from := before[0].URL; next.URL.Host != from.Host || from.Scheme == "https" && next.URL.Scheme != "https" {
				next.Header = http.Header{"User-Agent": {"capiops"}}
			}
			return nil
		},
	}
	res, err := client.Do(req)
	return res, plainURL(err)
}

// plainURL leaves out the address, that can have a key after the ?.
func plainURL(err error) error {
	var in *url.Error
	if errors.As(err, &in) {
		if in.Timeout() && !errors.Is(err, context.Canceled) {
			return errors.New("no answer in time")
		}
		return in.Err
	}
	return err
}

func right(h proto.HTTP, status int) bool {
	if len(h.Expect) > 0 {
		return slices.Contains(h.Expect, status)
	}
	return status >= 200 && status < 300
}

func wrong(status int) error { return fmt.Errorf("the answer was %d", status) }

// maxAnswer is for an answer that is not a file.
const maxAnswer = maxSaved

// http is the module http, without a file.
func (s *session) http(st proto.Step) (detail, output string, err error) {
	res, err := s.request(*st.HTTP)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
	if err != nil {
		return "", "", plainURL(err)
	}
	text := strings.TrimRight(string(answer), "\n")
	switch {
	case !right(*st.HTTP, res.StatusCode):
		return "", shown(text), wrong(res.StatusCode)
	case len(answer) > maxAnswer:
		return "", "", fmt.Errorf("the answer has more than %d MB: use `download_to` for a file", maxAnswer>>20)
	}
	detail = strconv.Itoa(res.StatusCode)
	if st.Save != "" {
		kept, err := s.keep(st, text)
		return detail + ", " + kept, "", err
	}
	return detail, shown(text), nil
}

func shown(text string) string {
	if len(text) > maxOutput {
		text = text[:maxOutput] + "\n[end cut]"
	}
	return strings.ToValidUTF8(text, "?")
}
