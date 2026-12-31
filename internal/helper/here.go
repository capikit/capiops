package helper

import (
	"context"
	"os"
	"time"

	"github.com/capikit/capiops/internal/proto"
)

// HostKeeper puts a host in the project, or takes it out. With check, it only
// says whether it would.
type HostKeeper func(ctx context.Context, h proto.Host, check bool) (changed bool, detail string, err error)

// Here does one step on this computer, for the controller. saved is by place.
func Here(ctx context.Context, st proto.Step, dir string, check bool, ask proto.HereRequest, host HostKeeper) (res proto.Result, value *string) {
	s := &session{line: ctx, base: os.TempDir(), dir: dir, check: check, ahead: ask.Ahead, saved: map[string]string{}}
	for k, v := range ask.Saved {
		s.saved[k] = v
	}
	delete(s.saved, st.Save)
	s.within()
	if ask.Limit != nil {
		defer s.begin(st, *ask.Limit)()
	}
	begin := time.Now()
	res = proto.Result{ID: st.ID, Name: st.Name, Module: st.Module}
	stop, err := s.gate(st, &res)
	switch {
	case err != nil:
		res.Status, res.Detail = proto.Failed, err.Error()
	case !stop && st.Host != nil:
		changed, detail, err := host(s.ctx, *st.Host, check)
		res.Status, res.Detail = proto.OK, detail
		if changed {
			res.Status = proto.Changed
		}
		if err != nil {
			res.Status, res.Detail = proto.Failed, err.Error()
		}
	case !stop:
		res.Status, res.Detail, res.Output = s.step(st)
		res.Status, res.Detail = s.inTime(st, res.Status, res.Detail)
	}
	if v, ok := s.saved[st.Save]; ok {
		value = &v
	}
	res.Took = time.Since(begin)
	return res, value
}
