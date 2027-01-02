package lan

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

// Server answers on one address.
type Server struct {
	Addr        *net.TCPAddr
	listener    net.Listener
	plain, safe *http.Server
}

// Serve starts to answer and returns. It only answers over TLS, also to this
// computer: on the same port, who comes without it is sent to HTTPS. named gives the
// certificate of a name, when there is one, and can be nil.
func Serve(addr string, ca *CA, named func(*tls.ClientHelloInfo) *tls.Certificate, h http.Handler) (*Server, error) {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	certificate := func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		if named != nil {
			if c := named(hello); c != nil {
				return c, nil
			}
		}
		return ca.certificate(hello)
	}
	quiet := log.New(io.Discard, "", 0) // a phone that does not trust the certificate yet complains at every try
	s := &Server{
		Addr: l.Addr().(*net.TCPAddr), listener: l,
		plain: &http.Server{Handler: http.HandlerFunc(toSafe), MaxHeaderBytes: 64 << 10, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, ErrorLog: quiet},
		safe: &http.Server{
			Handler: patient(h), MaxHeaderBytes: 64 << 10, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, ErrorLog: quiet,
			TLSConfig: &tls.Config{MinVersion: tls.VersionTLS13, GetCertificate: certificate},
		},
	}
	plain, safe := newQueue(l.Addr()), newQueue(l.Addr())
	go split(l, plain, safe)
	go func() { _ = s.plain.Serve(plain) }()
	go func() { _ = s.safe.ServeTLS(safe, "", "") }()
	return s, nil
}

// Release frees the port at once. Who is connected goes on until Close.
func (s *Server) Release() { _ = s.listener.Close() }

// Close waits a little for the answers being given and ends the rest, like who
// is watching a run.
func (s *Server) Close() {
	s.Release()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for _, srv := range []*http.Server{s.plain, s.safe} {
		wg.Go(func() {
			if srv.Shutdown(ctx) != nil {
				_ = srv.Close()
			}
		})
	}
	wg.Wait()
}

// patient gives time for a request to arrive, and not forever. The answer can
// take as long as it needs, like the one that follows a run.
func patient(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil && r.Body != http.NoBody {
			until := http.NewResponseController(w).SetReadDeadline
			_ = until(time.Now().Add(bodyTime))
			r.Body = &body{ReadCloser: r.Body, more: func() { _ = until(time.Now().Add(bodyTime)) }, arrived: func() { _ = until(time.Time{}) }}
		}
		h.ServeHTTP(w, r)
	})
}

var bodyTime = 30 * time.Second

// body takes the limit away when all of it arrived.
type body struct {
	io.ReadCloser
	more    func()
	arrived func()
	since   int // since it got more time
}

const enough = 1 << 20

func (b *body) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	// A big file, like a backup, has more time while it keeps coming.
	if b.since += n; b.since >= enough {
		b.since = 0
		b.more()
	}
	if errors.Is(err, io.EOF) {
		b.arrived()
	}
	return n, err
}

func toSafe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "use https", http.StatusForbidden)
		return
	}
	http.Redirect(w, r, "https://"+r.Host+r.URL.RequestURI(), http.StatusTemporaryRedirect)
}

// split looks at the first byte of each connection: TLS always starts with 22.
func split(l net.Listener, plain, safe *queue) {
	defer plain.Close()
	defer safe.Close()
	for {
		c, err := l.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			// Like too many open files: it passes when somebody leaves.
			time.Sleep(100 * time.Millisecond)
			continue
		}
		go func() {
			r := bufio.NewReader(c)
			_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
			first, err := r.Peek(1)
			if err != nil {
				_ = c.Close()
				return
			}
			_ = c.SetReadDeadline(time.Time{})
			to := plain
			if first[0] == 22 {
				to = safe
			}
			to.put(peeked{c, r})
		}()
	}
}

type peeked struct {
	net.Conn
	r *bufio.Reader
}

func (p peeked) Read(b []byte) (int, error) { return p.r.Read(b) }

// queue is a net.Listener of connections that were accepted somewhere else.
type queue struct {
	addr  net.Addr
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
}

func newQueue(addr net.Addr) *queue {
	return &queue{addr: addr, conns: make(chan net.Conn), done: make(chan struct{})}
}

func (q *queue) put(c net.Conn) {
	select {
	case q.conns <- c:
	case <-q.done:
		_ = c.Close()
	}
}

func (q *queue) Accept() (net.Conn, error) {
	select {
	case c := <-q.conns:
		return c, nil
	case <-q.done:
		return nil, net.ErrClosed
	}
}

func (q *queue) Close() error   { q.once.Do(func() { close(q.done) }); return nil }
func (q *queue) Addr() net.Addr { return q.addr }
