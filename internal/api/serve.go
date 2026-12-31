package api

import (
	"bytes"
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// VersionHeader carries the version of capiops, only to who has a token.
const VersionHeader = "X-Capiops-Version"

type (
	callerKey struct{}
	keyKey    struct{} // the hash of what opened the door
	// addressKey is where a request came from, when it goes on inside of this
	// program.
	addressKey struct{}
)

// AgentHeader is what the MCP says of itself, for the audit. A program can lie
// here, but only about that: the key still says who it works for.
const AgentHeader = "X-Capiops-Agent"

// asker is who the audit says that did it. The address is the one of the
// connection: what a proxy says about others, anybody can say too.
func asker(r *http.Request) app.Asker {
	who := caller(r)
	address, inside := r.Context().Value(addressKey{}).(string)
	if !inside {
		address = hostOf(r.RemoteAddr)
	}
	return app.Asker{Name: who.Name, Agent: who.Agent || r.Header.Get(AgentHeader) != "", Address: address}
}

// caller is who asked. Without a Guard before it, this is the program of the
// owner, inside of which there is no network.
func caller(r *http.Request) app.Who {
	if c, ok := r.Context().Value(callerKey{}).(app.Who); ok {
		return c
	}
	return app.Owner
}

// Network is what Serve needs besides the home.
type Network struct {
	Token   string // of the owner, who is not one of the users
	Version string
	// Central is the capiops of a server, where other people and terminals come
	// in. Without it, it is of one person on their own computer: no users, no keys.
	Central bool
	Log     *slog.Logger
}

// Serve is New for a network: nobody comes in without a token. It is always
// there, also on this computer, where any other user or program could reach the
// port.
func Serve(h *app.Home, n Network) http.Handler {
	s := newServer(h, n.Log)
	s.central = n.Central
	h.Log, h.Central = n.Log, n.Central
	own := app.Hash(n.Token)
	whoever := func(ctx context.Context, key []byte) (app.Who, error) {
		if n.Token != "" && subtle.ConstantTimeCompare(key, own) == 1 {
			return app.Owner, nil
		}
		if !n.Central {
			return app.Who{}, store.ErrNotFound
		}
		return h.WhoHas(ctx, key)
	}
	// The key of an agent opens only the MCP, so that all it does is marked and
	// stays under the limit of the admin.
	of := func(ctx context.Context, key []byte) (app.Who, error) {
		c, err := whoever(ctx, key)
		if err == nil && c.Agent {
			return app.Who{}, store.ErrNotFound
		}
		return c, err
	}
	// who is by a key or, in a browser, by the session that a key opened.
	who := func(r *http.Request) (c app.Who, key []byte, browser bool, err error) {
		if got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
			key = app.Hash(got)
			c, err = of(r.Context(), key)
			return c, key, false, err
		}
		cookie, err := r.Cookie(cookieName(r))
		if err != nil {
			return c, nil, false, store.ErrNotFound
		}
		key, err = h.Store.SessionKey(r.Context(), app.Hash(cookie.Value))
		if err == nil {
			c, err = of(r.Context(), key)
		}
		return c, key, true, err
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, s.logged, middleware.Recoverer, safe, middleware.Compress(5, "application/json"))
	// Anyone can ask whether it is up. The version is only for who has a token.
	r.Get(root+"/health", func(w http.ResponseWriter, r *http.Request) {
		out := Health{Status: "ok", Name: "capiops"}
		_, _, _, err := who(r)
		if err == nil {
			out.Version = n.Version
		} else if given(r) && errors.Is(err, store.ErrNotFound) && !s.wrong.allow(r) {
			reply(w, http.StatusTooManyRequests, errManyWrong)
			return
		}
		reply(w, http.StatusOK, out)
	})
	r.Post(root+"/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var in SignIn
		if !fromPage(r) {
			reply(w, http.StatusForbidden, errPage)
			return
		}
		if err := read(r, &in); err != nil {
			s.fail(w, r, err)
			return
		}
		key := app.Hash(strings.TrimSpace(in.Token))
		if real := s.links.take(key); real != nil {
			key = real
		}
		c, err := of(r.Context(), key)
		if errors.Is(err, store.ErrNotFound) {
			s.wrongKey(w, r)
			return
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		// One browser has one session here.
		if old, err := r.Cookie(cookieName(r)); err == nil {
			_ = h.Store.DeleteSession(r.Context(), app.Hash(old.Value))
		}
		// The token that `cops ui` shows ends with it, so the browser does not keep it.
		long := !bytes.Equal(key, own)
		session, until, err := h.SignIn(r.Context(), key, long)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		cookie := cookieOf(r, session)
		if long {
			cookie.Expires = until
		}
		http.SetCookie(w, cookie)
		reply(w, http.StatusOK, me(c, n.Central))
	})
	r.Post(root+"/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if !fromPage(r) {
			reply(w, http.StatusForbidden, errPage)
			return
		}
		if old, err := r.Cookie(cookieName(r)); err == nil {
			if err := h.Store.DeleteSession(r.Context(), app.Hash(old.Value)); err != nil {
				s.fail(w, r, err)
				return
			}
		}
		gone := cookieOf(r, "")
		gone.MaxAge = -1
		http.SetCookie(w, gone)
		reply(w, http.StatusOK, nil)
	})
	ask, poll := s.terminalsOpen()
	r.Post(root+"/cli-auth", ask)
	r.Post(root+"/cli-auth/poll", poll)
	s.agentsOpen(r, n.Version, whoever)
	// Who has no token gets the same answer for a route that exists and for one
	// that does not.
	inside := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, key, browser, err := who(r)
		if errors.Is(err, store.ErrNotFound) {
			if given(r) {
				s.wrongKey(w, r)
				return
			}
			reply(w, http.StatusUnauthorized, errToken) // also a session that ended: the page asks for the key
			return
		}
		if err != nil {
			n.Log.Error("could not read who is asking", "error", err)
			reply(w, http.StatusInternalServerError, Error{Message: "something went wrong", Code: "internal"})
			return
		}
		if browser && !reads(r) && !fromPage(r) {
			reply(w, http.StatusForbidden, errPage)
			return
		}
		w.Header().Set(VersionHeader, n.Version)
		if !n.Central && ofCentral(r.URL.Path) {
			reply(w, http.StatusConflict, errNotCentral)
			return
		}
		// Without the context of this router, which is not the one of the routes.
		ctx := context.WithValue(r.Context(), chi.RouteCtxKey, nil)
		ctx = context.WithValue(ctx, againKey{}, func() (app.Who, error) {
			c, _, _, err := who(r)
			return c, err
		})
		s.router.ServeHTTP(w, r.WithContext(context.WithValue(context.WithValue(ctx, callerKey{}, c), keyKey{}, key)))
	})
	r.NotFound(inside)
	r.MethodNotAllowed(inside)
	return r
}

// ofCentral are the routes for the other people and terminals of a server.
func ofCentral(path string) bool {
	for _, one := range []string{"/users", "/api-keys", "/cli-auth", "/oauth"} {
		if rest, ok := strings.CutPrefix(path, root+one); ok && (rest == "" || rest[0] == '/') {
			return true
		}
	}
	return false
}

// Me is who asks, and where.
type Me struct {
	app.Who
	Central bool `json:"central"`
	// Zone is the one of the clock of this capiops, like -03:00.
	Zone string `json:"zone"`
}

func me(who app.Who, central bool) Me { return Me{who, central, time.Now().Format("-07:00")} }

var (
	errNotCentral = Error{Message: "this capiops is only of the person of this computer. Users and keys are in one that is installed on a server", Code: "not_central"}
	errToken      = Error{Message: "invalid token", Code: "unauthorized"}
	errPage       = Error{Message: "missing the X-Requested-With header", Code: "csrf"}
)

// SignIn changes a token for a cookie that the scripts of a page cannot read.
type SignIn struct {
	Token string `json:"token"`
}

func reads(r *http.Request) bool { return r.Method == http.MethodGet || r.Method == http.MethodHead }

// fromPage says that the request is of the web interface. The browser sends the
// cookie by itself, also when another site asks, but that one cannot send this
// header.
func fromPage(r *http.Request) bool { return r.Header.Get("X-Requested-With") == "capiops" }

// The cookies of an address are of all its ports, so the name has the port: two
// projects can be open, and also capibox.
func cookieName(r *http.Request) string {
	_, port, _ := net.SplitHostPort(r.Host)
	return "capiops_session_" + port
}

func cookieOf(r *http.Request, value string) *http.Cookie {
	return &http.Cookie{Name: cookieName(r), Value: value, Path: root, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode}
}

func hostOf(address string) string {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return address
	}
	return host
}

type Health struct {
	Status  string `json:"status"`
	Name    string `json:"name"` // other programs of the family have the same route
	Version string `json:"version,omitempty"`
}

func (s *server) logged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start, ww := time.Now(), middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		s.log.Debug("http", "method", r.Method, "path", r.URL.Path, "status", ww.Status(), "duration", time.Since(start).Round(time.Millisecond))
	})
}

// safe says that the answers are data, never a page: nothing in them can run.
func safe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}
