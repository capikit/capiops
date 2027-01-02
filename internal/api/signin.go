package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// How a browser comes in: with a name and a password, that each one chooses with a
// code.

// SetupState is what the first screen needs to know, before anybody signs in.
type SetupState struct {
	// Needed is while nobody registered as the administrator.
	Needed bool `json:"needed"`
	// Secure is false when a password would come to capiops without encryption.
	Secure bool `json:"secure"`
	// Passkeys is when somebody has one, so the page offers it.
	Passkeys bool `json:"passkeys"`
	// Company is what the button for the login of a company says, and empty without
	// one. Directory is when the name and the password can be the ones of a company.
	Company   string `json:"company,omitempty"`
	Directory bool   `json:"directory"`
}

// Setup registers the administrator.
type Setup struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// SignIn is changed for a cookie that the scripts of a page cannot read.
type SignIn struct {
	Name     string `json:"name"`
	Password string `json:"password"`
	// Code is of the second step, for who has one.
	Code string `json:"code"`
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

// SecondCode is the first one of an app in the phone.
type SecondCode struct {
	Code string `json:"code"`
}

// Away is where the browser goes, to sign in with the company.
type Away struct {
	URL string `json:"url"`
}

// Back is what the browser brings from there.
type Back struct {
	State string `json:"state"`
	Code  string `json:"code"`
}

// PasskeyAnswer is what the device of somebody said, as the browser gives it.
type PasskeyAnswer struct {
	Answer json.RawMessage `json:"answer"`
}

// NewPasskey is the same, for one that was made now.
type NewPasskey struct {
	Name   string          `json:"name"`
	Answer json.RawMessage `json:"answer"`
}

// sessionKey is the hash of the session of a browser.
type sessionKey struct{}

var (
	errPage     = app.Error{Message: "missing the X-Requested-With header", Code: "csrf"}
	errSite     = app.Error{Message: "this did not come from a page of this capiops", Code: "csrf"}
	errInsecure = app.Error{Message: "a password only goes through an encrypted connection: open this page with https://", Code: "insecure"}
	errTooMany  = app.Error{Message: "too many tries: wait a minute before another one", Code: "rate_limited"}
	errBrowser  = app.Error{Message: "how you sign in only changes in the web interface, by who is signed in there", Code: "forbidden"}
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
	origin := r.Header.Get("Origin")
	if len(origin) > 300 { // some of it is kept for some minutes
		return &errSite
	}
	from, err := url.Parse(origin)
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
	begin   *pace // a passkey or the company, where there is nothing to guess
	pair    *pace // one name, from one address
	name    *pace // one name, from anywhere
	known   *pace // one name, from a browser where that person signed in before
	refused *pace // what the audit says of one name
	all     *pace // and of all
}

func newSigns() signs {
	return signs{
		address: &pace{most: 20, each: time.Second},
		begin:   &pace{most: 100, each: 200 * time.Millisecond},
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
	return s.home.KnownBrowser(r.Context(), name)
}

func (s *server) isKnown(r *http.Request, name string) bool {
	c, err := r.Cookie(knownCookie(r))
	want := s.knownValue(r, name)
	return err == nil && want != "" && subtle.ConstantTimeCompare([]byte(c.Value), []byte(want)) == 1
}

// enter opens the session of who has this password.
func (s *server) enter(w http.ResponseWriter, r *http.Request, name, password, code string) error {
	who, session, until, err := s.home.SignIn(r.Context(), name, password, code)
	if err != nil {
		return err
	}
	return s.entered(w, r, who, session, until)
}

// entered gives the browser its session, and says who it is now.
func (s *server) entered(w http.ResponseWriter, r *http.Request, name, session string, until time.Time) error {
	c, err := s.home.WhoIn(r.Context(), app.Hash(session))
	if err != nil {
		return err
	}
	s.leave(r)
	cookie := cookieOf(r, session)
	cookie.Expires = until
	http.SetCookie(w, cookie)
	s.know(w, r, name)
	mine, err := s.home.For(app.By{Who: c}).Me(r.Context())
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, mine)
	return nil
}

// know leaves in the browser that this person signed in there.
func (s *server) know(w http.ResponseWriter, r *http.Request, name string) {
	value := s.knownValue(r, name)
	if value == "" {
		return
	}
	known := cookieOf(r, value)
	known.Name, known.Path, known.Expires = knownCookie(r), root+"/auth", time.Now().Add(knownTime)
	http.SetCookie(w, known)
}

// leave ends the session that a browser has: it has only one here.
func (s *server) leave(r *http.Request) {
	if old, err := r.Cookie(cookieName(r)); err == nil {
		_ = s.home.EndSession(r.Context(), app.Hash(old.Value))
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
			e := *app.ErrorOf(err)
			if statusOf(e.Code) == http.StatusInternalServerError {
				// Nobody came in, so the reason is only for the log.
				s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
				e.Message = "something went wrong: who runs capiops can see what in its log"
			}
			if statusOf(e.Code) == http.StatusTooManyRequests {
				w.Header().Set("Retry-After", "10")
			}
			reply(w, statusOf(e.Code), e)
		}
	}
}

func (s *server) setup(w http.ResponseWriter, r *http.Request) error {
	needed, err := s.home.NeedsOwner(r.Context())
	if err != nil {
		return err
	}
	passkeys, err := s.home.HasPasskeys(r.Context())
	if err != nil {
		return err
	}
	out := SetupState{Needed: needed, Secure: private(r), Passkeys: passkeys}
	c, err := s.home.Company(r.Context())
	if err != nil {
		return err
	}
	if c.OIDC != nil {
		out.Company = c.OIDC.Title
	}
	out.Directory = c.LDAP != nil
	reply(w, http.StatusOK, out)
	return nil
}

func (s *server) registerOwner(w http.ResponseWriter, r *http.Request) error {
	var in Setup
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
	err := s.home.Register(r.Context(), store.User{Name: name, FullName: in.FullName, Email: in.Email}, in.Code, in.Password)
	if errors.Is(err, app.ErrCode) {
		s.refused(r, "owner register failed", "")
	}
	if err != nil {
		return err
	}
	return s.enter(w, r, name, in.Password, "")
}

func (s *server) accept(w http.ResponseWriter, r *http.Request) error {
	var in Accept
	if err := forPassword(r); err != nil {
		return err
	}
	if !s.signs.address.take(fromOf(r)) {
		return &errTooMany
	}
	if err := read(r, &in); err != nil {
		return err
	}
	start := time.Now()
	name, err := s.home.Username(r.Context(), in.Name)
	if err != nil {
		return err
	}
	err = s.home.Accept(r.Context(), name, in.Code, in.Password)
	if errors.Is(err, app.ErrCode) {
		s.refused(r, "invitation failed", name)
		slowly(start)
	}
	if err != nil {
		return err
	}
	return s.enter(w, r, name, in.Password, "")
}

func (s *server) signIn(w http.ResponseWriter, r *http.Request) error {
	var in SignIn
	if err := forPassword(r); err != nil {
		return err
	}
	if err := read(r, &in); err != nil {
		return err
	}
	// The limits are of the person, whatever they type to say who they are.
	name, err := s.home.Username(r.Context(), in.Name)
	if err != nil {
		return err
	}
	known := s.isKnown(r, name)
	if !s.signs.allow(r, name, known) {
		return &errTooMany
	}
	r = r.WithContext(app.Asking(r.Context(), app.Asker{Address: hostOf(r.RemoteAddr), Known: known}))
	err = s.enter(w, r, app.TypedName(in.Name), in.Password, in.Code)
	if errors.Is(err, app.ErrSignIn) || errors.Is(err, app.ErrSecondWrong) {
		s.refused(r, "sign in failed", name)
	}
	return err
}

func (s *server) signOut(w http.ResponseWriter, r *http.Request) error {
	if !fromPage(r) {
		return &errPage
	}
	if old, err := r.Cookie(cookieName(r)); err == nil {
		if err := s.home.EndSession(r.Context(), app.Hash(old.Value)); err != nil {
			return err
		}
	}
	gone := cookieOf(r, "")
	gone.MaxAge = -1
	http.SetCookie(w, gone)
	reply(w, http.StatusOK, nil)
	return nil
}

// mine is for what somebody changes in how they come in themselves. It is only for
// a browser: a key, also the one of a terminal or of an agent, could take the place
// of its person with this.
func (s *server) mine(do func(r *http.Request, name string, session []byte) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := caller(r).Name
		session, _ := r.Context().Value(sessionKey{}).([]byte)
		out, err := any(nil), error(&errBrowser)
		if session != nil && name != "" {
			if err = forPassword(r); err == nil {
				out, err = do(r, name, session)
			}
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		s.know(w, r, name)
		reply(w, http.StatusOK, out)
	}
}

// proving is for the ones of mine that ask for the password again.
func proving[T any](s *server, do func(r *http.Request, name string, session []byte, in T) (any, error)) http.HandlerFunc {
	return s.mine(func(r *http.Request, name string, session []byte) (any, error) {
		if !s.signs.known.take("change " + name) {
			return nil, &errTooMany
		}
		var in T
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return do(r, name, session, in)
	})
}

// signInside are the routes of who is in, about how they come in.
func (s *server) signInside() {
	s.handle("PUT /auth/password", proving(s, func(r *http.Request, name string, session []byte, in NewPassword) (any, error) {
		return nil, s.home.ChangeOwnPassword(r.Context(), name, session, in.Current, in.Password)
	}))
	s.handle("GET /auth/passkeys", func(w http.ResponseWriter, r *http.Request) {
		all, err := s.home.Passkeys(r.Context(), caller(r).Name)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		reply(w, http.StatusOK, all)
	})
	s.handle("POST /auth/passkeys/begin", proving(s, func(r *http.Request, name string, session []byte, in Password) (any, error) {
		return s.home.BeginPasskey(r.Context(), name, session, in.Password, r.Header.Get("Origin"))
	}))
	s.handle("POST /auth/passkeys", s.mine(func(r *http.Request, name string, session []byte) (any, error) {
		var in NewPasskey
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, s.home.AddPasskey(r.Context(), name, session, in.Name, r.Header.Get("Origin"), in.Answer)
	}))
	s.handle("DELETE /auth/passkeys/{id}", s.mine(func(r *http.Request, name string, _ []byte) (any, error) {
		return nil, s.home.DeletePasskey(r.Context(), name, param(r, "id"))
	}))
}

// ReserveCodes are shown only once.
type ReserveCodes struct {
	Codes []string `json:"codes"`
}

func (s *server) secondInside() {
	s.handle("GET /auth/second-step", func(w http.ResponseWriter, r *http.Request) {
		x, err := s.home.SecondStep(r.Context(), caller(r).Name)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		reply(w, http.StatusOK, x)
	})
	s.handle("POST /auth/second-step/begin", proving(s, func(r *http.Request, name string, session []byte, in Password) (any, error) {
		at, _ := url.Parse(r.Header.Get("Origin")) // forPassword read it
		return s.home.BeginSecondStep(r.Context(), name, session, in.Password, at.Hostname())
	}))
	s.handle("POST /auth/second-step", s.mine(func(r *http.Request, name string, session []byte) (any, error) {
		var in SecondCode
		if err := read(r, &in); err != nil {
			return nil, err
		}
		codes, err := s.home.StartSecondStep(r.Context(), name, session, in.Code)
		return ReserveCodes{codes}, err
	}))
	s.handle("POST /auth/second-step/codes", proving(s, func(r *http.Request, name string, _ []byte, in Password) (any, error) {
		codes, err := s.home.NewReserveCodes(r.Context(), name, in.Password)
		return ReserveCodes{codes}, err
	}))
	s.handle("POST /auth/second-step/off", proving(s, func(r *http.Request, name string, _ []byte, in Password) (any, error) {
		return nil, s.home.StopSecondStep(r.Context(), name, in.Password)
	}))
}

// mayBegin limits what has nothing to guess. Behind a proxy everybody can have the
// same address, so it is much more than for a password, and each way has its own:
// who asks one of them a lot closes none of the others.
func (s *server) mayBegin(r *http.Request) bool {
	return s.signs.begin.take(r.URL.Path + " " + fromOf(r))
}

// askPasskey and signInPasskey are for who did not come in yet.
func (s *server) askPasskey(w http.ResponseWriter, r *http.Request) error {
	if err := forPassword(r); err != nil {
		return err
	}
	if !s.mayBegin(r) {
		return &errTooMany
	}
	options, err := s.home.AskPasskey(r.Header.Get("Origin"))
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, options)
	return nil
}

func (s *server) signInPasskey(w http.ResponseWriter, r *http.Request) error {
	var in PasskeyAnswer
	if err := forPassword(r); err != nil {
		return err
	}
	if !s.mayBegin(r) {
		return &errTooMany
	}
	if err := read(r, &in); err != nil {
		return err
	}
	name, session, until, err := s.home.SignInPasskey(r.Context(), r.Header.Get("Origin"), in.Answer)
	if errors.Is(err, app.ErrPasskey) {
		s.refused(r, "sign in failed", name)
	}
	if err != nil {
		return err
	}
	return s.entered(w, r, name, session, until)
}

// tripCookie is what only the browser that went to the company has, until it comes
// back. So nobody makes another person come in as somebody else.
func tripCookie(r *http.Request, value string) *http.Cookie {
	c := cookieOf(r, value)
	c.Name, c.Path, c.MaxAge = strings.Replace(c.Name, "session", "trip", 1), root+"/auth", 600
	if value == "" {
		c.MaxAge = -1
	}
	return c
}

func (s *server) goCompany(w http.ResponseWriter, r *http.Request) error {
	if err := forPassword(r); err != nil {
		return err
	}
	if !s.mayBegin(r) {
		return &errTooMany
	}
	to, browser, err := s.home.GoCompany(r.Context(), r.Header.Get("Origin"), "", nil, "")
	if err != nil {
		return err
	}
	http.SetCookie(w, tripCookie(r, browser))
	reply(w, http.StatusOK, Away{to})
	return nil
}

// backCompany ends both trips: to come in, and to connect who is in already.
func (s *server) backCompany(w http.ResponseWriter, r *http.Request) error {
	var in Back
	if err := forPassword(r); err != nil {
		return err
	}
	if !s.mayBegin(r) {
		return &errTooMany
	}
	if err := read(r, &in); err != nil {
		return err
	}
	var browser, user string
	var mine []byte
	if c, err := r.Cookie(tripCookie(r, "").Name); err == nil {
		browser = c.Value
	}
	if c, err := r.Cookie(cookieName(r)); err == nil {
		if who, err := s.home.WhoIn(r.Context(), app.Hash(c.Value)); err == nil {
			user, mine = who.Name, app.Hash(c.Value)
		}
	}
	http.SetCookie(w, tripCookie(r, ""))
	name, session, until, err := s.home.BackCompany(r.Context(), in.State, in.Code, browser, user, mine)
	if err != nil {
		if e := app.ErrorOf(err); e.Code == "forbidden" || e.Code == "company_offline" {
			s.refused(r, "sign in failed", name)
		}
		return err
	}
	if session != "" {
		return s.entered(w, r, name, session, until)
	}
	who, err := s.home.WhoIn(r.Context(), mine)
	if err != nil {
		return err
	}
	me, err := s.home.For(app.By{Who: who}).Me(r.Context())
	if err != nil {
		return err
	}
	reply(w, http.StatusOK, me)
	return nil
}

func (s *server) companyInside() {
	// This one also leaves a cookie, so it is not as the others of mine.
	s.handle("POST /auth/company/connect", func(w http.ResponseWriter, r *http.Request) {
		proving(s, func(r *http.Request, name string, session []byte, in Password) (any, error) {
			to, browser, err := s.home.GoCompany(r.Context(), r.Header.Get("Origin"), name, session, in.Password)
			if err != nil {
				return nil, err
			}
			http.SetCookie(w, tripCookie(r, browser))
			return Away{to}, nil
		})(w, r)
	})
	s.handle("DELETE /auth/company", s.mine(func(r *http.Request, name string, _ []byte) (any, error) {
		return nil, s.home.Disconnect(r.Context(), name)
	}))
}
