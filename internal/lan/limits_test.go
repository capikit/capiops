package lan

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// tired is a listener that fails some times before it works again.
type tired struct {
	net.Listener
	fails atomic.Int32
}

func (l *tired) Accept() (net.Conn, error) {
	if l.fails.Add(-1) >= 0 {
		return nil, &net.OpError{Op: "accept", Err: syscall.EMFILE}
	}
	return l.Listener.Accept()
}

func TestTooManyOpenFilesPasses(t *testing.T) {
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l := &tired{Listener: inner}
	l.fails.Store(2)
	plain, safe := newQueue(l.Addr()), newQueue(l.Addr())
	ended := make(chan struct{})
	go func() { split(l, plain, safe); close(ended) }()
	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = io.WriteString(c, "G")
	got := make(chan error, 1)
	go func() { _, err := plain.Accept(); got <- err }()
	select {
	case err := <-got:
		if err != nil {
			t.Error("it stopped answering:", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("nothing arrived")
	}
	_ = l.Close()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Error("it did not end")
	}
}

func TestBodyHasATime(t *testing.T) {
	defer func(d time.Duration) { bodyTime = d }(bodyTime)
	bodyTime = 200 * time.Millisecond
	ca, err := OpenCA(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	read := make(chan error, 1)
	s, err := Serve("127.0.0.1:0", ca, nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		if r.URL.Path == "/slow" {
			read <- err
			return
		}
		select { // the answer may take longer than the limit
		case <-r.Context().Done():
			read <- errors.New("the request was cancelled")
		case <-time.After(3 * bodyTime):
			read <- err
		}
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	pool := x509.NewCertPool()
	pool.AddCert(ca.Cert)
	known := &tls.Config{RootCAs: pool}
	c, err := tls.Dial("tcp", s.Addr.String(), known)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = io.WriteString(c, "POST /slow HTTP/1.1\r\nHost: x\r\nContent-Length: 10\r\n\r\na")
	select {
	case err := <-read:
		if err == nil {
			t.Error("half of a body was taken as all of it")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("it waits forever")
	}
	res, err := (&http.Client{Transport: &http.Transport{TLSClientConfig: known}}).Post("https://"+s.Addr.String()+"/", "text/plain", strings.NewReader("0123456789"))
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if err := <-read; err != nil {
		t.Error(err)
	}
}
