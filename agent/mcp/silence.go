package mcp

import (
	"context"
	"fmt"
	"time"
)

type silenceLimit struct {
	max    time.Duration
	timer  *time.Timer
	cancel context.CancelCauseFunc
}

func limitSilence(ctx context.Context, limit time.Duration) (context.Context, silenceLimit) {
	ctx, cancel := context.WithCancelCause(ctx)
	tooSilent := fmt.Errorf(`request timed out: no answer for %s; raise "timeout" in the settings of this server to wait longer`, limit)
	timer := time.AfterFunc(limit, func() { cancel(tooSilent) })
	return ctx, {max: limit, timer: timer, cancel: cancel}
}

func (s silenceLimit) alive() {
	s.timer.Reset(s.max)
}

func (s silenceLimit) end() {
	s.timer.Stop()
	s.cancel(nil)
}
