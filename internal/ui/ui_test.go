package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	index := []byte("<html><script>start()</script></html>")
	h := handler(fstest.MapFS{
		"index.html":          {Data: index},
		"_app/immutable/a.js": {Data: []byte("a")},
		"favicon.svg":         {Data: []byte("<svg/>")},
	}, index)
	for path, want := range map[string]struct {
		status int
		body   string
		cache  string
	}{
		"/":                    {200, "start()", "no-cache"},
		"/executions/12":       {200, "start()", "no-cache"},
		"/index.html":          {200, "start()", "no-cache"},
		"/favicon.svg":         {200, "<svg/>", ""},
		"/_app/immutable/a.js": {200, "a", "public, max-age=31536000, immutable"},
		"/_app/immutable/b.js": {404, "", ""},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != want.status || !strings.Contains(w.Body.String(), want.body) || w.Header().Get("Cache-Control") != want.cache {
			t.Errorf("%s: %d %q %q", path, w.Code, w.Body, w.Header().Get("Cache-Control"))
		}
		if p := w.Header().Get("Content-Security-Policy"); !strings.Contains(p, "script-src 'self' 'sha256-") {
			t.Errorf("%s: %s", path, p)
		}
	}
}
