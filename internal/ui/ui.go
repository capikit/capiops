// Package ui holds the graphical interface, built by `make ui`. It is only
// files: everything it does goes through the API.
package ui

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"errors"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
)

//go:embed all:dist
var files embed.FS

var inline = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

func Handler() (http.Handler, error) {
	app, err := fs.Sub(files, "dist/app")
	if err != nil {
		return nil, err
	}
	index, err := fs.ReadFile(app, "index.html")
	if err != nil {
		return nil, errors.New("this capiops was built without the web interface: use `make build`")
	}
	return handler(app, index), nil
}

func handler(app fs.FS, index []byte) http.Handler {
	// Only the scripts of this build run, whatever a server or a file writes
	// on the screen.
	scripts := "'self'"
	for _, m := range inline.FindAllSubmatch(index, -1) {
		sum := sha256.Sum256(m[1])
		scripts += " 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	}
	policy := "default-src 'self'; script-src " + scripts + "; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; " +
		"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

	static := http.FileServerFS(app)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if info, err := fs.Stat(app, name); err == nil && !info.IsDir() && name != "index.html" {
			if strings.HasPrefix(name, "_app/immutable/") {
				h.Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			static.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(name, "_app/") {
			http.NotFound(w, r)
			return
		}
		// Every other address is a page of the interface.
		h.Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(index))
	})
}
