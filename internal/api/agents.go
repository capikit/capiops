package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/time/rate"
)

// An AI agent comes in to a server as the authorization of the Model Context
// Protocol says (2025-06-18), as in capibox and capiflow. It is OAuth 2.1 with
// PKCE: the agent gets a 401 of /api/v1/mcp, finds in it where to ask, says its
// name (RFC 7591), and opens the browser in a page where a person who is signed
// in lets it in. Then it changes a code for a key. Nobody copies a key by hand.

const (
	mcpPath    = root + "/mcp"
	resourceAt = "/.well-known/oauth-protected-resource"
	serverAt   = "/.well-known/oauth-authorization-server"

	askTime  = 10 * time.Minute // for the person to answer
	codeTime = 90 * time.Second // for the agent to come back
	askMost  = 200              // that wait at the same time
	mostKept = 1000             // agents
)

// asking is an agent that waits for an answer.
type asking struct {
	agent               store.Agent
	to, state, question string
	ends                time.Time
}

// allowed is what an agent takes with its code.
type allowed struct {
	asking
	by       app.Who
	readOnly bool
	used     bool
	grant    string
	forget   time.Time
}

// agents are the ones on their way in. It lasts minutes, so it is in memory.
type agents struct {
	mu    sync.Mutex
	asked map[string]*asking
	codes map[string]*allowed // by hash
	hurry map[string]*rate.Limiter
	swept time.Time
}

func newAgents() *agents {
	return &agents{asked: map[string]*asking{}, codes: map[string]*allowed{}, hurry: map[string]*rate.Limiter{}}
}

// clean is always called with the lock.
func (a *agents) clean() {
	now := time.Now()
	for id, x := range a.asked {
		if now.After(x.ends) {
			delete(a.asked, id)
		}
	}
	for id, x := range a.codes {
		if now.After(x.forget) {
			delete(a.codes, id)
		}
	}
}

// calm says whether an address is not asking too much: these routes are for who
// has no key yet.
func (a *agents) calm(r *http.Request) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	from := hostOf(r.RemoteAddr)
	if len(a.hurry) > 10000 {
		clear(a.hurry)
	}
	if a.hurry[from] == nil {
		a.hurry[from] = rate.NewLimiter(rate.Every(time.Second), 30)
	}
	return a.hurry[from].Allow()
}

// forget cleans the database, at most once an hour.
func (s *server) forget(ctx context.Context) error {
	s.agents.mu.Lock()
	due := time.Since(s.agents.swept) > time.Hour
	if due {
		s.agents.swept = time.Now()
	}
	s.agents.mu.Unlock()
	if !due {
		return nil
	}
	return s.home.Store.ForgetAgents(ctx)
}

// origin is how this server is called from there. It goes only in the answer to
// who asked.
func origin(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	if u, err := url.Parse("http://" + r.Host); err != nil || u.Host != r.Host || r.Host == "" || u.Path != "" || u.User != nil {
		return scheme + "://localhost"
	}
	return scheme + "://" + strings.ToLower(r.Host)
}

// goodPlace takes the addresses where the browser can go back to: a program in
// the computer of the person, or a site with HTTPS.
func goodPlace(raw string) (*url.URL, bool) {
	if raw == "" || len(raw) > 2000 || strings.ContainsAny(raw, "#\\ \t\r\n") {
		return nil, false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" || u.User != nil || u.Hostname() == "" {
		return nil, false
	}
	return u, u.Scheme == "https" || atHome(u)
}

func atHome(u *url.URL) bool {
	return u.Scheme == "http" && slices.Contains([]string{"127.0.0.1", "::1", "localhost"}, u.Hostname())
}

// samePlace compares an address with one that the agent said before. A program
// in the computer of the person takes the port that is free (RFC 8252).
func samePlace(said, now string) bool {
	if said == now {
		return true
	}
	a, ok := goodPlace(said)
	b, good := goodPlace(now)
	return ok && good && atHome(a) && atHome(b) && a.Hostname() == b.Hostname() && a.EscapedPath() == b.EscapedPath() && a.RawQuery == b.RawQuery
}

// sameResource compares what the agent wants to use with this MCP.
func sameResource(asked string, r *http.Request) bool {
	if asked == "" {
		return true
	}
	plain := func(raw string) string {
		u, err := url.Parse(raw)
		if err != nil || u.Fragment != "" || u.User != nil {
			return ""
		}
		host, port := strings.ToLower(u.Hostname()), u.Port()
		if u.Scheme == "https" && port == "443" || u.Scheme == "http" && port == "80" {
			port = ""
		}
		return strings.ToLower(u.Scheme) + "://" + net.JoinHostPort(host, port) + strings.TrimSuffix(u.EscapedPath(), "/") + "?" + u.RawQuery
	}
	return plain(asked) == plain(origin(r)+mcpPath)
}

func withQuery(to string, pairs ...string) string {
	u, err := url.Parse(to)
	if err != nil {
		return ""
	}
	q := u.Query()
	for i := 0; i+1 < len(pairs); i += 2 {
		q.Set(pairs[i], pairs[i+1])
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// unreserved is the form of the two sides of PKCE (RFC 7636).
func unreserved(s string) bool {
	return len(s) >= 43 && len(s) <= 128 && !strings.ContainsFunc(s, func(c rune) bool {
		return !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~", c))
	})
}

func answersTo(verifier, question string) bool {
	sum := sha256.Sum256([]byte(verifier))
	return unreserved(verifier) && subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(sum[:])), []byte(question)) == 1
}

// refuse is an error in the form of OAuth.
func refuse(w http.ResponseWriter, status int, code, message string) {
	reply(w, status, map[string]string{"error": code, "error_description": message})
}

// agentsOpen adds the MCP and the routes for an agent that has no key yet.
func (s *server) agentsOpen(r chi.Router, version string, of func(context.Context, []byte) (app.Who, error)) {
	// Only a server has them, and only if the admin takes agents.
	open := func(do func(w http.ResponseWriter, r *http.Request, most app.Role)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			most, err := s.home.MostOfAgents()
			switch {
			case !s.central:
				reply(w, http.StatusConflict, errNotCentral)
			case err != nil:
				s.fail(w, r, err)
			case most == "":
				reply(w, http.StatusNotFound, errNoAgents)
			default:
				do(w, r, most)
			}
		}
	}
	calm := func(do http.HandlerFunc) http.HandlerFunc {
		return open(func(w http.ResponseWriter, r *http.Request, _ app.Role) {
			if !s.agents.calm(r) {
				refuse(w, http.StatusTooManyRequests, "slow_down", "too many requests: wait a minute")
				return
			}
			do(w, r)
		})
	}
	resource := open(func(w http.ResponseWriter, r *http.Request, _ app.Role) {
		w.Header().Set("Access-Control-Allow-Origin", "*") // nothing here is a secret
		reply(w, http.StatusOK, map[string]any{
			"resource": origin(r) + mcpPath, "resource_name": "capiops", "authorization_servers": []string{origin(r)},
			"scopes_supported": []string{"mcp"}, "bearer_methods_supported": []string{"header"},
		})
	})
	r.Get(resourceAt, resource)
	r.Get(resourceAt+mcpPath, resource)
	r.Get(serverAt, open(func(w http.ResponseWriter, r *http.Request, _ app.Role) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		at := origin(r)
		reply(w, http.StatusOK, map[string]any{
			"issuer": at, "authorization_endpoint": at + "/oauth/authorize", "token_endpoint": at + "/oauth/token", "registration_endpoint": at + "/oauth/register",
			"response_types_supported": []string{"code"}, "response_modes_supported": []string{"query"},
			"grant_types_supported":            []string{"authorization_code", "refresh_token"},
			"code_challenge_methods_supported": []string{"S256"}, "token_endpoint_auth_methods_supported": []string{"none"},
			"scopes_supported": []string{"mcp"}, "authorization_response_iss_parameter_supported": true,
		})
	}))
	r.Post("/oauth/register", calm(s.register))
	r.Get("/oauth/authorize", calm(s.authorize))
	r.Post("/oauth/token", calm(s.token))
	r.HandleFunc(mcpPath, open(func(w http.ResponseWriter, r *http.Request, most app.Role) { s.agent(w, r, version, most, of) }))
}

var errNoAgents = Error{Message: "this server takes no AI agent: its admin can change that in the setting agents", Code: "no_agents"}

// register keeps the name of an agent and where it takes its answers.
func (s *server) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Redirects []string `json:"redirect_uris"`
		Name      string   `json:"client_name"`
		Method    string   `json:"token_endpoint_auth_method"`
	}
	bad := func(message string) { refuse(w, http.StatusBadRequest, "invalid_client_metadata", message) }
	// The other fields of the standard do not matter here.
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		bad("send the metadata of the client as JSON")
		return
	}
	if in.Method != "" && in.Method != "none" {
		bad("token_endpoint_auth_method has to be none")
		return
	}
	good := len(in.Redirects) > 0 && len(in.Redirects) <= 10
	for _, to := range in.Redirects {
		_, ok := goodPlace(to)
		good = good && ok
	}
	if !good {
		refuse(w, http.StatusBadRequest, "invalid_redirect_uri", "redirect_uris has one to ten addresses, of this computer (http://127.0.0.1, http://localhost) or with https")
		return
	}
	ctx := r.Context()
	if err := s.forget(ctx); err != nil {
		s.fail(w, r, err)
		return
	}
	if n, err := s.home.Store.Agents(ctx); err != nil || n >= mostKept {
		if err != nil {
			s.fail(w, r, err)
			return
		}
		refuse(w, http.StatusServiceUnavailable, "temporarily_unavailable", "too many agents asked to come in: try again tomorrow")
		return
	}
	a := store.Agent{ID: rand.Text(), Name: "an AI agent", Redirects: in.Redirects}
	if strings.TrimSpace(in.Name) != "" {
		a.Name = printable(in.Name)
	}
	if err := s.home.Store.AddAgent(ctx, a); err != nil {
		s.fail(w, r, err)
		return
	}
	reply(w, http.StatusCreated, map[string]any{
		"client_id": a.ID, "client_id_issued_at": time.Now().Unix(), "client_name": a.Name, "redirect_uris": a.Redirects,
		"grant_types": []string{"authorization_code", "refresh_token"}, "response_types": []string{"code"}, "token_endpoint_auth_method": "none",
	})
}

// authorize sends the browser to the page where the person answers. Until the
// agent and its address are known, what is wrong is said there, and never sent
// to the address that came.
func (s *server) authorize(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	q := r.URL.Query()
	a, err := s.home.Store.Agent(r.Context(), q.Get("client_id"))
	if errors.Is(err, store.ErrNotFound) {
		http.Redirect(w, r, "/oauth-consent?error=agent", http.StatusFound)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	to := q.Get("redirect_uri")
	if to == "" && len(a.Redirects) == 1 {
		to = a.Redirects[0]
	}
	if !slices.ContainsFunc(a.Redirects, func(said string) bool { return samePlace(said, to) }) {
		http.Redirect(w, r, "/oauth-consent?error=address", http.StatusFound)
		return
	}
	state := q.Get("state")
	back := func(code, message string) {
		http.Redirect(w, r, withQuery(to, "error", code, "error_description", message, "state", state, "iss", origin(r)), http.StatusFound)
	}
	switch {
	case len(state) > 1024:
		back("invalid_request", "state is too long")
		return
	case q.Get("response_type") != "code":
		back("unsupported_response_type", "response_type has to be code")
		return
	case q.Get("code_challenge_method") != "S256" || !unreserved(q.Get("code_challenge")):
		back("invalid_request", "PKCE is needed: code_challenge, with code_challenge_method S256")
		return
	case !sameResource(q.Get("resource"), r):
		back("invalid_target", "resource has to be "+origin(r)+mcpPath)
		return
	}
	s.agents.mu.Lock()
	defer s.agents.mu.Unlock()
	s.agents.clean()
	if len(s.agents.asked) >= askMost {
		back("temporarily_unavailable", "too many agents wait for an answer: try again in some minutes")
		return
	}
	id := rand.Text()
	s.agents.asked[id] = &asking{agent: *a, to: to, state: state, question: q.Get("code_challenge"), ends: time.Now().Add(askTime)}
	http.Redirect(w, r, "/oauth-consent?request="+id, http.StatusFound)
}

// AgentRequest is what the person sees before answering.
type AgentRequest struct {
	Name    string    `json:"name"`    // nobody checked it
	Address string    `json:"address"` // where the answer goes
	Here    bool      `json:"here"`    // that is a program in the computer of the person
	Most    app.Role  `json:"most"`    // of the settings
	Expires time.Time `json:"expires"`
}

type AgentAnswer struct {
	Approve  bool `json:"approve"`
	ReadOnly bool `json:"read_only,omitempty"`
}

// AgentBack is where the browser goes with the answer.
type AgentBack struct {
	Redirect string `json:"redirect"`
}

// agentsInside are the routes for the person who answers.
func (s *server) agentsInside() {
	s.on("GET /oauth/requests/{id}", func(r *http.Request) (any, error) {
		most, err := s.home.MostOfAgents()
		if err != nil {
			return nil, err
		}
		s.agents.mu.Lock()
		defer s.agents.mu.Unlock()
		s.agents.clean()
		x := s.agents.asked[param(r, "id")]
		if x == nil {
			return nil, errNoRequest
		}
		u, err := url.Parse(x.to)
		if err != nil {
			return nil, err
		}
		return AgentRequest{Name: x.agent.Name, Address: u.Host, Here: atHome(u), Most: most, Expires: x.ends}, nil
	})
	s.on("POST /oauth/requests/{id}", func(r *http.Request) (any, error) {
		var in AgentAnswer
		if err := read(r, &in); err != nil {
			return nil, err
		}
		s.agents.mu.Lock()
		defer s.agents.mu.Unlock()
		s.agents.clean()
		x := s.agents.asked[param(r, "id")]
		if x == nil {
			return nil, errNoRequest
		}
		delete(s.agents.asked, param(r, "id")) // one answer for each time
		if !in.Approve {
			return AgentBack{withQuery(x.to, "error", "access_denied", "error_description", "the person refused", "state", x.state, "iss", origin(r))}, nil
		}
		u, err := url.Parse(x.to)
		if err != nil {
			return nil, err
		}
		if err := s.home.AllowAgent(r.Context(), x.agent.Name, u.Host, in.ReadOnly); err != nil {
			return nil, errors.New("the agent was not let in: it could not be written in the audit")
		}
		code := rand.Text() + rand.Text()
		given := &allowed{asking: *x, by: caller(r), readOnly: in.ReadOnly, grant: rand.Text(), forget: time.Now().Add(askTime)}
		given.ends = time.Now().Add(codeTime)
		s.agents.codes[string(app.Hash(code))] = given
		return AgentBack{withQuery(x.to, "code", code, "state", x.state, "iss", origin(r))}, nil
	})
}

// token changes a code, or what renews, for a key.
func (s *server) token(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		refuse(w, http.StatusBadRequest, "invalid_request", "send a form")
		return
	}
	f := r.PostForm // never what is in the address
	if !sameResource(f.Get("resource"), r) {
		refuse(w, http.StatusBadRequest, "invalid_target", "resource has to be "+origin(r)+mcpPath)
		return
	}
	if err := s.forget(r.Context()); err != nil {
		s.fail(w, r, err)
		return
	}
	var keys app.AgentKeys
	var err error
	switch f.Get("grant_type") {
	case "authorization_code":
		keys, err = s.takeCode(r.Context(), f)
	case "refresh_token":
		keys, err = s.home.RenewAgent(r.Context(), f.Get("client_id"), f.Get("refresh_token"))
	default:
		refuse(w, http.StatusBadRequest, "unsupported_grant_type", "grant_type has to be authorization_code or refresh_token")
		return
	}
	if errors.Is(err, app.ErrAgent) {
		refuse(w, http.StatusBadRequest, "invalid_grant", app.ErrAgent.Error())
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"access_token": keys.Key, "token_type": "Bearer", "expires_in": int(app.AgentTime.Seconds()), "refresh_token": keys.Renew, "scope": "mcp"})
}

// takeCode takes a code once, right or wrong. One that comes twice was stolen,
// so what it gave ends.
func (s *server) takeCode(ctx context.Context, f url.Values) (app.AgentKeys, error) {
	s.agents.mu.Lock()
	defer s.agents.mu.Unlock() // the second one waits for the grant of the first
	s.agents.clean()
	x := s.agents.codes[string(app.Hash(f.Get("code")))]
	if x == nil {
		return app.AgentKeys{}, app.ErrAgent
	}
	if x.used {
		return app.AgentKeys{}, errors.Join(app.ErrAgent, s.home.EndAgent(ctx, x.grant))
	}
	x.used = true
	if time.Now().After(x.ends) || f.Get("client_id") != x.agent.ID || f.Get("redirect_uri") != "" && f.Get("redirect_uri") != x.to || !answersTo(f.Get("code_verifier"), x.question) {
		return app.AgentKeys{}, app.ErrAgent
	}
	return s.home.LetAgentIn(ctx, x.by, x.grant, x.agent, x.readOnly)
}

// agent answers the MCP, for who has a key. The cookie of a browser is not
// enough, so no page can use it.
func (s *server) agent(w http.ResponseWriter, r *http.Request, version string, most app.Role, of func(context.Context, []byte) (app.Who, error)) {
	if from := r.Header.Get("Origin"); from != "" && from != origin(r) {
		reply(w, http.StatusForbidden, Error{Message: "a page of another site cannot use the MCP", Code: "origin"})
		return
	}
	ask := `Bearer resource_metadata="` + origin(r) + resourceAt + mcpPath + `", scope="mcp"`
	key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		w.Header().Set("WWW-Authenticate", ask)
		reply(w, http.StatusUnauthorized, errToken)
		return
	}
	who, err := of(r.Context(), app.Hash(key))
	if errors.Is(err, store.ErrNotFound) {
		w.Header().Set("WWW-Authenticate", ask+`, error="invalid_token"`)
		reply(w, http.StatusUnauthorized, errToken)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if r.Method != http.MethodPost { // there is no session to follow or to end
		w.Header().Set("Allow", http.MethodPost)
		reply(w, http.StatusMethodNotAllowed, Error{Message: "send the messages of the MCP with POST", Code: "method"})
		return
	}
	who.Most = most
	r.Header.Set("Accept", "application/json, text/event-stream") // some forget to say it
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	tools := MCP(version, s.desk(who, hostOf(r.RemoteAddr)), who.ReadOnly || most == app.Viewer)
	mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return tools }, &mcp.StreamableHTTPOptions{
		Stateless: true, JSONResponse: true,
		// It refuses a server behind a proxy of the same computer. The key and
		// the origin do that work.
		DisableLocalhostProtection: true,
	}).ServeHTTP(w, r)
}

// desk opens a project for one call. The routes are the same of everybody, with
// the role of who asks.
func (s *server) desk(who app.Who, address string) Opener {
	home := Local(middleware.Recoverer(s.router)) // it answers outside of the one of the network
	return func(ctx context.Context, name string, need Need, do func(context.Context, Desk) error) error {
		ctx = context.WithValue(context.WithValue(ctx, chi.RouteCtxKey, nil), callerKey{}, who)
		ctx = context.WithValue(ctx, addressKey{}, address)
		d := Desk{Home: home}
		if need == NeedProject {
			if name == "" {
				var all []Project
				if err := home.Do(ctx, http.MethodGet, "/projects", nil, &all); err != nil {
					return err
				}
				if len(all) == 0 {
					return errors.New("there is no project for you here yet. An admin makes one with create_project")
				}
				if len(all) != 1 {
					names := make([]string, len(all))
					for i, p := range all {
						names[i] = p.Name
					}
					return fmt.Errorf("say which project, in the argument project. There is: %s", strings.Join(names, ", "))
				}
				name = all[0].Name
			}
			d.Project, d.In = name, home.In(name)
		}
		return do(ctx, d)
	}
}
