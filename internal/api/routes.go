package api

import (
	"errors"
	"net/http"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
)

// routes are the ones of app.API. Nothing is decided here: it is only what each
// one is called in HTTP.
func (s *server) routes() {
	on, as := s.on, s.as

	on("GET /auth/me", func(r *http.Request) (any, error) { return as(r).Me(r.Context()) })
	on("GET /status", func(r *http.Request) (any, error) { return as(r).Status(r.Context()) })
	on("GET /settings", func(r *http.Request) (any, error) { return as(r).HomeSettings(r.Context()) })
	on("PUT /settings/{name}", body(func(r *http.Request, x Value) (any, error) {
		return nil, as(r).SetHomeSetting(r.Context(), param(r, "name"), x.Value)
	}))
	on("GET /domain", func(r *http.Request) (any, error) { return as(r).HTTPS(r.Context()) })
	on("PUT /domain", body(func(r *http.Request, x app.NewHTTPS) (any, error) { return as(r).SetHTTPS(r.Context(), x) }))
	on("DELETE /domain", func(r *http.Request) (any, error) { return nil, as(r).DeleteHTTPS(r.Context()) })
	on("GET /sign-in", func(r *http.Request) (any, error) { return as(r).Company(r.Context()) })
	on("PUT /sign-in", body(func(r *http.Request, x app.NewCompany) (any, error) { return as(r).SetCompany(r.Context(), x) }))
	on("GET /audit", func(r *http.Request) (any, error) {
		return as(r).Changes(r.Context(), app.AuditAsk{Project: r.FormValue("project"), User: r.FormValue("user"), Since: r.FormValue("since"), Until: r.FormValue("until"), Limit: limit(r)})
	})
	s.handle("POST /backup", s.backup)
	on("POST /restore", s.restore)

	// Projects
	on("GET /projects", func(r *http.Request) (any, error) { return as(r).Projects(r.Context()) })
	on("POST /projects", body(func(r *http.Request, x NewProject) (any, error) {
		return nil, as(r).CreateProject(r.Context(), x.Name, x.Dir)
	}))
	on("DELETE "+inProject, func(r *http.Request) (any, error) {
		dir, err := as(r).DeleteProject(r.Context(), in(r))
		return OldProject{Dir: dir}, err
	})
	on("GET "+inProject+"/settings", func(r *http.Request) (any, error) { return as(r).Settings(r.Context(), in(r)) })
	on("PUT "+inProject+"/settings/{name}", body(func(r *http.Request, x Value) (any, error) {
		return nil, as(r).SetSetting(r.Context(), in(r), param(r, "name"), x.Value)
	}))

	// Hosts
	on("GET "+inProject+"/hosts", func(r *http.Request) (any, error) { return as(r).Hosts(r.Context(), in(r)) })
	on("POST "+inProject+"/hosts", body(func(r *http.Request, x app.NewHost) (any, error) { return nil, as(r).AddHost(r.Context(), in(r), x) }))
	on("POST "+inProject+"/hosts/identity", body(func(r *http.Request, x Server) (any, error) {
		return as(r).Identity(r.Context(), in(r), x.Address, x.Port)
	}))
	on("GET "+inProject+"/hosts/{host}/identity", func(r *http.Request) (any, error) {
		return as(r).HostIdentity(r.Context(), in(r), param(r, "host"))
	})
	on("PUT "+inProject+"/hosts/{host}/identity", body(func(r *http.Request, x Trust) (any, error) {
		return nil, as(r).TrustHost(r.Context(), in(r), param(r, "host"), x.Trust)
	}))
	on("POST "+inProject+"/hosts/try", body(func(r *http.Request, x app.Try) (any, error) { return as(r).TryAccess(r.Context(), in(r), x) }))
	s.handle("GET "+inProject+"/hosts/{host}/terminal", s.shell)

	// Files
	on("GET "+inProject+"/tasks", func(r *http.Request) (any, error) { return as(r).Tasks(r.Context(), in(r)) })
	on("GET "+inProject+"/files/*", func(r *http.Request) (any, error) { return as(r).File(r.Context(), in(r), param(r, "*")) })
	on("PUT "+inProject+"/files/*", body(func(r *http.Request, x app.File) (any, error) {
		return as(r).SaveFile(r.Context(), in(r), param(r, "*"), x)
	}))
	on("GET "+inProject+"/lint", func(r *http.Request) (any, error) { return as(r).Lint(r.Context(), in(r), r.URL.Query()["file"]) })
	on("POST "+inProject+"/editor/problems", body(func(r *http.Request, x app.Open) (any, error) { return as(r).Problems(r.Context(), in(r), x) }))
	on("POST "+inProject+"/editor/complete", body(func(r *http.Request, x app.Open) (any, error) { return as(r).Complete(r.Context(), in(r), x) }))
	on("POST "+inProject+"/editor/help", body(func(r *http.Request, x app.Open) (any, error) { return as(r).Help(r.Context(), in(r), x) }))
	// These are also without a project, and then in is empty.
	for _, at := range []string{"", inProject} {
		on("GET "+at+"/templates", func(r *http.Request) (any, error) { return as(r).Templates(r.Context(), in(r)) })
		on("GET "+at+"/templates/{name}", func(r *http.Request) (any, error) {
			text, err := as(r).Template(r.Context(), in(r), param(r, "name"), r.FormValue("as"))
			return app.File{Text: text}, err
		})
		on("GET "+at+"/modules", func(r *http.Request) (any, error) {
			return as(r).Modules(r.Context(), in(r), r.FormValue("available") == "true")
		})
	}

	// Modules
	bring := func(update bool) func(*http.Request) (any, error) {
		return body(func(r *http.Request, x ModuleNames) (any, error) {
			return as(r).OfficialModules(r.Context(), in(r), app.ModuleAsk{Names: x.Names, Update: update})
		})
	}
	on("POST "+inProject+"/modules", bring(false))
	on("POST "+inProject+"/modules/update", bring(true))
	on("POST "+inProject+"/modules/file", s.moduleFile)
	on("PUT "+inProject+"/modules/{name}", body(func(r *http.Request, x ModuleUse) (any, error) {
		return nil, as(r).DisableModule(r.Context(), in(r), param(r, "name"), x.Disabled)
	}))
	on("DELETE "+inProject+"/modules/{name}", func(r *http.Request) (any, error) {
		return nil, as(r).DeleteModule(r.Context(), in(r), param(r, "name"))
	})

	// Executions
	on("POST "+inProject+"/plan", body(func(r *http.Request, x app.RunRequest) (any, error) { return as(r).Plan(r.Context(), in(r), x) }))
	on("POST "+inProject+"/runs", body(func(r *http.Request, x app.RunRequest) (any, error) {
		id, err := as(r).Start(r.Context(), in(r), x)
		return Started{ID: id}, err
	}))
	on("GET "+inProject+"/runs", func(r *http.Request) (any, error) {
		return as(r).Runs(r.Context(), in(r), store.Which{Task: r.FormValue("task"), Failed: r.FormValue("failed") == "true"}, limit(r))
	})
	on("GET "+inProject+"/runs/{id}", numbered(func(r *http.Request, id int64) (any, error) { return as(r).Run(r.Context(), in(r), id) }))
	on("POST "+inProject+"/runs/{id}/cancel", numbered(func(r *http.Request, id int64) (any, error) { return nil, as(r).Cancel(r.Context(), in(r), id) }))
	s.handle("GET "+inProject+"/runs/{id}/events", s.follow)

	// Approvals. No tool of an agent calls the ones that answer one, and an agent
	// that finds them is refused.
	on("GET "+inProject+"/approvals", func(r *http.Request) (any, error) {
		return as(r).Approvals(r.Context(), in(r), store.Decision(r.FormValue("state")), limit(r))
	})
	on("GET "+inProject+"/approvals/{id}", numbered(func(r *http.Request, id int64) (any, error) { return as(r).Approval(r.Context(), in(r), id) }))
	on("POST "+inProject+"/approvals/{id}/check", numbered(func(r *http.Request, id int64) (any, error) {
		run, err := as(r).CheckApproval(r.Context(), in(r), id)
		return Started{ID: run}, err
	}))
	on("POST "+inProject+"/approvals/{id}/approve", numbered(func(r *http.Request, id int64) (any, error) {
		run, err := as(r).Approve(r.Context(), in(r), id)
		return Started{ID: run}, err
	}))
	on("POST "+inProject+"/approvals/{id}/refuse", numbered(func(r *http.Request, id int64) (any, error) {
		return body(func(r *http.Request, x Reason) (any, error) {
			return nil, as(r).Refuse(r.Context(), in(r), id, x.Reason)
		})(r)
	}))

	// Schedules
	save := func(r *http.Request, x Schedule, create bool) (any, error) {
		id, err := as(r).SaveSchedule(r.Context(), in(r), x.stored(), x.Reason, create)
		return Asked{Approval: id}, err
	}
	on("GET "+inProject+"/schedules", func(r *http.Request) (any, error) { return as(r).Schedules(r.Context(), in(r)) })
	on("POST "+inProject+"/schedules", body(func(r *http.Request, x Schedule) (any, error) { return save(r, x, true) }))
	on("PUT "+inProject+"/schedules/{name}", body(func(r *http.Request, x Schedule) (any, error) {
		name := param(r, "name")
		if x.Name != "" && x.Name != name {
			return nil, app.Invalid(errors.New("the name of a schedule does not change"))
		}
		x.Name = name
		return save(r, x, false)
	}))
	on("DELETE "+inProject+"/schedules/{name}", func(r *http.Request) (any, error) {
		return nil, as(r).DeleteSchedule(r.Context(), in(r), param(r, "name"))
	})

	// The vault, and the secrets of a project. No route gives back what is secret.
	on("GET /vault", func(r *http.Request) (any, error) { return as(r).VaultStatus(r.Context()) })
	on("POST /vault", body(func(r *http.Request, x Password) (any, error) { return nil, as(r).CreateVault(r.Context(), x.Password) }))
	on("POST /vault/open", body(func(r *http.Request, x Password) (any, error) { return nil, as(r).OpenVault(r.Context(), x.Password) }))
	on("POST /vault/close", func(r *http.Request) (any, error) { return nil, as(r).CloseVault(r.Context()) })
	on("PUT /vault/password", body(func(r *http.Request, x Password) (any, error) {
		return nil, as(r).ChangePassword(r.Context(), x.Password)
	}))
	on("GET /vault/suggestion", func(r *http.Request) (any, error) {
		p, err := as(r).SuggestPassword(r.Context())
		return Password{p}, err
	})
	on("GET /vault/kinds", func(*http.Request) (any, error) { return secret.Kinds, nil })
	on("GET "+inProject+"/secrets", func(r *http.Request) (any, error) { return as(r).Secrets(r.Context(), in(r)) })
	on("GET "+inProject+"/secrets/{name}", func(r *http.Request) (any, error) { return as(r).Secret(r.Context(), in(r), param(r, "name")) })
	on("PUT "+inProject+"/secrets/{name}", body(func(r *http.Request, x app.SecretEdit) (any, error) {
		return as(r).SaveSecret(r.Context(), in(r), param(r, "name"), x)
	}))
	on("DELETE "+inProject+"/secrets/{name}", func(r *http.Request) (any, error) {
		return nil, as(r).DeleteSecret(r.Context(), in(r), param(r, "name"), r.FormValue("force") == "true")
	})

	// Users and keys
	on("GET /users", func(r *http.Request) (any, error) { return as(r).Users(r.Context()) })
	on("POST /users", body(func(r *http.Request, x User) (any, error) {
		return as(r).AddUser(r.Context(), store.User{Name: x.Name, FullName: x.FullName, Email: x.Email, Access: x.Access})
	}))
	on("PUT /users/{name}", body(func(r *http.Request, x UserAccess) (any, error) {
		return nil, as(r).EditUser(r.Context(), store.User{Name: param(r, "name"), Access: x.Access})
	}))
	on("GET /users/names", func(r *http.Request) (any, error) { return as(r).Names(r.Context()) })
	on("PUT /users/{name}/profile", body(func(r *http.Request, x store.Profile) (any, error) {
		return nil, as(r).EditProfile(r.Context(), param(r, "name"), x)
	}))
	on("POST /users/{name}/invitation", func(r *http.Request) (any, error) { return as(r).Invite(r.Context(), param(r, "name")) })
	on("DELETE /users/{name}", func(r *http.Request) (any, error) { return nil, as(r).DeleteUser(r.Context(), param(r, "name")) })
	on("GET /api-keys", func(r *http.Request) (any, error) { return as(r).Keys(r.Context()) })
	on("POST /api-keys", body(func(r *http.Request, x NewKey) (any, error) {
		token, err := as(r).AddKey(r.Context(), x.Name, x.ReadOnly)
		return Token{token}, err
	}))
	on("DELETE /api-keys/{id}", numbered(func(r *http.Request, id int64) (any, error) { return nil, as(r).DeleteKey(r.Context(), id) }))
}
