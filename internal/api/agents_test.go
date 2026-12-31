package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/store"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
)

const back = "http://127.0.0.1:4321/callback"

var verifier = strings.Repeat("v", 50)

// visitor is an agent on its way in, with a browser that follows nothing.
type visitor struct {
	t      *testing.T
	base   string
	client string
}

func (v visitor) send(method, path, kind, body string, headers ...string) (int, http.Header, map[string]any) {
	v.t.Helper()
	req, err := http.NewRequestWithContext(v.t.Context(), method, v.base+path, strings.NewReader(body))
	if err != nil {
		v.t.Fatal(err)
	}
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := (&http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if err != nil {
		v.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	out := map[string]any{}
	_ = json.Unmarshal(b, &out)
	return res.StatusCode, res.Header, out
}

func (v visitor) authorize(change ...string) *url.URL {
	v.t.Helper()
	sum := sha256.Sum256([]byte(verifier))
	q := url.Values{"client_id": {v.client}, "redirect_uri": {back}, "response_type": {"code"}, "state": {"s"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"}, "resource": {v.base + mcpPath}}
	for i := 0; i < len(change); i += 2 {
		q.Set(change[i], change[i+1])
	}
	code, h, _ := v.send(http.MethodGet, "/oauth/authorize?"+q.Encode(), "", "")
	if code != http.StatusFound {
		v.t.Fatalf("authorize: %d", code)
	}
	to, err := url.Parse(h.Get("Location"))
	if err != nil {
		v.t.Fatal(err)
	}
	return to
}

// allow is the whole way until the code.
func (v visitor) allow(person *Client, in AgentAnswer) url.Values {
	v.t.Helper()
	id := v.authorize().Query().Get("request")
	var to AgentBack
	if err := person.Do(v.t.Context(), http.MethodPost, "/oauth/requests/"+id, in, &to); err != nil {
		v.t.Fatal(err)
	}
	u, _ := url.Parse(to.Redirect)
	if u.Host != "127.0.0.1:4321" || u.Query().Get("state") != "s" {
		v.t.Fatalf("goes back to %s", to.Redirect)
	}
	return u.Query()
}

func (v visitor) token(form ...string) (int, map[string]any) {
	v.t.Helper()
	f := url.Values{"client_id": {v.client}}
	for i := 0; i < len(form); i += 2 {
		f.Set(form[i], form[i+1])
	}
	code, _, out := v.send(http.MethodPost, "/oauth/token", "application/x-www-form-urlencoded", f.Encode())
	return code, out
}

func (v visitor) enter(person *Client, in AgentAnswer) (key, renew string) {
	v.t.Helper()
	code, out := v.token("grant_type", "authorization_code", "code", v.allow(person, in).Get("code"), "code_verifier", verifier, "redirect_uri", back)
	if code != http.StatusOK {
		v.t.Fatalf("token: %d %v", code, out)
	}
	return out["access_token"].(string), out["refresh_token"].(string)
}

type carries struct{ key string }

func (c carries) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.key)
	return http.DefaultTransport.RoundTrip(r)
}

func (v visitor) use(key string) (*mcp.ClientSession, error) {
	return mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(v.t.Context(),
		&mcp.StreamableClientTransport{Endpoint: v.base + mcpPath, HTTPClient: &http.Client{Transport: carries{key}}, DisableStandaloneSSE: true}, nil)
}

func agentServer(t *testing.T, central bool) (h *app.Home, owner *Client, v visitor) {
	t.Helper()
	h = openHome(t, newProject(t), "")
	srv := httptest.NewServer(Serve(h, Network{Token: "the-owner", Version: "v9", Central: central, Log: slog.New(slog.DiscardHandler)}))
	t.Cleanup(srv.Close)
	v = visitor{t: t, base: srv.URL}
	if central {
		code, _, out := v.send(http.MethodPost, "/oauth/register", "application/json", `{"client_name":"Claude \u001b[31mCode","redirect_uris":["http://127.0.0.1/callback"],"grant_types":["authorization_code"]}`)
		if code != http.StatusCreated {
			t.Fatalf("register: %d %v", code, out)
		}
		v.client = out["client_id"].(string)
		// The port of the browser is another one each time.
		v.t = t
	}
	return h, as(srv.URL, "the-owner"), v
}

func person(t *testing.T, owner *Client, name string, role app.Role) *Client {
	t.Helper()
	var out Token
	if err := owner.Do(t.Context(), http.MethodPost, "/users", User{Name: name, Access: can(role)}, &out); err != nil {
		t.Fatal(err)
	}
	return as(owner.Base, out.Token)
}

func call(t *testing.T, s *mcp.ClientSession, tool string, in map[string]any) (string, bool) {
	t.Helper()
	res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: in})
	if err != nil {
		t.Fatalf("%s: %v", tool, err)
	}
	return res.Content[0].(*mcp.TextContent).Text, !res.IsError
}

func names(t *testing.T, s *mcp.ClientSession) (out []string) {
	t.Helper()
	all, err := s.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range all.Tools {
		out = append(out, one.Name)
	}
	return out
}

func TestAgentFindsTheWay(t *testing.T) {
	_, _, v := agentServer(t, true)
	code, h, _ := v.send(http.MethodPost, mcpPath, "application/json", `{}`)
	if code != http.StatusUnauthorized || !strings.Contains(h.Get("WWW-Authenticate"), v.base+resourceAt+mcpPath) {
		t.Errorf("%d %s", code, h.Get("WWW-Authenticate"))
	}
	for _, path := range []string{resourceAt, resourceAt + mcpPath} {
		if code, _, out := v.send(http.MethodGet, path, "", ""); code != 200 || out["resource"] != v.base+mcpPath {
			t.Errorf("%s: %d %v", path, code, out)
		}
	}
	if _, _, out := v.send(http.MethodGet, serverAt, "", ""); out["issuer"] != v.base || out["token_endpoint"] != v.base+"/oauth/token" {
		t.Error(out)
	}
	if code, _, _ := v.send(http.MethodPost, mcpPath, "application/json", `{}`, "Origin", "https://evil.example.com", "Authorization", "Bearer the-owner"); code != http.StatusForbidden {
		t.Errorf("a page of another site: %d", code)
	}
}

// The client of the official library does the whole way alone.
func TestAgentOfficialClient(t *testing.T) {
	_, owner, v := agentServer(t, true)
	way, err := auth.NewAuthorizationCodeHandler(&auth.AuthorizationCodeHandlerConfig{
		RedirectURL: back,
		DynamicClientRegistrationConfig: &auth.DynamicClientRegistrationConfig{Metadata: &oauthex.ClientRegistrationMetadata{
			ClientName: "official", RedirectURIs: []string{back}, GrantTypes: []string{"authorization_code", "refresh_token"}, ResponseTypes: []string{"code"}, TokenEndpointAuthMethod: "none",
		}},
		AuthorizationCodeFetcher: func(ctx context.Context, a *auth.AuthorizationArgs) (*auth.AuthorizationResult, error) {
			_, h, _ := v.send(http.MethodGet, strings.TrimPrefix(a.URL, v.base), "", "")
			u, err := url.Parse(h.Get("Location"))
			if err != nil {
				return nil, err
			}
			var to AgentBack
			if err := owner.Do(ctx, http.MethodPost, "/oauth/requests/"+u.Query().Get("request"), AgentAnswer{Approve: true}, &to); err != nil {
				return nil, err
			}
			if u, err = url.Parse(to.Redirect); err != nil {
				return nil, err
			}
			q := u.Query()
			return &auth.AuthorizationResult{Code: q.Get("code"), State: q.Get("state"), Iss: q.Get("iss")}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: v.base + mcpPath, OAuthHandler: way}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if out, ok := call(t, s, "list_projects", nil); !ok || !strings.Contains(out, `"p"`) {
		t.Error(out)
	}
}

func TestAgentToolBreaks(t *testing.T) {
	broken := tools{need: NeedNothing, open: func(context.Context, string, Need, func(context.Context, Desk) error) error { panic("a password") }}
	if out, err := answer(t.Context(), broken, nil, &jsonschema.Schema{}, func(context.Context, Desk, struct{}) (any, error) { return nil, nil }); err == nil || out != "" || strings.Contains(err.Error(), "password") {
		t.Errorf("%q %v", out, err)
	}
}

func TestAgentComesIn(t *testing.T) {
	h, owner, v := agentServer(t, true)
	maria := person(t, owner, "maria", app.Admin)

	id := v.authorize().Query().Get("request")
	var r AgentRequest
	if err := maria.Do(t.Context(), http.MethodGet, "/oauth/requests/"+id, nil, &r); err != nil || r.Name != "Claude [31mCode" || r.Address != "127.0.0.1:4321" || !r.Here || r.Most != app.Admin {
		t.Fatalf("%+v %v", r, err)
	}
	if err := as(v.base, "").Do(t.Context(), http.MethodPost, "/oauth/requests/"+id, AgentAnswer{Approve: true}, nil); err == nil {
		t.Error("nobody can answer")
	}
	if q := v.allow(maria, AgentAnswer{}); q.Get("error") != "access_denied" || q.Get("code") != "" {
		t.Errorf("refused: %v", q)
	}

	key, renew := v.enter(maria, AgentAnswer{Approve: true})
	s, err := v.use(key)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if out, ok := call(t, s, "list_hosts", nil); !ok || !strings.Contains(out, `"project":"p"`) { // the only one there is
		t.Errorf("%v %s", ok, out)
	}
	if out, ok := call(t, s, "save_file", map[string]any{"file": "tasks/site.yaml", "text": "- name: site\n  hosts: a\n  steps:\n    - name: say\n      run: echo hi\n"}); !ok {
		t.Error(out)
	}
	if out, ok := call(t, s, "guide", map[string]any{"name": "tasks"}); !ok {
		t.Error("a guide is of no project:", out)
	}
	// It opens nothing else, and neither does what renews it.
	for _, one := range []string{key, renew} {
		if err := as(v.base, one).Do(t.Context(), http.MethodGet, "/projects", nil, nil); err == nil {
			t.Error("the key of an agent opened the API")
		}
		if err := as(v.base, one).Do(t.Context(), http.MethodPost, "/auth/login", SignIn{Token: one}, nil); err == nil {
			t.Error("the key of an agent opened a browser")
		}
	}
	if _, err := v.use(renew); err == nil {
		t.Error("what renews is not a key")
	}
	// The person sees it, and takes it back.
	keys, err := h.Store.Keys(t.Context(), "maria")
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(keys, func(k store.Key) bool { return k.Agent })
	if i < 0 || !strings.HasPrefix(keys[i].Name, "agent_claude") {
		t.Fatalf("%+v", keys)
	}
	if err := h.Store.DeleteKey(t.Context(), "maria", keys[i].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := v.use(key); err == nil {
		t.Error("it still comes in")
	}
	if code, _ := v.token("grant_type", "refresh_token", "refresh_token", renew); code != http.StatusBadRequest {
		t.Errorf("renewed after it was taken back: %d", code)
	}
}

func TestAgentSaysWhichProject(t *testing.T) {
	_, owner, v := agentServer(t, true)
	key, _ := v.enter(owner, AgentAnswer{Approve: true})
	s, err := v.use(key)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if out, ok := call(t, s, "create_project", map[string]any{"name": "second"}); !ok {
		t.Error(out)
	}
	if out, ok := call(t, s, "list_hosts", nil); ok || !strings.Contains(out, "p, second") {
		t.Errorf("with two, it has to say which: %v %s", ok, out)
	}
	if out, ok := call(t, s, "list_hosts", map[string]any{"project": "second"}); !ok {
		t.Error(out)
	}
}

func TestAgentCodeOnce(t *testing.T) {
	_, owner, v := agentServer(t, true)
	take := func(code string, more ...string) (int, map[string]any) {
		return v.token(append([]string{"grant_type", "authorization_code", "code", code, "code_verifier", verifier, "redirect_uri", back}, more...)...)
	}
	for name, more := range map[string][]string{
		"another verifier": {"code_verifier", strings.Repeat("x", 50)},
		"another address":  {"redirect_uri", "http://127.0.0.1:1/callback"},
		"another agent":    {"client_id", "x"},
	} {
		code := v.allow(owner, AgentAnswer{Approve: true}).Get("code")
		if got, _ := take(code, more...); got != http.StatusBadRequest {
			t.Errorf("%s: %d", name, got)
		}
		if got, _ := take(code); got != http.StatusBadRequest {
			t.Errorf("%s, and then right: %d", name, got)
		}
	}
	code := v.allow(owner, AgentAnswer{Approve: true}).Get("code")
	_, out := take(code)
	key := out["access_token"].(string)
	if got, _ := take(code); got != http.StatusBadRequest {
		t.Errorf("twice: %d", got)
	}
	if _, err := v.use(key); err == nil {
		t.Error("a code that came twice was stolen: its key has to end")
	}
}

func TestAgentRenews(t *testing.T) {
	_, owner, v := agentServer(t, true)
	key, renew := v.enter(owner, AgentAnswer{Approve: true, ReadOnly: true})
	if code, _ := v.token("grant_type", "refresh_token", "refresh_token", renew, "client_id", "x"); code != http.StatusBadRequest {
		t.Errorf("another agent: %d", code)
	}
	code, out := v.token("grant_type", "refresh_token", "refresh_token", renew)
	if code != http.StatusOK {
		t.Fatal(code, out)
	}
	next := out["access_token"].(string)
	if _, err := v.use(key); err == nil {
		t.Error("the old key still opens")
	}
	s, err := v.use(next)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(names(t, s), "run_command") {
		t.Error("it was read-only before it was renewed")
	}
	s.Close()
	if code, _ := v.token("grant_type", "refresh_token", "refresh_token", renew); code != http.StatusBadRequest {
		t.Errorf("an old one: %d", code)
	}
	if _, err := v.use(next); err == nil {
		t.Error("an old one that comes back ends all")
	}
}

func TestAgentGoesNoFurther(t *testing.T) {
	h, owner, v := agentServer(t, true)
	write := map[string]any{"file": "tasks/x.yaml", "text": "- name: x\n  hosts: a\n  steps:\n    - name: say\n      run: echo hi\n"}
	run := map[string]any{"command": "id", "hosts": []string{"a"}}
	denied := func(who string, s *mcp.ClientSession) {
		t.Helper()
		for tool, in := range map[string]map[string]any{"save_file": write, "run_command": run, "list_secrets": nil, "change_setting": {"name": "agents", "value": "admin"}} {
			if out, ok := call(t, s, tool, in); ok || !strings.Contains(out, "not allowed") {
				t.Errorf("%s used %s: %s", who, tool, out)
			}
		}
	}
	key, _ := v.enter(person(t, owner, "ana", app.Viewer), AgentAnswer{Approve: true})
	s, err := v.use(key)
	if err != nil {
		t.Fatal(err)
	}
	denied("a viewer", s)

	// The limit of the admin is also for the keys that were already given.
	key, _ = v.enter(owner, AgentAnswer{Approve: true})
	set := func(most string) {
		t.Helper()
		if err := h.SetSetting(t.Context(), config.Agents, most); err != nil {
			t.Fatal(err)
		}
	}
	set("operator")
	if s, err = v.use(key); err != nil {
		t.Fatal(err)
	}
	denied("the owner, up to operator", s)
	set("viewer")
	if s, err = v.use(key); err != nil {
		t.Fatal(err)
	}
	if all := names(t, s); slices.Contains(all, "run_task") || slices.Contains(all, "save_file") || !slices.Contains(all, "list_tasks") {
		t.Error(all)
	}
	set(config.Off)
	if _, err := v.use(key); err == nil {
		t.Error("with off, none comes in")
	}
	if code, _, out := v.send(http.MethodGet, serverAt, "", ""); code != http.StatusNotFound {
		t.Error(code, out)
	}
}

func TestAgentAsksWrong(t *testing.T) {
	_, owner, v := agentServer(t, true)
	// What is wrong is never sent to an address that nobody said before.
	for _, change := range [][]string{{"client_id", "x"}, {"redirect_uri", "https://evil.example.com/callback"}, {"redirect_uri", "http://127.0.0.1:1/other"}, {"redirect_uri", "http://localhost/callback"}} {
		if to := v.authorize(change...); to.Host != "" || to.Path != "/oauth-consent" || to.Query().Get("error") == "" {
			t.Errorf("%v: %s", change, to)
		}
	}
	for _, change := range [][]string{{"code_challenge_method", "plain"}, {"code_challenge", "x"}, {"response_type", "token"}, {"resource", "https://other.example.com/api/v1/mcp"}} {
		if to := v.authorize(change...); to.Host != "127.0.0.1:4321" || to.Query().Get("error") == "" || to.Query().Get("state") != "s" {
			t.Errorf("%v: %s", change, to)
		}
	}
	for _, to := range []string{"http://example.com/x", "javascript:alert(1)", "https://user@example.com/", "https://x.com/#a", "", "file:///etc/passwd", "http://127.0.0.1.example.com/"} {
		in, _ := json.Marshal(map[string]any{"redirect_uris": []string{to}})
		if code, _, _ := v.send(http.MethodPost, "/oauth/register", "application/json", string(in)); code != http.StatusBadRequest {
			t.Errorf("registered with %q: %d", to, code)
		}
	}
	var looks Token
	if err := owner.Do(t.Context(), http.MethodPost, "/api-keys", NewKey{Name: "looks", ReadOnly: true}, &looks); err != nil {
		t.Fatal(err)
	}
	id := v.authorize().Query().Get("request")
	if err := as(v.base, looks.Token).Do(t.Context(), http.MethodPost, "/oauth/requests/"+id, AgentAnswer{Approve: true}, nil); err == nil {
		t.Error("a read-only key let an agent in")
	}
}

func TestAgentTooFast(t *testing.T) {
	_, _, v := agentServer(t, true)
	for range 40 {
		if code, _ := v.token("grant_type", "refresh_token", "refresh_token", "x"); code == http.StatusTooManyRequests {
			return
		}
	}
	t.Error("nothing stops who tries again and again")
}

func TestAgentOnlyInServer(t *testing.T) {
	_, _, v := agentServer(t, false)
	for _, path := range []string{mcpPath, "/oauth/register", "/oauth/token"} {
		if code, _, _ := v.send(http.MethodPost, path, "application/json", `{}`, "Authorization", "Bearer the-owner"); code != http.StatusConflict {
			t.Errorf("%s: %d", path, code)
		}
	}
}

func TestForgetAgents(t *testing.T) {
	h, owner, v := agentServer(t, true)
	v.enter(owner, AgentAnswer{Approve: true})
	if err := h.Store.ForgetAgents(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n, err := h.Store.Agents(t.Context()); err != nil || n != 1 {
		t.Error("one that is in use was forgotten:", n, err)
	}
}
