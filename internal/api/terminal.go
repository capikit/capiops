package api

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// A terminal comes in through the browser (`cops login`), as in capibox and
// capiflow: it asks for a code, a person who is signed in compares the code and
// allows it, and the terminal takes a new key with a secret that only it has.
// The page never sees the key.

const (
	terminalTime = 10 * time.Minute
	// Who asks has no key yet, so there is a limit of how many wait.
	terminalMost = 50
	terminalEach = 5 // from the same address
)

// TerminalName is of the computer where the terminal is.
type TerminalName struct {
	Name string `json:"name"`
}

// TerminalStart is what the terminal needs to go on.
type TerminalStart struct {
	Code     string `json:"code"`
	Secret   string `json:"secret"`
	Path     string `json:"path"`       // of the page where a person answers
	Expires  int    `json:"expires_in"` // seconds
	Interval int    `json:"interval"`   // seconds between questions
}

// TerminalPoll asks if somebody has answered.
type TerminalPoll struct {
	Code   string `json:"code"`
	Secret string `json:"secret"`
}

const (
	Pending  = "pending"
	Approved = "approved"
	Denied   = "denied"
)

type TerminalState struct {
	Status string `json:"status"`
	Token  string `json:"token,omitempty"`
}

// TerminalRequest is what the person sees before answering.
type TerminalRequest struct {
	Code    string    `json:"code"`
	Name    string    `json:"name"`
	Address string    `json:"address"`
	Expires time.Time `json:"expires"`
}

type TerminalAnswer struct {
	Approve bool `json:"approve"`
}

var (
	errNoRequest = store.ErrNotFound
	errManyAsk   = Error{Message: "too many terminals are waiting for an answer: try again in some minutes", Code: "rate_limited"}
)

type terminal struct {
	secret, name, address string
	ends                  time.Time
	state                 TerminalState
}

type terminals struct {
	mu  sync.Mutex
	all map[string]*terminal // by code
}

// clean is always called with the lock.
func (t *terminals) clean() {
	for code, x := range t.all {
		if time.Now().After(x.ends) {
			delete(t.all, code)
		}
	}
}

func (t *terminals) ask(name, address string) (TerminalStart, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.clean()
	same := 0
	for _, x := range t.all {
		if x.address == address {
			same++
		}
	}
	if len(t.all) >= terminalMost || same >= terminalEach {
		return TerminalStart{}, false
	}
	if t.all == nil {
		t.all = map[string]*terminal{}
	}
	// 26 letters and digits that do not look alike: 40 bits.
	code := rand.Text()[:8]
	code = code[:4] + "-" + code[4:]
	x := &terminal{secret: rand.Text(), name: printable(name), address: address, ends: time.Now().Add(terminalTime), state: TerminalState{Status: Pending}}
	t.all[code] = x
	return TerminalStart{Code: code, Secret: x.secret, Path: "/cli-login?code=" + url.QueryEscape(code), Expires: int(terminalTime.Seconds()), Interval: 2}, true
}

// poll gives the key once.
func (t *terminals) poll(code, secret string) (TerminalState, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.clean()
	x := t.all[code]
	if x == nil || subtle.ConstantTimeCompare([]byte(x.secret), []byte(secret)) != 1 {
		return TerminalState{}, errNoRequest
	}
	if x.state.Status != Pending {
		delete(t.all, code)
	}
	return x.state, nil
}

// answer finds one that waits, and calls do while nobody else can answer it.
func (t *terminals) answer(code string, do func(x *terminal) error) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.clean()
	x := t.all[strings.ToUpper(strings.TrimSpace(code))]
	if x == nil || x.state.Status != Pending {
		return errNoRequest
	}
	return do(x)
}

// printable is a short name, without anything that could play with the screen.
func printable(name string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, name))
	if r := []rune(name); len(r) > 60 {
		name = string(r[:60])
	}
	if name == "" {
		return "a terminal"
	}
	return name
}

// terminalsOpen are the two routes for who has no key yet.
func (s *server) terminalsOpen() (ask, poll http.HandlerFunc) {
	ask = func(w http.ResponseWriter, r *http.Request) {
		var in TerminalName
		if err := read(r, &in); err != nil {
			s.fail(w, r, err)
			return
		}
		if !s.central {
			reply(w, http.StatusConflict, errNotCentral)
			return
		}
		out, ok := s.terminals.ask(in.Name, hostOf(r.RemoteAddr))
		if !ok {
			reply(w, http.StatusTooManyRequests, errManyAsk)
			return
		}
		reply(w, http.StatusOK, out)
	}
	poll = func(w http.ResponseWriter, r *http.Request) {
		var in TerminalPoll
		if err := read(r, &in); err != nil {
			s.fail(w, r, err)
			return
		}
		out, err := s.terminals.poll(in.Code, in.Secret)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		reply(w, http.StatusOK, out)
	}
	return ask, poll
}

// terminalsInside are the ones for the person who answers.
func (s *server) terminalsInside() {
	s.on("GET /cli-auth/{code}", func(r *http.Request) (any, error) {
		var out TerminalRequest
		code := param(r, "code")
		return &out, s.terminals.answer(code, func(x *terminal) error {
			out = TerminalRequest{Code: strings.ToUpper(strings.TrimSpace(code)), Name: x.name, Address: x.address, Expires: x.ends}
			return nil
		})
	})
	s.on("POST /cli-auth/{code}", func(r *http.Request) (any, error) {
		var in TerminalAnswer
		if err := read(r, &in); err != nil {
			return nil, err
		}
		out := TerminalState{Status: Denied}
		err := s.terminals.answer(param(r, "code"), func(x *terminal) error {
			if in.Approve {
				token, err := s.home.AddTerminalKey(r.Context(), caller(r), x.name)
				if err != nil {
					return err
				}
				x.state.Token, out.Status = token, Approved
				s.log.Info("a terminal came in", "by", nameOf(caller(r)), "terminal", x.name, "address", x.address)
			}
			x.state.Status = out.Status
			return nil
		})
		if errors.Is(err, errNoRequest) {
			return nil, err
		}
		return out, err
	})
}

func nameOf(w app.Who) string {
	if w.Owner {
		return "owner"
	}
	return w.Name
}
