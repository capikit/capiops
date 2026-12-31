package api

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// pace counts what each address does: some at once, and then one each second.
type pace struct {
	most int
	mu   sync.Mutex
	by   map[string]*rate.Limiter
}

func (p *pace) allow(r *http.Request) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	from := hostOf(r.RemoteAddr)
	if p.by == nil || len(p.by) > 10000 {
		p.by = map[string]*rate.Limiter{}
	}
	if p.by[from] == nil {
		p.by[from] = rate.NewLimiter(rate.Every(time.Second), p.most)
	}
	return p.by[from].Allow()
}

// mostWrong is how many wrong keys an address sends before it has to wait. It is
// a lot, because behind a proxy everybody has the same one.
var mostWrong = 60

var errManyWrong = Error{Message: "this key is not good, and too many like that came from this address: wait a little before another one", Code: "rate_limited"}

// given says whether a request came with a key, and not with a session or nothing.
func given(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ")
}

// wrongKey answers a key that is not good. Only these count, and a good one is
// never refused because of them.
func (s *server) wrongKey(w http.ResponseWriter, r *http.Request) {
	if !s.wrong.allow(r) {
		w.Header().Set("Retry-After", "1")
		reply(w, http.StatusTooManyRequests, errManyWrong)
		return
	}
	reply(w, http.StatusUnauthorized, errToken)
}
