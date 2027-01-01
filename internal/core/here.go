package core

import (
	"context"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/helper"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/proto"
)

// onceOnly is how a step says that it is done here for all the hosts.
const onceOnly = "here, one time only"

// here does a step on this computer when a host gets to it.
func (j *Job) here(ctx context.Context, host string, b *project.Built, ask proto.HereRequest) (proto.Result, *string) {
	stub := b.Stub(ask.ID)
	if own := stub.Limit; own != nil && (ask.Limit == nil || ask.Limit.Time > own.Time) {
		ask.Limit = &proto.Limit{Text: own.Text, Time: own.Time, Of: "this step"}
	}
	key := b.Once(ask.ID)
	if key == "" {
		return j.hereNow(ctx, b, ask, "here")
	}
	j.mu.Lock()
	first := j.once[key]
	if first == nil {
		mine := &shared{done: make(chan struct{}), host: host}
		j.once[key] = mine
		j.mu.Unlock()
		defer close(mine.done)
		mine.res, mine.value = j.hereNow(ctx, b, ask, onceOnly)
		return mine.res, mine.value
	}
	j.mu.Unlock()
	var up <-chan time.Time
	if ask.Limit != nil {
		up = time.After(ask.Limit.Time)
	}
	select {
	case <-first.done:
	case <-up:
		return proto.Result{ID: ask.ID, Name: stub.Name, Module: stub.Module, Status: proto.Failed,
			Detail: "here, with " + first.host + ", " + helper.OutOfTime(*ask.Limit)}, nil
	case <-ctx.Done():
		return proto.Result{ID: ask.ID, Status: proto.Failed, Detail: interrupted}, nil
	}
	res := first.res
	res.ID, res.Took, res.Detail = ask.ID, 0, "here, already done with "+first.host
	if res.Status != proto.Failed {
		res.Output = ""
		return res, first.value
	}
	// The reason goes with it: who looks at this host does not know of the other.
	why := strings.TrimPrefix(strings.TrimPrefix(first.res.Detail, onceOnly), ", ")
	res.Detail = strings.TrimSuffix("here, it failed with "+first.host+": "+why, ": ")
	return res, first.value
}

func (j *Job) hereNow(ctx context.Context, b *project.Built, ask proto.HereRequest, where string) (proto.Result, *string) {
	st, err := b.Here(ask.ID, ask.Saved)
	if err != nil {
		stub := b.Stub(ask.ID)
		return proto.Result{ID: ask.ID, Name: stub.Name, Module: stub.Module, Status: proto.Failed, Detail: err.Error()}, nil
	}
	stub := b.Stub(ask.ID)
	if st.Waits != "" && !j.Check {
		return proto.Result{ID: ask.ID, Name: stub.Name, Module: stub.Module, Status: proto.Failed, Detail: where + ", " + helper.NeverSaved(st.Waits)}, nil
	}
	if st.Waits != "" {
		return proto.Result{ID: ask.ID, Name: stub.Name, Module: stub.Module, Status: proto.Unknown,
			Detail: where + ", needs " + st.Waits + ", which is only known when applying"}, nil
	}
	st.Save, st.SaveName = stub.Save, stub.SaveName
	res, value := helper.Here(ctx, st, j.dir, j.Check, ask, j.onHost)
	res.Detail = strings.TrimSuffix(where+", "+res.Detail, ", ")
	return res, value
}
