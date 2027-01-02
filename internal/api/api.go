// Package api is the door of the network: the REST API, and the client of it. A
// route reads what was asked, calls app.API and writes the answer. Who can do
// what, and every rule, is in internal/app.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
	"github.com/go-chi/chi/v5"
)

// server has the routes. Serve puts them on a network, after finding out who asks.
type server struct {
	home      *app.Home
	log       *slog.Logger
	router    chi.Router
	terminals terminals // that wait for an answer
	agents    *agents   // that come in
	wrong     pace      // the keys that are not good
	signs     signs     // who tries to sign in
}

func newServer(h *app.Home, log *slog.Logger) *server {
	s := &server{home: h, log: log, router: chi.NewRouter(), agents: newAgents(), wrong: pace{most: mostWrong, each: time.Second}, signs: newSigns()}
	s.routes()
	s.terminalsInside()
	s.agentsInside()
	s.signInside()
	s.secondInside()
	s.companyInside()
	s.handle("GET ", s.reference)
	s.handle("GET /reference", s.reference)
	s.router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		s.fail(w, r, fmt.Errorf("%s: %w. GET /api/v1 lists the routes", r.URL.Path, store.ErrNotFound))
	})
	s.router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		reply(w, http.StatusMethodNotAllowed, app.Error{Code: "method_not_allowed", Message: r.URL.Path + " does not take " + r.Method + ". GET /api/v1 lists the routes"})
	})
	return s
}

// handle adds a route. One that the reference does not have stops the program:
// nobody would find it.
func (s *server) handle(route string, do http.HandlerFunc) {
	i := slices.IndexFunc(endpoints, func(e Endpoint) bool { return e.route() == route })
	if i < 0 {
		panic("api: " + route + " is not in reference.go")
	}
	if does := endpoints[i].Does; does == "" {
		do = s.ofDoor(do)
	} else {
		do = s.allowed(does, do)
	}
	method, path, _ := strings.Cut(route, " ")
	s.router.Method(method, root+path, do)
}

// allowed asks app.API before anything of the request is read.
func (s *server) allowed(does string, do http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.home.For(by(r)).May(r.Context(), does, in(r)); err != nil {
			s.fail(w, r, err)
			return
		}
		do(w, r)
	}
}

// ofDoor is for the routes that are about how to come in, and not of app.API:
// who has a key answers them for themselves, if it is not only to read.
func (s *server) ofDoor(do http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		who := by(r)
		if who.ReadOnly && !reads(r) {
			s.fail(w, r, app.ErrReadOnly)
			return
		}
		do(w, r.WithContext(app.Asking(r.Context(), app.Asker{Name: who.Name, Agent: who.Agent, Address: who.Address})))
	}
}

// on is for the routes that return what to answer, or an error.
func (s *server) on(route string, do func(r *http.Request) (any, error)) {
	s.handle(route, func(w http.ResponseWriter, r *http.Request) {
		out, err := do(r)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		reply(w, http.StatusOK, out)
	})
}

// body is for the ones that read something first.
func body[T any](do func(r *http.Request, in T) (any, error)) func(r *http.Request) (any, error) {
	return func(r *http.Request) (any, error) {
		var in T
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return do(r, in)
	}
}

// numbered is for the ones with an {id}.
func numbered(do func(r *http.Request, id int64) (any, error)) func(r *http.Request) (any, error) {
	return func(r *http.Request) (any, error) {
		id, err := number(r)
		if err != nil {
			return nil, err
		}
		return do(r, id)
	}
}

// in is the project of the address.
func in(r *http.Request) string { return param(r, "project") }

// limit is how many are asked for. Without a good number, app.API has a usual one.
func limit(r *http.Request) int {
	n, _ := strconv.Atoi(r.FormValue("limit"))
	return n
}

// param is a part of the address. chi gives it as it was written, with the
// %2F, when the address has one.
func param(r *http.Request, name string) string {
	value := chi.URLParam(r, name)
	if r.URL.RawPath == "" {
		return value
	}
	if plain, err := url.PathUnescape(value); err == nil {
		return plain
	}
	return value
}

func number(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(param(r, "id"), 10, 64)
	if err != nil {
		return 0, store.ErrNotFound
	}
	return id, nil
}

func read(r *http.Request, into any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return app.Invalid(fmt.Errorf("invalid request: %w", err))
	}
	return nil
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if v == nil {
		v = struct{}{}
	}
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) fail(w http.ResponseWriter, r *http.Request, err error) {
	e := app.ErrorOf(err)
	// What comes from app.API is already said, and in the log. This is of a door.
	if said := (*app.Error)(nil); !errors.As(err, &said) && e.Inside() && r.Context().Err() == nil {
		s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "by", caller(r).Name, "error", err)
		if e.Code == app.CodeInternal && !caller(r).Everywhere().Role.Includes(app.Admin) { // it can tell about this computer
			e.Message = "something went wrong: who runs capiops can see what in its log"
		}
	}
	reply(w, statusOf(e.Code), e)
}
