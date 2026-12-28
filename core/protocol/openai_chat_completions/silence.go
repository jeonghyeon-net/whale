package openai_chat_completions

import (
	"cmp"
	"context"
	"io"
	"time"
)

const defaultMaxSilence = 5 * time.Minute

type silenceLimit struct {
	max    time.Duration
	timer  *time.Timer
	cancel context.CancelCauseFunc
}

func (e Endpoint) limitSilence(ctx context.Context) (context.Context, silenceLimit) {
	ctx, cancel := context.WithCancelCause(ctx)
	limit := cmp.Or(e.MaxSilence, defaultMaxSilence)
	tooSilent := &Error{Kind: ErrorKindConnection, Message: "no data received for " + limit.String()}
	timer := time.AfterFunc(limit, func() { cancel(tooSilent) })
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
