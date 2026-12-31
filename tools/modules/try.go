package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"aead.dev/minisign"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/update"
)

// sign is for a try and for the tests, with a key that is made for that.
func sign(key minisign.PrivateKey, folder string, l official.List) error {
	if err := save(folder, l); err != nil {
		return err
	}
	text, err := os.ReadFile(filepath.Join(folder, textFile))
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, signatureFile), minisign.SignWithComments(key, text, official.Purpose(l.Made), "a try"), 0o644)
}

// try serves the modules of this source only in this computer, for a cops that
// is built to trust a key that is made now. The real one never changes its key
// nor its address, whatever anybody says to it.
func try(ctx context.Context) error {
	folder, err := os.MkdirTemp("", "try-modules")
	if err != nil {
		return err
	}
	public, private, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	server, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	address := "http://" + server.Addr().String()
	key, err := public.MarshalText()
	if err != nil {
		return err
	}
	update.Key, update.Download = string(key), address
	all, err := build(ctx, ".")
	if err != nil {
		return err
	}
	if err := write(folder, all); err != nil {
		return err
	}
	where := map[string]string{}
	for _, m := range all {
		where[m.file()] = official.Tag + "-1"
	}
	l, _, err := next(official.List{}, all, nil, where, func(_, file string) ([]byte, error) {
		return os.ReadFile(filepath.Join(folder, file))
	}, time.Now().UTC().Truncate(time.Second))
	if err != nil {
		return err
	}
	if err := errors.Join(sign(private, folder, l), pack(ctx, folder)); err != nil {
		return err
	}
	const in = "github.com/capikit/capiops/internal/official."
	cops := filepath.Join(folder, "cops")
	c := exec.CommandContext(ctx, "go", "build", "-trimpath", "-tags", "trial", "-ldflags",
		"-X '"+in+"trialKey="+public.String()+"' -X '"+in+"trialAddress="+address+"' -X github.com/capikit/capiops/internal/cli.version=trial", "-o", cops, "./cmd/cops")
	c.Env = append(os.Environ(), "CGO_ENABLED=0")
	if said, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("%w\n%s", err, said)
	}
	fmt.Printf("\nThis cops sees the modules of this source, and nothing else:\n\n  %s module list\n\nIt works while this is open. Everything is in %s. Ctrl+C ends it.\n", cops, folder)
	// Whatever the release, the files are in one folder.
	s := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(folder, filepath.Base(r.URL.Path)))
	})}
	defer context.AfterFunc(ctx, func() { _ = s.Close() })()
	if err := s.Serve(server); ctx.Err() == nil {
		return err
	}
	return nil
}
