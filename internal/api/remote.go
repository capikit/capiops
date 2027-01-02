package api

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// This is app.API in the other side of the network: one method for each, that
// only knows which route it is.

var _ app.API = (*Client)(nil)

// ask gives what a route answers.
func ask[T any](ctx context.Context, c *Client, method, path string, in any) (T, error) {
	var out T
	err := c.Do(ctx, method, path, in, &out)
	return out, err
}

func get[T any](ctx context.Context, c *Client, path string) (T, error) {
	return ask[T](ctx, c, http.MethodGet, path, nil)
}

func post[T any](ctx context.Context, c *Client, path string, in any) (T, error) {
	return ask[T](ctx, c, http.MethodPost, path, in)
}

func (c *Client) put(ctx context.Context, path string, in any) error {
	return c.Do(ctx, http.MethodPut, path, in, nil)
}

func (c *Client) remove(ctx context.Context, path string) error {
	return c.Do(ctx, http.MethodDelete, path, nil, nil)
}

// common is for a list that is in a project and, without one, in all of them.
func (c *Client) common(project string) *Client {
	if project == "" {
		return c
	}
	return c.In(project)
}

// with is a path and what is asked in it, without what is empty.
func with(path string, pairs ...string) string {
	q := url.Values{}
	for i := 0; i < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			q.Set(pairs[i], pairs[i+1])
		}
	}
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}

func yes(x bool) string {
	if x {
		return "true"
	}
	return ""
}

func many(limit int) string {
	if limit < 1 {
		return ""
	}
	return fmt.Sprint(limit)
}

// What is of all projects

func (c *Client) Me(ctx context.Context) (app.Me, error) { return get[app.Me](ctx, c, "/auth/me") }

func (c *Client) Status(ctx context.Context) (app.Status, error) {
	return get[app.Status](ctx, c, "/status")
}

func (c *Client) HomeSettings(ctx context.Context) ([]config.Setting, error) {
	return get[[]config.Setting](ctx, c, "/settings")
}

func (c *Client) SetHomeSetting(ctx context.Context, name, value string) error {
	return c.put(ctx, "/settings/"+url.PathEscape(name), Value{value})
}

func (c *Client) HTTPS(ctx context.Context) (app.HTTPS, error) {
	return get[app.HTTPS](ctx, c, "/domain")
}

func (c *Client) SetHTTPS(ctx context.Context, n app.NewHTTPS) (out app.HTTPS, err error) {
	return out, c.Do(ctx, http.MethodPut, "/domain", n, &out)
}

func (c *Client) Company(ctx context.Context) (app.Company, error) {
	return get[app.Company](ctx, c, "/sign-in")
}

func (c *Client) SetCompany(ctx context.Context, n app.NewCompany) (out app.Company, err error) {
	return out, c.Do(ctx, http.MethodPut, "/sign-in", n, &out)
}

func (c *Client) DeleteHTTPS(ctx context.Context) error {
	return c.Do(ctx, http.MethodDelete, "/domain", nil, nil)
}

func (c *Client) Changes(ctx context.Context, x app.AuditAsk) ([]store.Change, error) {
	return get[[]store.Change](ctx, c, with("/audit", "project", x.Project, "user", x.User, "since", x.Since, "until", x.Until, "limit", many(x.Limit)))
}

func (c *Client) Backup(ctx context.Context, password, only string) (*app.Backup, error) {
	res, err := c.send(ctx, http.MethodPost, "/backup", NewBackup{Password: password, Project: only})
	if err != nil {
		return nil, err
	}
	_, said, _ := mime.ParseMediaType(res.Header.Get("Content-Disposition"))
	return &app.Backup{ReadCloser: res.Body, Name: said["filename"], Size: res.ContentLength}, nil
}

func (c *Client) Restore(ctx context.Context, r io.Reader, password, only string) (out app.Restored, err error) {
	return out, c.upload(ctx, "/restore", map[string]string{"password": password, "project": only}, r, &out)
}

// Projects

func (c *Client) Projects(ctx context.Context) ([]app.Project, error) {
	return get[[]app.Project](ctx, c, "/projects")
}

func (c *Client) CreateProject(ctx context.Context, name, dir string) error {
	return c.Do(ctx, http.MethodPost, "/projects", NewProject{Name: name, Dir: dir}, nil)
}

func (c *Client) DeleteProject(ctx context.Context, project string) (string, error) {
	old, err := ask[OldProject](ctx, c, http.MethodDelete, "/projects/"+url.PathEscape(project), nil)
	return old.Dir, err
}

func (c *Client) Settings(ctx context.Context, project string) ([]config.Setting, error) {
	return get[[]config.Setting](ctx, c.In(project), "/settings")
}

func (c *Client) SetSetting(ctx context.Context, project, name, value string) error {
	return c.In(project).put(ctx, "/settings/"+url.PathEscape(name), Value{value})
}

// Hosts

func (c *Client) Hosts(ctx context.Context, project string) ([]app.Host, error) {
	return get[[]app.Host](ctx, c.In(project), "/hosts")
}

func (c *Client) AddHost(ctx context.Context, project string, n app.NewHost) error {
	return c.In(project).Do(ctx, http.MethodPost, "/hosts", n, nil)
}

func (c *Client) Identity(ctx context.Context, project, address string, port int) (remote.Identity, error) {
	return post[remote.Identity](ctx, c.In(project), "/hosts/identity", Server{Address: address, Port: port})
}

func (c *Client) HostIdentity(ctx context.Context, project, host string) (remote.Identity, error) {
	return get[remote.Identity](ctx, c.In(project), "/hosts/"+url.PathEscape(host)+"/identity")
}

func (c *Client) TrustHost(ctx context.Context, project, host, fingerprint string) error {
	return c.In(project).put(ctx, "/hosts/"+url.PathEscape(host)+"/identity", Trust{fingerprint})
}

func (c *Client) TryAccess(ctx context.Context, project string, t app.Try) (*app.Tried, error) {
	return post[*app.Tried](ctx, c.In(project), "/hosts/try", t)
}

// Files

func (c *Client) Tasks(ctx context.Context, project string) ([]app.Task, error) {
	return get[[]app.Task](ctx, c.In(project), "/tasks")
}

func (c *Client) File(ctx context.Context, project, name string) (app.File, error) {
	return get[app.File](ctx, c.In(project), "/files/"+url.PathEscape(name))
}

func (c *Client) SaveFile(ctx context.Context, project, name string, f app.File) (app.File, error) {
	return ask[app.File](ctx, c.In(project), http.MethodPut, "/files/"+url.PathEscape(name), f)
}

func (c *Client) Lint(ctx context.Context, name string, files []string) ([]project.Problem, error) {
	path := "/lint"
	if len(files) > 0 {
		path += "?" + url.Values{"file": files}.Encode()
	}
	return get[[]project.Problem](ctx, c.In(name), path)
}

func (c *Client) Templates(ctx context.Context, name string) ([]project.Template, error) {
	return get[[]project.Template](ctx, c.common(name), "/templates")
}

func (c *Client) Template(ctx context.Context, project, name, as string) (string, error) {
	f, err := get[app.File](ctx, c.common(project), with("/templates/"+url.PathEscape(name), "as", as))
	return f.Text, err
}

func (c *Client) Problems(ctx context.Context, name string, o app.Open) ([]project.Problem, error) {
	return post[[]project.Problem](ctx, c.In(name), "/editor/problems", o)
}

func (c *Client) Complete(ctx context.Context, project string, o app.Open) ([]app.Suggestion, error) {
	return post[[]app.Suggestion](ctx, c.In(project), "/editor/complete", o)
}

func (c *Client) Help(ctx context.Context, project string, o app.Open) (app.Help, error) {
	return post[app.Help](ctx, c.In(project), "/editor/help", o)
}

// Modules

func (c *Client) Modules(ctx context.Context, project string, available bool) ([]app.Module, error) {
	return get[[]app.Module](ctx, c.common(project), with("/modules", "available", yes(available)))
}

func (c *Client) OfficialModules(ctx context.Context, project string, x app.ModuleAsk) ([]app.ModuleChange, error) {
	path := "/modules"
	if x.Update {
		path += "/update"
	}
	return post[[]app.ModuleChange](ctx, c.In(project), path, ModuleNames{x.Names})
}

func (c *Client) ModuleFrom(ctx context.Context, project string, r io.Reader, x app.ModuleAsk, act bool, trust string) (out app.ModuleFile, err error) {
	said := map[string]string{"names": strings.Join(x.Names, ","), "update": yes(x.Update), "install": yes(act), "trust": trust}
	return out, c.In(project).upload(ctx, "/modules/file", said, r, &out)
}

func (c *Client) DisableModule(ctx context.Context, project, name string, disabled bool) error {
	return c.In(project).put(ctx, "/modules/"+url.PathEscape(name), ModuleUse{disabled})
}

func (c *Client) DeleteModule(ctx context.Context, project, name string) error {
	return c.In(project).remove(ctx, "/modules/"+url.PathEscape(name))
}

// Executions

func (c *Client) Plan(ctx context.Context, project string, r app.RunRequest) (app.Reach, error) {
	return post[app.Reach](ctx, c.In(project), "/plan", r)
}

func (c *Client) Start(ctx context.Context, project string, r app.RunRequest) (int64, error) {
	s, err := post[Started](ctx, c.In(project), "/runs", r)
	return s.ID, err
}

func (c *Client) Runs(ctx context.Context, project string, which store.Which, limit int) ([]store.Run, error) {
	return get[[]store.Run](ctx, c.In(project), with("/runs", "task", which.Task, "failed", yes(which.Failed), "limit", many(limit)))
}

func (c *Client) Run(ctx context.Context, project string, id int64) (*store.Run, error) {
	return get[*store.Run](ctx, c.In(project), fmt.Sprintf("/runs/%d", id))
}

func (c *Client) Cancel(ctx context.Context, project string, id int64) error {
	return c.In(project).Do(ctx, http.MethodPost, fmt.Sprintf("/runs/%d/cancel", id), nil, nil)
}

// Approvals

func (c *Client) Approvals(ctx context.Context, project string, state store.Decision, limit int) ([]store.Approval, error) {
	return get[[]store.Approval](ctx, c.In(project), with("/approvals", "state", string(state), "limit", many(limit)))
}

func (c *Client) Approval(ctx context.Context, project string, id int64) (*store.Approval, error) {
	return get[*store.Approval](ctx, c.In(project), fmt.Sprintf("/approvals/%d", id))
}

func (c *Client) CheckApproval(ctx context.Context, project string, id int64) (int64, error) {
	s, err := post[Started](ctx, c.In(project), fmt.Sprintf("/approvals/%d/check", id), nil)
	return s.ID, err
}

func (c *Client) Approve(ctx context.Context, project string, id int64) (int64, error) {
	s, err := post[Started](ctx, c.In(project), fmt.Sprintf("/approvals/%d/approve", id), nil)
	return s.ID, err
}

func (c *Client) Refuse(ctx context.Context, project string, id int64, why string) error {
	return c.In(project).Do(ctx, http.MethodPost, fmt.Sprintf("/approvals/%d/refuse", id), Reason{why}, nil)
}

// Schedules

func (c *Client) Schedules(ctx context.Context, project string) ([]store.Schedule, error) {
	return get[[]store.Schedule](ctx, c.In(project), "/schedules")
}

func (c *Client) SaveSchedule(ctx context.Context, project string, x store.Schedule, reason string, create bool) (int64, error) {
	method, path := http.MethodPut, "/schedules/"+url.PathEscape(x.Name)
	if create {
		method, path = http.MethodPost, "/schedules"
	}
	a, err := ask[Asked](ctx, c.In(project), method, path,
		Schedule{Name: x.Name, Task: x.Task, Hosts: x.Hosts, Vars: x.Vars, When: x.When, Paused: x.Paused, Reason: reason})
	return a.Approval, err
}

func (c *Client) DeleteSchedule(ctx context.Context, project, name string) error {
	return c.In(project).remove(ctx, "/schedules/"+url.PathEscape(name))
}

// The vault

func (c *Client) VaultStatus(ctx context.Context) (vault.Status, error) {
	return get[vault.Status](ctx, c, "/vault")
}

func (c *Client) CreateVault(ctx context.Context, password string) error {
	return c.Do(ctx, http.MethodPost, "/vault", Password{password}, nil)
}

func (c *Client) OpenVault(ctx context.Context, password string) error {
	return c.Do(ctx, http.MethodPost, "/vault/open", Password{password}, nil)
}

func (c *Client) CloseVault(ctx context.Context) error {
	return c.Do(ctx, http.MethodPost, "/vault/close", nil, nil)
}

func (c *Client) ChangePassword(ctx context.Context, password string) error {
	return c.put(ctx, "/vault/password", Password{password})
}

func (c *Client) SuggestPassword(ctx context.Context) (string, error) {
	p, err := get[Password](ctx, c, "/vault/suggestion")
	return p.Password, err
}

func (c *Client) Secrets(ctx context.Context, project string) ([]app.SecretView, error) {
	return get[[]app.SecretView](ctx, c.In(project), "/secrets")
}

func (c *Client) Secret(ctx context.Context, project, name string) (*app.SecretView, error) {
	return get[*app.SecretView](ctx, c.In(project), "/secrets/"+url.PathEscape(name))
}

func (c *Client) SaveSecret(ctx context.Context, project, name string, e app.SecretEdit) (*app.SecretView, error) {
	return ask[*app.SecretView](ctx, c.In(project), http.MethodPut, "/secrets/"+url.PathEscape(name), e)
}

func (c *Client) DeleteSecret(ctx context.Context, project, name string, even bool) error {
	return c.In(project).remove(ctx, with("/secrets/"+url.PathEscape(name), "force", yes(even)))
}

// People

func (c *Client) Users(ctx context.Context) ([]store.User, error) {
	return get[[]store.User](ctx, c, "/users")
}

func (c *Client) AddUser(ctx context.Context, u store.User) (app.Invitation, error) {
	return post[app.Invitation](ctx, c, "/users", User{Name: u.Name, FullName: u.FullName, Email: u.Email, Access: u.Access})
}

func (c *Client) EditUser(ctx context.Context, u store.User) error {
	return c.put(ctx, "/users/"+url.PathEscape(u.Name), UserAccess{u.Access})
}

func (c *Client) EditProfile(ctx context.Context, name string, p store.Profile) error {
	return c.put(ctx, "/users/"+url.PathEscape(name)+"/profile", p)
}

func (c *Client) Names(ctx context.Context) (map[string]string, error) {
	return get[map[string]string](ctx, c, "/users/names")
}

func (c *Client) Invite(ctx context.Context, name string) (app.Invitation, error) {
	return post[app.Invitation](ctx, c, "/users/"+url.PathEscape(name)+"/invitation", nil)
}

func (c *Client) DeleteUser(ctx context.Context, name string) error {
	return c.remove(ctx, "/users/"+url.PathEscape(name))
}

func (c *Client) Keys(ctx context.Context) ([]store.Key, error) {
	return get[[]store.Key](ctx, c, "/api-keys")
}

func (c *Client) AddKey(ctx context.Context, name string, readOnly bool) (string, error) {
	t, err := post[Token](ctx, c, "/api-keys", NewKey{Name: name, ReadOnly: readOnly})
	return t.Token, err
}

func (c *Client) DeleteKey(ctx context.Context, id int64) error {
	return c.remove(ctx, fmt.Sprintf("/api-keys/%d", id))
}
