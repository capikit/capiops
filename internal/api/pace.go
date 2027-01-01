package api

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/capikit/capiops/internal/app"
	"golang.org/x/time/rate"
)

// pace counts what each one does: some at once, and then one each so much time.
type pace struct {
	most int
	each time.Duration
	mu   sync.Mutex
	by   map[string]*rate.Limiter
	rest *rate.Limiter // of all who do not fit in by
}

// mostPaces is how many are counted apart. Who had time to rest is forgotten, and
// nobody is while they still have to wait.
var mostPaces = 10000

func (p *pace) allow(r *http.Request) bool { return p.take(fromOf(r)) }

func (p *pace) take(who string) bool {
	who = who[:min(len(who), 200)] // somebody typed it, and it is kept
	p.mu.Lock()
	defer p.mu.Unlock()
	if one := p.by[who]; one != nil {
		return one.Allow()
	}
	if len(p.by) >= mostPaces {
		if p.rest != nil && !p.rest.Allow() {
			return false // without looking at all of them each time
		}
		for name, one := range p.by {
			if one.Tokens() >= float64(p.most) {
				delete(p.by, name)
			}
		}
		if p.rest == nil {
			p.rest = rate.NewLimiter(rate.Every(p.each), p.most)
		}
		if len(p.by) >= mostPaces {
			return p.rest.Allow()
		}
	}
	if p.by == nil {
		p.by = map[string]*rate.Limiter{}
	}
	p.by[who] = rate.NewLimiter(rate.Every(p.each), p.most)
	return p.by[who].Allow()
}

// fromOf is the address of who asks. One person has a whole /64 of IPv6, so that
// is one.
func fromOf(r *http.Request) string {
	from := hostOf(r.RemoteAddr)
	if ip := net.ParseIP(from); ip != nil && ip.To4() == nil {
		return ip.Mask(net.CIDRMask(64, 128)).String()
	}
	return from
}

// mostWrong is how many wrong keys an address sends before it has to wait. It is
// a lot, because behind a proxy everybody has the same one.
var mostWrong = 60

var errManyWrong = app.Error{Message: "this key is not good, and too many like that came from this address: wait a little before another one", Code: "rate_limited"}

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
