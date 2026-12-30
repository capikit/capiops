package api

import (
	"errors"
	"net/http"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// User is what is said to create or edit one.
type User struct {
	Name   string         `json:"name,omitempty"`
	Access []store.Access `json:"access"`
}

type Token struct {
	Token string `json:"token"`
}

// NewKey is what is said to create a key.
type NewKey struct {
	Name     string `json:"name"`
	ReadOnly bool   `json:"read_only,omitempty"`
}

func (s *server) users() {
	h, on := s.home, s.on
	// Of who asks: nobody sees the keys of others.
	on("GET /api-keys", func(r *http.Request) (any, error) { return h.Store.Keys(r.Context(), caller(r).Name) })
	on("POST /api-keys", func(r *http.Request) (any, error) {
		var in NewKey
		if err := read(r, &in); err != nil {
			return nil, err
		}
		token, err := h.AddKey(r.Context(), caller(r), in.Name, in.ReadOnly)
		return Token{token}, err
	})
	on("DELETE /api-keys/{id}", func(r *http.Request) (any, error) {
		id, err := number(r)
		if err != nil {
			return nil, err
		}
		return nil, h.Store.DeleteKey(r.Context(), caller(r).Name, id)
	})
	on("GET /auth/me", func(r *http.Request) (any, error) {
		return Me{caller(r), s.central}, nil
	})
	on("POST /auth/link", func(r *http.Request) (any, error) {
		key, _ := r.Context().Value(keyKey{}).([]byte)
		if key == nil {
			return nil, app.Invalid(errors.New("only who came in with a key gets a link"))
		}
		return Token{s.links.give(key)}, nil
	})
	on("GET /users", func(r *http.Request) (any, error) { return h.Store.Users(r.Context()) })
	on("POST /users", func(r *http.Request) (any, error) {
		var in User
		if err := read(r, &in); err != nil {
			return nil, err
		}
		token, err := h.AddUser(r.Context(), store.User{Name: in.Name, Access: in.Access})
		return Token{token}, err
	})
	on("PUT /users/{name}", func(r *http.Request) (any, error) {
		var in User
		if err := read(r, &in); err != nil {
			return nil, err
		}
		name := param(r, "name")
		if in.Name != "" && in.Name != name {
			return nil, app.Invalid(errors.New("the name of a user does not change"))
		}
		return nil, h.EditUser(r.Context(), store.User{Name: name, Access: in.Access})
	})
	on("POST /users/{name}/token", func(r *http.Request) (any, error) {
		token, err := h.RenewToken(r.Context(), param(r, "name"))
		return Token{token}, err
	})
	on("DELETE /users/{name}", func(r *http.Request) (any, error) {
		return nil, h.Store.DeleteUser(r.Context(), param(r, "name"))
	})
}
