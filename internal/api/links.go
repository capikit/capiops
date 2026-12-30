package api

import (
	"sync"
	"time"

	"github.com/capikit/capiops/internal/app"
)

// A link opens the browser already signed in (`cops ui`). Other users of the
// computer can see the address that a browser starts with, so what goes in it is
// good only once and for a short time.
type links struct {
	mu  sync.Mutex
	all map[string]link // by the hash of the token
}

type link struct {
	key  []byte // the hash of the key that it stands for
	ends time.Time
}

const linkTime = 5 * time.Minute

func (l *links) give(key []byte) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.clean()
	if l.all == nil {
		l.all = map[string]link{}
	}
	token := app.NewToken()
	l.all[string(app.Hash(token))] = link{key, time.Now().Add(linkTime)}
	return token
}

// take gives the key of a link, that is not good anymore, or nothing.
func (l *links) take(hash []byte) []byte {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.clean()
	x := l.all[string(hash)]
	delete(l.all, string(hash))
	return x.key
}

func (l *links) clean() {
	for hash, x := range l.all {
		if time.Now().After(x.ends) {
			delete(l.all, hash)
		}
	}
}
