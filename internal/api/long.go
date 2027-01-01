package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/app"
)

// These are the routes with something longer than a JSON: events, and files.

var errNoFile = errors.New("the file is missing: it is the last field of the form, called file")

// follow sends the events of a run as they happen (server-sent events) and, in
// the end, the run itself.
func (s *server) follow(w http.ResponseWriter, r *http.Request) {
	api := s.as(r)
	id, err := number(r)
	if err == nil {
		_, err = api.Run(r.Context(), in(r), id)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	after, _ := strconv.ParseInt(r.FormValue("after"), 10, 64)
	if last, err := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64); err == nil {
		after = last // a browser that connects again
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	flush := http.NewResponseController(w)
	_ = flush.Flush()
	send := func(kind string, id int64, v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		place := ""
		if id > 0 {
			place = fmt.Sprintf("id: %d\n", id)
		}
		if _, err := fmt.Fprintf(w, "event: %s\n%sdata: %s\n\n", kind, place, b); err != nil {
			return err
		}
		return flush.Flush()
	}
	run, err := api.Follow(r.Context(), in(r), id, after,
		func(e app.Event) error { return send("step", e.ID, e) },
		func(b app.Began) error { return send("began", 0, b) })
	if err != nil {
		// Who left connects again by itself, and the door says why it is closed.
		if r.Context().Err() == nil && !errors.Is(err, app.ErrLeft) {
			_ = send("error", 0, app.ErrorOf(err))
		}
		return
	}
	_ = send("end", 0, run)
}

func (s *server) backup(w http.ResponseWriter, r *http.Request) {
	var x NewBackup
	err := read(r, &x)
	var b *app.Backup
	if err == nil {
		b, err = s.as(r).Backup(r.Context(), x.Password, x.Project)
	}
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
	_, _ = io.Copy(w, b)
}

// restore reads a form, because it brings a file: first the password and the
// project, and the file at the end, which is read as it arrives.
func (s *server) restore(r *http.Request) (any, error) {
	said, file, err := form(r)
	if err != nil {
		return nil, err
	}
	return s.as(r).Restore(r.Context(), file, said["password"], said["project"])
}

// moduleFile reads a form, with the file at the end, as restore does.
func (s *server) moduleFile(r *http.Request) (any, error) {
	said, file, err := form(r)
	if err != nil {
		return nil, err
	}
	ask := app.ModuleAsk{Update: said["update"] == "true"}
	for name := range strings.FieldsFuncSeq(said["names"], func(r rune) bool { return r == ',' || r == ' ' }) {
		ask.Names = append(ask.Names, name)
	}
	// Without anything to do, it is only to look.
	act := len(ask.Names) > 0 || ask.Update || said["install"] == "true"
	return s.as(r).ModuleFrom(r.Context(), in(r), file, ask, act, said["trust"])
}

// form gives the fields that come before the file, and the file as it arrives.
func form(r *http.Request) (said map[string]string, file io.Reader, err error) {
	parts, err := r.MultipartReader()
	if err != nil {
		return nil, nil, app.Invalid(err)
	}
	said = map[string]string{}
	for range 20 {
		part, err := parts.NextPart()
		if err != nil {
			break
		}
		if part.FormName() == "file" {
			return said, part, nil
		}
		b, err := io.ReadAll(io.LimitReader(part, 4<<10))
		if err != nil {
			return nil, nil, app.Invalid(err)
		}
		said[part.FormName()] = string(b)
	}
	return nil, nil, app.Invalid(errNoFile)
}
