package helper

import (
	"context"
	"os"
	"time"

	"github.com/capikit/capiops/internal/proto"
)

// Here does one step on this computer, for the controller. saved is by place.
func Here(ctx context.Context, st proto.Step, dir string, check bool, ask proto.HereRequest) (res proto.Result, value *string) {
	s := &session{ctx: ctx, base: os.TempDir(), dir: dir, check: check, ahead: ask.Ahead, saved: map[string]string{}}
	for k, v := range ask.Saved {
		s.saved[k] = v
	}
	delete(s.saved, st.Save)
	begin := time.Now()
	res = proto.Result{ID: st.ID, Name: st.Name, Module: st.Module}
	stop, err := s.gate(st, &res)
	switch {
	case err != nil:
		res.Status, res.Detail = proto.Failed, err.Error()
	case !stop:
		res.Status, res.Detail, res.Output = s.step(st)
	}
	if v, ok := s.saved[st.Save]; ok {
		value = &v
	}
	res.Took = time.Since(begin)
	return res, value
}
