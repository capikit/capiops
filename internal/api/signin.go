package api

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// How a browser comes in. In a server: with a name and a password, that each one
// chooses with a code. In the computer of a person: with the link of `cops ui`.

// SetupState is what the first screen needs to know, before anybody signs in.
type SetupState struct {
	// Central is a server. Without it, there are no passwords here.
	Central bool `json:"central"`
	// Needed is while nobody registered as the administrator.
	Needed bool `json:"needed"`
	// Secure is false when a password would come to capiops without encryption.
	Secure bool `json:"secure"`
}

// Setup registers the administrator.
type Setup struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

// SignIn is changed for a cookie that the scripts of a page cannot read.
type SignIn struct {
	Name     string `json:"name,omitempty"`
	Password string `json:"password,omitempty"`
	Token    string `json:"token,omitempty"`
}

// Accept is for who was invited.
type Accept struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	Password string `json:"password"`
}

// NewPassword changes the one of who asks.
type NewPassword struct {
	Current  string `json:"current"`
	Password string `json:"password"`
}

// Code is what an admin gives to who was invited.
type Code struct {
	Code    string    `json:"code"`
	Expires time.Time `json:"expires"`
}

// sessionKey is the hash of the session of a browser, in a server.
type sessionKey struct{}

var (
	errPage     = Error{Message: "missing the X-Requested-With header", Code: "csrf", Status: http.StatusForbidden}
	errSite     = Error{Message: "this did not come from a page of this capiops", Code: "csrf", Status: http.StatusForbidden}
	errInsecure = Error{Message: "a password only goes through an encrypted connection: open this page with https://", Code: "insecure", Status: http.StatusForbidden}
	errCentral  = Error{Message: "in a server, people sign in with a name and a password", Code: "central", Status: http.StatusConflict}
	errTooMany  = Error{Message: "too many tries: wait a minute before another one", Code: "rate_limited", Status: http.StatusTooManyRequests}
	errBrowser  = Error{Message: "a password only changes in the web interface, by who is signed in there", Code: "forbidden", Status: http.StatusForbidden}
)

// private says that what comes in this connection was not read on the way: it is
// encrypted, or never leaves this computer.
func private(r *http.Request) bool {
	ip := net.ParseIP(hostOf(r.RemoteAddr))
	return r.TLS != nil || ip != nil && ip.IsLoopback()
}

// forPassword is asked before a password or a code is read.
//
// The connection to capiops has to be private, and so has the one of the browser,
// which can be with a proxy that is in front. What a proxy says about that is not
// used, because anybody could say it too. The browser itself says the address of
// its page in Origin, and a page cannot change that.
func forPassword(r *http.Request) error {
	if !fromPage(r) {
		return &errPage
	}
	from, err := url.Parse(r.Header.Get("Origin"))
	if err != nil || from.Host == "" {
		return &errSite
	}
	// A proxy can change the Host, and then only the browser knows.
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" || site == "" && !strings.EqualFold(from.Host, r.Host) {
		return &errSite
	}
	if !private(r) || from.Scheme != "https" && !ofThisComputer(from.Hostname()) {
		return &errInsecure
	}
	return nil
}

func ofThisComputer(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

// signs is how much each one can try to come in.
type signs struct {
	address *pace // whatever they try
	pair    *pace // one name, from one address
	name    *pace // one name, from anywhere
	known   *pace // one name, from a browser where that person signed in before
	refused *pace // what the audit says of one name
	all     *pace // and of all
}

func newSigns() signs {
	return signs{
		address: &pace{most: 20, each: time.Second},
		pair:    &pace{most: 10, each: 10 * time.Second},
		name:    &pace{most: 20, each: 3 * time.Second},
		known:   &pace{most: 10, each: 3 * time.Second},
		refused: &pace{most: 5, each: time.Minute},
		all:     &pace{most: 50, each: 30 * time.Second},
	}
}

// allow says whether somebody can try the password of a name. Who tries many, even
// from many addresses, does not close the door for the person: the browser where
// they signed in before has a limit of its own.
func (s *signs) allow(r *http.Request, name string, known bool) bool {
	if known {
		return s.known.take(name)
	}
	from := fromOf(r)
	return s.address.take(from) && s.pair.take(from+" "+name) && s.name.take(name)
}

// knownCookie proves that a browser signed in as somebody. It opens nothing, and
// is not good anymore after a change of password.
func knownCookie(r *http.Request) string {
	return strings.Replace(cookieName(r), "session", "known", 1)
}

const knownTime = 365 * 24 * time.Hour

func (s *server) knownValue(r *http.Request, name string) string {
	_, hash, err := s.home.Store.UserPassword(r.Context(), name)
	if err != nil || hash == "" {
		return ""
	}
	// The hash has a random salt that nobody sees, so this says nothing about the
	// password.
	mac := hmac.New(sha256.New, []byte(hash))
	mac.Write([]byte("known browser of " + name))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *server) isKnown(r *http.Request, name string) bool {
	c, err := r.Cookie(knownCookie(r))
	want := s.knownValue(r, name)
	return err == nil && want != "" && subtle.ConstantTimeCompare([]byte(c.Value), []byte(want)) == 1
}

// enter opens the session of who has this password.
func (s *server) enter(w http.ResponseWriter, r *http.Request, name, password string) error {
	session, until, err := s.home.SignIn(r.Context(), name, password)
	if err != nil {
		return err
	}
	c, err := s.home.WhoIn(r.Context(), app.Hash(session))
	if err != nil {
		return err
	}
	s.leave(r)
	cookie := cookieOf(r, session)
	cookie.Expires = until
	http.SetCookie(w, cookie)
	known := cookieOf(r, s.knownValue(r, name))
	known.Name, known.Path, known.Expires = knownCookie(r), root+"/auth", time.Now().Add(knownTime)
	http.SetCookie(w, known)
	reply(w, http.StatusOK, me(c, s.central))
	return nil
}

// leave ends the session that a browser has: it has only one here.
func (s *server) leave(r *http.Request) {
	if old, err := r.Cookie(cookieName(r)); err == nil {
		_ = s.home.Store.DeleteSession(r.Context(), app.Hash(old.Value))
	}
}

// refused writes in the audit that somebody could not come in, sometimes: who
// tries a lot does not fill it.
func (s *server) refused(r *http.Request, action, name string) {
	if s.signs.refused.take(name) && s.signs.all.take("") {
		if err := s.home.Refused(r.Context(), action, name); err != nil {
			s.log.Error("could not write in the audit", "error", err)
		}
	}
}

// slowly makes all the wrong codes take the same time, so that it does not tell
// which users exist.
func slowly(start time.Time) { time.Sleep(time.Until(start.Add(leastWrong))) }

var leastWrong = 300 * time.Millisecond

// open is a route for who did not come in yet.
func (s *server) open(do func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(app.Asking(r.Context(), app.Asker{Address: hostOf(r.RemoteAddr)}))
		if err := do(w, r); err != nil {
			e := errorOf(err)
			if e.Status == http.StatusInternalServerError {
				// Nobody came in, so the reason is only for the log.
				s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
				e.Message = "something went wrong: who runs capiops can see what in its log"
			}
			if e.Status == http.StatusTooManyRequests {
				w.Header().Set("Retry-After", "10")
			}
			reply(w, e.Status, e)
		}
	}
}

func (s *server) setup(w http.ResponseWriter, r *http.Request) error {
	out := SetupState{Central: s.central, Secure: private(r)}
	if s.central {
		var err error
		if out.Needed, err = s.home.NeedsOwner(r.Context()); err != nil {
			return err
		}
	}
	reply(w, http.StatusOK, out)
	return nil
}

func (s *server) registerOwner(w http.ResponseWriter, r *http.Request) error {
	var in Setup
	if !s.central {
		return &errNotCentral
	}
	if err := forPassword(r); err != nil {
		return err
	}
	if needs, err := s.home.NeedsOwner(r.Context()); err != nil || !needs {
		return errors.Join(err, store.ErrOwner)
	}
	if !s.signs.address.take(fromOf(r)) {
		return &errTooMany
	}
	if err := read(r, &in); err != nil {
		return err
	}
	name := app.TypedName(in.Name)
	err := s.home.Register(r.Context(), name, in.Code, in.Password)
	if errors.Is(err, app.ErrCode) {
		s.refused(r, "owner register failed", "")
	}
	if err != nil {
		return err
	}
	return s.enter(w, r, name, in.Password)
}

func (s *server) accept(w http.ResponseWriter, r *http.Request) error {
	var in Accept
	if !s.central {
		return &errNotCentral
	}
	if err := forPassword(r); err != nil {
		return err
	}
	if !s.signs.address.take(fromOf(r)) {
		return &errTooMany
	}
	if err := read(r, &in); err != nil {
		return err
	}
	name, start := app.TypedName(in.Name), time.Now()
	err := s.home.Accept(r.Context(), name, in.Code, in.Password)
	if errors.Is(err, app.ErrCode) {
		s.refused(r, "invitation failed", name)
		slowly(start)
	}
	if err != nil {
		return err
	}
	return s.enter(w, r, name, in.Password)
}

// signIn is /auth/login. own is the hash of the token of a person's own computer.
func (s *server) signIn(own []byte) func(w http.ResponseWriter, r *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		if !s.central {
			return s.signInHere(w, r, own)
		}
		if err := forPassword(r); err != nil {
			return err
		}
		var in SignIn
		if err := read(r, &in); err != nil {
			return err
		}
		if in.Token != "" {
			return &errCentral
		}
		name := app.TypedName(in.Name)
		if !s.signs.allow(r, name, s.isKnown(r, name)) {
			return &errTooMany
		}
		err := s.enter(w, r, name, in.Password)
		if errors.Is(err, app.ErrSignIn) {
			s.refused(r, "sign in failed", name)
		}
		return err
	}
}

// signInHere takes the token of the link of `cops ui`, or the one of its terminal.
func (s *server) signInHere(w http.ResponseWriter, r *http.Request, own []byte) error {
	var in SignIn
	if !fromPage(r) {
		return &errPage
	}
	if err := read(r, &in); err != nil {
		return err
	}
	key := app.Hash(strings.TrimSpace(in.Token))
	if real := s.links.take(key); real != nil {
		key = real
	}
	if !bytes.Equal(key, own) {
		s.wrongKey(w, r)
		return nil
	}
	s.leave(r)
	session, err := s.home.OpenSession(r.Context(), key)
	if err != nil {
		return err
	}
	http.SetCookie(w, cookieOf(r, session)) // it ends with the browser
	reply(w, http.StatusOK, me(app.Owner, false))
	return nil
}

func (s *server) signOut(w http.ResponseWriter, r *http.Request) error {
	if !fromPage(r) {
		return &errPage
	}
	if old, err := r.Cookie(cookieName(r)); err == nil {
		if err := s.home.Store.DeleteSession(r.Context(), app.Hash(old.Value)); err != nil {
			return err
		}
	}
	gone := cookieOf(r, "")
	gone.MaxAge = -1
	http.SetCookie(w, gone)
	reply(w, http.StatusOK, nil)
	return nil
}

// changePassword is only for a browser: a key, also the one of a terminal or of an
// agent, could take the place of its person with this.
func (s *server) changePassword(w http.ResponseWriter, r *http.Request) {
	name := caller(r).Name
	err := func() error {
		session, _ := r.Context().Value(sessionKey{}).([]byte)
		if session == nil || name == "" {
			return &errBrowser
		}
		if err := forPassword(r); err != nil {
			return err
		}
		if !s.signs.known.take("change " + name) {
			return &errTooMany
		}
		var in NewPassword
		if err := read(r, &in); err != nil {
			return err
		}
		return s.home.ChangeOwnPassword(r.Context(), name, session, in.Current, in.Password)
	}()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	known := cookieOf(r, s.knownValue(r, name))
	known.Name, known.Path, known.Expires = knownCookie(r), root+"/auth", time.Now().Add(knownTime)
	http.SetCookie(w, known)
	reply(w, http.StatusOK, nil)
}
