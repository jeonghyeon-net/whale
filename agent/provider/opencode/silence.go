package opencode

import (
	"cmp"
	"context"
	"errors"
	"io"
	"time"
)

const defaultMaxSilence = time.Minute

type silenceLimit struct {
	max    time.Duration
	timer  *time.Timer
	cancel context.CancelCauseFunc
}

func limitSilence(ctx context.Context, limit time.Duration) (context.Context, silenceLimit) {
	ctx, cancel := context.WithCancelCause(ctx)
	limit = cmp.Or(limit, defaultMaxSilence)
	timer := time.AfterFunc(limit, func() { cancel(errors.New("no data received for " + limit.String())) })
	return ctx, {max: limit, timer: timer, cancel: cancel}
}

func (s silenceLimit) end() {
	s.timer.Stop()
	s.cancel(nil)
}

func (s silenceLimit) watch(body io.Reader) io.Reader {
	return watchedBody{body: body, silence: s}
}

type watchedBody struct {
	body    io.Reader
	silence silenceLimit
}

func (w watchedBody) Read(buffer []byte) (int, error) {
	w.silence.timer.Reset(w.silence.max)
	defer w.silence.timer.Stop()
	return w.body.Read(buffer)
}
