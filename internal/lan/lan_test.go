package lan

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// ownAddress is one of this computer that is not 127.0.0.1.
func ownAddress(t *testing.T) string {
	t.Helper()
	all, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range all {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			return n.IP.String()
		}
	}
	t.Skip("no private address here")
	return ""
}

func TestServe(t *testing.T) {
	dir := t.TempDir()
	ca, err := OpenCA(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(dir, caFile)); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("%v %v", info, err)
	}
	again, err := OpenCA(dir)
	if err != nil || !again.Cert.Equal(ca.Cert) {
		t.Errorf("the phone would have to trust it again: %v", err)
	}
	s, err := Serve("0.0.0.0:0", ca, nil, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "oi") }))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, port, _ := net.SplitHostPort(s.Addr.String())
	pool := x509.NewCertPool()
	pool.AddCert(ca.Cert)
	c := &http.Client{
		Transport:     &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}, ForceAttemptHTTP2: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	get := func(url string) (int, string, string) {
		r, err := c.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return r.StatusCode, string(b), r.Header.Get("Location")
	}
	ip := ownAddress(t)
	if code, body, to := get("http://127.0.0.1:" + port); code != 307 || body == "oi" || to != "https://127.0.0.1:"+port+"/" {
		t.Errorf("plain, from this computer: %d %s %s", code, body, to)
	}
	for _, host := range []string{"127.0.0.1", "localhost"} {
		if code, body, _ := get("https://" + host + ":" + port); code != 200 || body != "oi" {
			t.Errorf("this computer: %d %s", code, body)
		}
	}
	if code, body, _ := get("https://" + ip + ":" + port); code != 200 || body != "oi" {
		t.Errorf("https: %d %s", code, body)
	}
	if code, body, to := get("http://" + ip + ":" + port + "/x?y=1"); code != 307 || body == "oi" || to != "https://"+ip+":"+port+"/x?y=1" {
		t.Errorf("plain from the network: %d %q %s", code, body, to)
	}
	if r, err := c.Post("http://"+ip+":"+port, "", nil); err != nil || r.StatusCode != http.StatusForbidden {
		t.Errorf("%v %v", r, err)
	}
	if _, err := http.Get("https://" + ip + ":" + port); err == nil {
		t.Error("who does not know the certificate should refuse it")
	}
}

// The certificate that people install cannot be used against them.
func TestCAIsOnlyForPrivateAddresses(t *testing.T) {
	ca, err := OpenCA(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca.Cert)
	for _, site := range []string{"8.8.8.8", "banco.com.br"} {
		key, tm := ca.key, template(site)
		tm.NotAfter = ca.Cert.NotAfter
		if ip := net.ParseIP(site); ip != nil {
			tm.IPAddresses = []net.IP{ip}
		} else {
			tm.DNSNames = []string{site}
		}
		der, err := x509.CreateCertificate(nil, tm, ca.Cert, key.Public(), key)
		if err != nil {
			t.Fatal(err)
		}
		leaf, _ := x509.ParseCertificate(der)
		if _, err := leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: site}); err == nil {
			t.Errorf("%s was accepted", site)
		}
	}
}
