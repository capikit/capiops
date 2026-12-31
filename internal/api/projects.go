package api

import (
	"context"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
)

type projectKey struct{}

// OldProject is one that is not in the list anymore.
type OldProject struct {
	Dir string `json:"dir,omitempty"` // where its files still are
}

// at is the project of the address, that only already opened.
func at(r *http.Request) *app.App {
	a, _ := r.Context().Value(projectKey{}).(*app.App)
	return a
}

func with(r *http.Request, a *app.App) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), projectKey{}, a))
}

// projects are the routes of the home that are about them.
func (s *server) projects() {
	h, on := s.home, s.on
	on("GET /projects", func(r *http.Request) (any, error) {
		names, err := h.Projects()
		if err != nil {
			return nil, err
		}
		out := []Project{}
		for _, name := range names {
			c := caller(r).In(name)
			if c.Role == "" {
				continue
			}
			one := Project{Name: name, Role: c.Role, On: c.On, Runs: c.Tasks, Vault: c.Can(app.Keeper)}
			// Where things are in this computer is of who looks after all of it.
			all := caller(r).Everywhere().Role.Includes(app.Admin)
			one.Kept = all && h.Kept(name)
			a, err := h.Project(name)
			if err != nil {
				// The others are still there.
				if one.Error = "it cannot be opened: who runs capiops can see why"; all {
					one.Error = err.Error()
				}
				out = append(out, one)
				continue
			}
			if all {
				one.Dir = a.Dir
			}
			if p, err := a.Project(); err != nil {
				one.Error = err.Error()
			} else {
				one.Hosts, one.Tasks = len(p.Hosts), len(p.Tasks())
			}
			if one.Vault {
				known, err := a.Store.Secrets(r.Context())
				if err != nil {
					return nil, err
				}
				for _, x := range known {
					if w := secret.Ends(x.Expires, time.Now()); w != "" {
						one.Expiring = append(one.Expiring, Expiring{Name: x.Name, Expires: *x.Expires, Warning: w})
					}
				}
			}
			if s.central {
				if one.Waiting, err = a.Store.Waits(r.Context()); err != nil {
					return nil, err
				}
			}
			last, err := a.Store.Runs(r.Context(), store.Which{}, 1)
			if err != nil {
				return nil, err
			}
			if len(last) > 0 {
				one.Last = &last[0]
			}
			out = append(out, one)
		}
		return out, nil
	})
	on("POST /projects", func(r *http.Request) (any, error) {
		var in NewProject
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, h.CreateProject(r.Context(), in.Name, in.Dir)
	})
	on("DELETE /projects/{project}", func(r *http.Request) (any, error) {
		dir, err := h.DeleteProject(r.Context(), param(r, "project"))
		return OldProject{Dir: dir}, err
	})
	on("GET /status", func(r *http.Request) (any, error) {
		st, err := h.Status(r.Context())
		if err != nil {
			return nil, err
		}
		// Also for who types in the computer of the server, or in its container:
		// only the vault of a server opens by itself.
		v, err := h.Vault.Status(r.Context())
		if s.central || v.Alone {
			st.SSHKey = remote.PublicKey()
		}
		return st, err
	})
	s.handle("POST /backup", s.backup)
	on("POST /restore", s.restore)

	on("POST /projects/{project}/hosts", func(r *http.Request) (any, error) {
		var in app.NewHost
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, at(r).AddHost(r.Context(), in)
	})
	on("POST /projects/{project}/hosts/identity", func(r *http.Request) (any, error) {
		var in Server
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return at(r).Identity(r.Context(), app.NewHost{Address: in.Address, Port: in.Port})
	})
	on("GET /projects/{project}/hosts/{host}/identity", func(r *http.Request) (any, error) {
		return at(r).HostIdentity(r.Context(), param(r, "host"))
	})
	on("PUT /projects/{project}/hosts/{host}/identity", func(r *http.Request) (any, error) {
		var in Trust
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, at(r).TrustHost(r.Context(), param(r, "host"), in.Trust)
	})
}

// NewProject is what is said to create one.
type NewProject struct {
	Name string `json:"name"`
	// Dir is where it stays, when it is not with the others.
	Dir string `json:"dir,omitempty"`
}

// Server is one that is not in the project yet.
type Server struct {
	Address string `json:"address"`
	Port    int    `json:"port,omitempty"`
}

// Trust is what a person confirmed about a host.
type Trust struct {
	Trust string `json:"trust"`
}

// NewBackup is what a backup needs.
type NewBackup struct {
	Password string `json:"password"`
	Project  string `json:"project,omitempty"`
}

func (s *server) backup(w http.ResponseWriter, r *http.Request) {
	var in NewBackup
	if err := read(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	b, err := s.home.Backup(r.Context(), in.Password, in.Project)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	defer func() {
		if err := b.Close(); err != nil {
			s.log.Error("could not delete the copy of a backup", "error", err)
		}
	}()
	h := w.Header()
	h.Set("Content-Type", "application/octet-stream")
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": b.Name}))
	h.Set("Content-Length", strconv.FormatInt(b.Size, 10))
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, checked{b, s.still(r, app.Admin, nil)})
}

// restore reads a form, because it brings a file: first the password and the
// project, and the file at the end, which is read as it arrives.
func (s *server) restore(r *http.Request) (any, error) {
	said, file, err := form(r)
	if err != nil {
		return nil, err
	}
	return s.home.Restore(r.Context(), checked{file, s.still(r, app.Admin, nil)}, said["password"], said["project"])
}
