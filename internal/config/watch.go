package config

import (
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watcher tells when the file was changed, by any program.
type Watcher struct {
	C <-chan struct{}
	w *fsnotify.Watcher
}

// Watch looks at the folder, because a file saved in one move is a new file.
func Watch(dir string) (*Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := w.Add(dir); err != nil {
		_ = w.Close()
		return nil, err
	}
	c := make(chan struct{}, 1)
	go func() {
		// An editor can write in several steps: wait for it to be quiet.
		quiet := time.NewTimer(0)
		<-quiet.C
		for {
			select {
			case e, ok := <-w.Events:
				if !ok {
					return
				}
				if filepath.Base(e.Name) == File && !e.Has(fsnotify.Chmod) {
					quiet.Reset(100 * time.Millisecond)
				}
			case _, ok := <-w.Errors:
				if !ok {
					return
				}
				quiet.Reset(100 * time.Millisecond) // events were lost: look again
			case <-quiet.C:
				select {
				case c <- struct{}{}:
				default:
				}
			}
		}
	}()
	return &Watcher{C: c, w: w}, nil
}

func (w *Watcher) Close() error { return w.w.Close() }
