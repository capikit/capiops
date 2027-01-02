package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestListOfRoutes(t *testing.T) {
	a := openHome(t, newProject(t), "")
	h := New(a)                                                                                                                                                                                                                                                                                                                                                 // a route that is not in the list stops it here
	there := map[string]bool{"GET /health": true, "POST /auth/login": true, "POST /auth/passkey/begin": true, "POST /auth/passkey": true, "POST /auth/company/begin": true, "POST /auth/company": true, "GET /setup": true, "POST /setup": true, "POST /auth/invitation": true, "POST /auth/logout": true, "POST /cli-auth": true, "POST /cli-auth/poll": true} // of Serve
	_ = chi.Walk(h.(chi.Router), func(method, path string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		there[method+" "+strings.TrimPrefix(path, root)] = true
		return nil
	})
	for _, r := range endpoints {
		if !there[r.route()] {
			t.Errorf("nothing answers %s", r.route())
		}
		if r.Summary == "" || r.Group == "" || r.Body != nil && r.Fields == nil {
			t.Errorf("%s is not complete", r.route())
		}
		if r.Body == nil {
			continue
		}
		// The fields are the ones that the program reads.
		body := reflect.TypeOf(r.Body)
		names := map[string]bool{}
		for _, field := range reflect.VisibleFields(body) {
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "-" || !field.IsExported() || field.Anonymous {
				continue
			}
			if names[name] = true; r.Fields[name] == "" && name != "warning" {
				t.Errorf("%s does not tell about %s", r.route(), name)
			}
		}
		for name := range r.Fields {
			if !names[name] {
				t.Errorf("%s has no %s", r.route(), name)
			}
		}
	}

	for _, path := range []string{"/api/v1", "/api/v1/reference"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		var got Reference
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != 200 || len(got.Endpoints) != len(endpoints) {
			t.Errorf("%s: %d %v", path, w.Code, err)
		}
		if strings.Contains(w.Body.String(), "/*") {
			t.Error("a pattern of chi got out")
		}
	}
	ask := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}
	if text := ask(http.MethodGet, "/api/v1/reference?format=markdown&q=secret").Body.String(); !strings.Contains(text, "| DELETE | `/projects/{project}/secrets/{name}` | vault |") || strings.Contains(text, "/health") {
		t.Error(text)
	}
	if w := ask(http.MethodDelete, "/api/v1/projects/p/hosts"); w.Code != 405 || !strings.Contains(w.Body.String(), `"code":"method_not_allowed"`) {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/nope", nil))
	if w.Code != 404 || !strings.Contains(w.Body.String(), "GET /api/v1 lists") {
		t.Errorf("%d %s", w.Code, w.Body)
	}
}

// What only exists on the network: who has no token learns nothing.
func TestServe(t *testing.T) {
	a := openHome(t, newProject(t), "")
	var log bytes.Buffer
	h := Serve(withOwner(t, a), Network{Version: "v9", Log: slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))})
	for _, c := range []struct {
		method, path, token string
		status              int
		has, not            string
	}{
		{"GET", "/api/v1/health", "", 200, `"status":"ok"`, "v9"},
		{"GET", "/api/v1/health", "the-owner", 200, `"version":"v9"`, ""},
		{"GET", "/api/v1/projects/p/hosts", "", 401, `{"error":{"code":"unauthorized"`, ""},
		{"GET", "/api/v1/nope", "", 401, "unauthorized", ""},
		{"DELETE", "/api/v1/health", "", 401, "unauthorized", ""},
		{"GET", "/api/v1/nope", "the-owner", 404, "not_found", ""},
		{"GET", "/api/v1/projects/p/files/hosts.yaml", "the-owner", 200, `"text"`, ""},
		{"GET", "/api/v1/projects/p/files/tasks%2Fnope.yaml", "the-owner", 404, "tasks/nope.yaml", ""},
		{"GET", "/api/v1/projects/p/files/..%2F..%2Fetc%2Fpasswd", "the-owner", 400, "invalid", "root:"},
		{"GET", "/api/v1/projects/p/files/../../etc/passwd", "the-owner", 400, "invalid", "root:"},
	} {
		r := httptest.NewRequest(c.method, c.path, nil)
		if c.token != "" {
			r.Header.Set("Authorization", "Bearer "+c.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		text := w.Body.String()
		if w.Code != c.status || !strings.Contains(text, c.has) || c.not != "" && strings.Contains(text, c.not) {
			t.Errorf("%s %s: %d %s", c.method, c.path, w.Code, text)
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Code == 401 && w.Header().Get(VersionHeader) != "" {
			t.Errorf("%s: %v", c.path, w.Header())
		}
	}
	if got := log.String(); !strings.Contains(got, "path=/api/v1/projects/p/hosts status=401") || strings.Contains(got, "the-owner") {
		t.Error(got)
	}
}
