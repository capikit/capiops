package api

import (
	"context"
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
	// againKey is of a function that says again who asks, as the door did.
	againKey struct{}
)

// AgentHeader is what the MCP says of itself, for the audit. A program can lie
// here, but only about that: the key still says who it works for.
const AgentHeader = "X-Capiops-Agent"

// as is the API for who asked. The address is the one of the connection: what a
// proxy says about others, anybody can say too.
func (s *server) as(r *http.Request) app.API { return s.home.For(by(r)) }

func by(r *http.Request) app.By {
	again, _ := r.Context().Value(againKey{}).(func() (app.Who, error))
	return app.By{Who: caller(r), Agent: r.Header.Get(AgentHeader) != "", Address: hostOf(r.RemoteAddr), Again: again}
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
	Version string
	Log     *slog.Logger
}

// way is how somebody came in.
type way struct {
	session []byte // its hash
	browser bool
}

// Serve is New for a network, in a server: nobody comes in without proving who
// they are.
func Serve(h *app.Home, n Network) http.Handler {
	s := newServer(h, n.Log)
	h.Log, h.Central = n.Log, true
	// The key of an agent opens only the MCP, so that all it does is marked and
	// stays under the limit of the admin.
	of := func(ctx context.Context, key []byte) (app.Who, error) {
		c, err := h.WhoHas(ctx, key)
		if err == nil && c.Agent {
			return app.Who{}, store.ErrNotFound
		}
		return c, err
	}
	// who is by a key or, in a browser, by its session.
	who := func(r *http.Request) (c app.Who, by way, err error) {
		if got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
			c, err = of(r.Context(), app.Hash(got))
			return c, by, err
		}
		by.browser = true
		cookie, err := r.Cookie(cookieName(r))
		if err != nil {
			return c, by, store.ErrNotFound
		}
		by.session = app.Hash(cookie.Value)
		c, err = h.WhoIn(r.Context(), by.session)
		return c, by, err
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, s.logged, middleware.Recoverer, safe, middleware.Compress(5, "application/json"))
	// Anyone can ask whether it is up. The version is only for who has a token.
	r.Get(root+"/health", func(w http.ResponseWriter, r *http.Request) {
		out := Health{Status: "ok", Name: "capiops"}
		_, _, err := who(r)
		if err == nil {
			out.Version = n.Version
		} else if given(r) && errors.Is(err, store.ErrNotFound) && !s.wrong.allow(r) {
			reply(w, http.StatusTooManyRequests, errManyWrong)
			return
		}
		reply(w, http.StatusOK, out)
	})
	r.Get(root+"/setup", s.open(s.setup))
	r.Post(root+"/setup", s.open(s.registerOwner))
	r.Post(root+"/auth/login", s.open(s.signIn))
	r.Post(root+"/auth/passkey/begin", s.open(s.askPasskey))
	r.Post(root+"/auth/passkey", s.open(s.signInPasskey))
	r.Post(root+"/auth/company/begin", s.open(s.goCompany))
	r.Post(root+"/auth/company", s.open(s.backCompany))
	r.Post(root+"/auth/invitation", s.open(s.accept))
	r.Post(root+"/auth/logout", s.open(s.signOut))
	ask, poll := s.terminalsOpen()
	r.Post(root+"/cli-auth", ask)
	r.Post(root+"/cli-auth/poll", poll)
	s.agentsOpen(r, n.Version, h.WhoHas)
	// Who has no token gets the same answer for a route that exists and for one
	// that does not.
	inside := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, by, err := who(r)
		if errors.Is(err, app.ErrStale) {
			reply(w, http.StatusUnauthorized, app.Error{Message: app.StaleText, Code: errToken.Code})
			return
		}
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
			reply(w, http.StatusInternalServerError, app.Error{Message: "something went wrong", Code: "internal"})
			return
		}
		if by.browser && !reads(r) && !fromPage(r) {
			reply(w, http.StatusForbidden, errPage)
			return
		}
		w.Header().Set(VersionHeader, n.Version)
		// Without the context of this router, which is not the one of the routes.
		ctx := context.WithValue(r.Context(), chi.RouteCtxKey, nil)
		ctx = context.WithValue(ctx, againKey{}, func() (app.Who, error) {
			c, _, err := who(r)
			return c, err
		})
		if by.session != nil {
			ctx = context.WithValue(ctx, sessionKey{}, by.session)
		}
		s.router.ServeHTTP(w, r.WithContext(context.WithValue(ctx, callerKey{}, c)))
	})
	r.NotFound(inside)
	r.MethodNotAllowed(inside)
	return r
}

var (
	errNotCentral = app.Error{Message: "this is only in a server: `cops server --help`", Code: "not_central"}
	errToken      = app.Error{Message: "invalid token", Code: "unauthorized"}
)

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

// The page can be in https while the connection here is not, with a proxy in this
// computer.
func cookieOf(r *http.Request, value string) *http.Cookie {
	secure := r.TLS != nil || strings.HasPrefix(r.Header.Get("Origin"), "https://")
	return &http.Cookie{Name: cookieName(r), Value: value, Path: root, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode}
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
