package project

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/capikit/capiops/internal/proto"
)

// small is what stays in memory. A larger file is read from the disk, one piece
// at a time, by each host that needs it.
const small = proto.Piece

// settled is how old a change has to be for the time of a file to tell it from
// the next one: two changes in a row can have the same.
const settled = 2 * time.Second

// Source is the content of a file that goes to the hosts.
type Source struct {
	sum     string
	content []byte      // of a small one, or of one that was made here
	path    string      // of a large one
	info    os.FileInfo // how it was when sum was calculated
}

func made(content []byte) Source {
	sum := sha256.Sum256(content)
	return Source{sum: hex.EncodeToString(sum[:]), content: content}
}

func (s Source) size() int64 {
	if s.path != "" {
		return s.info.Size()
	}
	return int64(len(s.content))
}

// Piece reads up to proto.Piece bytes, and says the size of the whole file.
func (s Source) Piece(from int64) (p proto.File, err error) {
	p.Size = s.size()
	if from < 0 || from > p.Size {
		return p, errors.New("the file ends before that")
	}
	n := min(p.Size-from, proto.Piece)
	if s.path == "" {
		p.Content = s.content[from : from+n]
		return p, nil
	}
	f, err := os.Open(s.path)
	if err != nil {
		return p, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return p, err
	}
	if !same(info, s.info) {
		return p, fmt.Errorf("%s changed while it was being sent: run it again", s.path)
	}
	p.Content = make([]byte, n)
	if _, err := f.ReadAt(p.Content, from); err != nil && !errors.Is(err, io.EOF) {
		return p, err
	}
	return p, nil
}

// start has the first bytes.
func (s Source) start(n int) ([]byte, error) {
	p, err := s.Piece(0)
	return p.Content[:min(n, len(p.Content))], err
}

func same(a, b os.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

// sources are the files that were read already: the plan of each host asks for
// the same ones.
type sources struct {
	mu   sync.Mutex
	seen map[string]Source
	info map[string]os.FileInfo
}

func (k *sources) read(path string) (Source, error) {
	f, err := os.Open(path)
	if err != nil {
		return Source{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Source{}, err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if before := k.info[path]; before != nil && same(before, info) {
		return k.seen[path], nil
	}
	var s Source
	if info.Size() <= small {
		var b bytes.Buffer
		if _, err := b.ReadFrom(f); err != nil {
			return s, err
		}
		s = made(b.Bytes())
	} else {
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return s, err
		}
		s = Source{sum: hex.EncodeToString(h.Sum(nil)), path: path, info: info}
	}
	if time.Since(info.ModTime()) > settled {
		if k.seen == nil {
			k.seen, k.info = map[string]Source{}, map[string]os.FileInfo{}
		}
		k.seen[path], k.info[path] = s, info
	}
	return s, nil
}
