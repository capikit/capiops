package api

import (
	"net/http"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/secret"
)

// secrets has the ones of a project. No route gives back what is secret.
func (s *server) secrets() {
	on := s.on
	on("GET /vault/kinds", func(*http.Request) (any, error) { return secret.Kinds, nil })
	on("GET /projects/{project}/secrets", func(r *http.Request) (any, error) { return at(r).Secrets(r.Context()) })
	on("GET /projects/{project}/secrets/{name}", func(r *http.Request) (any, error) {
		return at(r).Secret(r.Context(), param(r, "name"))
	})
	on("PUT /projects/{project}/secrets/{name}", func(r *http.Request) (any, error) {
		a := at(r)
		var in app.SecretEdit
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return a.SaveSecret(r.Context(), caller(r).In(a.Name), param(r, "name"), in)
	})
	on("DELETE /projects/{project}/secrets/{name}", func(r *http.Request) (any, error) {
		return nil, at(r).DeleteSecret(r.Context(), param(r, "name"), r.FormValue("force") == "true")
	})
	on("POST /projects/{project}/hosts/try", func(r *http.Request) (any, error) {
		var in app.Try
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return at(r).TryAccess(r.Context(), in)
	})
}
