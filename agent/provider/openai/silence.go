package openai

import (
	"context"
	"fmt"
	"io"
	"time"
)

const defaultMaxSilence = time.Minute

type silence struct {
	limit  time.Duration
	timer  *time.Timer
	cancel context.CancelCauseFunc
}

type watchedBody struct {
	io.ReadCloser
	silence silence
}

func watchSilence(ctx context.Context, limit time.Duration) (context.Context, silence) {
	limited, cancel := context.WithCancelCause(ctx)
	timer := time.AfterFunc(limit, func() { cancel(fmt.Errorf("the server was silent for %s", limit)) })
	return limited, {limit: limit, timer: timer, cancel: cancel}
}

func (s silence) watch(body io.ReadCloser) io.ReadCloser {
	return watchedBody{ReadCloser: body, silence: s}
}

func (s silence) end() {
	s.timer.Stop()
	s.cancel(nil)
}

func (w watchedBody) Read(buffer []byte) (int, error) {
	w.silence.timer.Reset(w.silence.limit)
	return w.ReadCloser.Read(buffer)
}
