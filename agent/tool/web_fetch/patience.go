package web_fetch

import (
	"context"
	"fmt"
	"io"
	"time"
)

type patience struct {
	context context.Context
	giveUp  context.CancelCauseFunc
	idle    time.Duration
	timer   *time.Timer
}

func newPatience(parent context.Context, idle time.Duration) *patience {
	ctx, giveUp := context.WithCancelCause(parent)
	timer := time.AfterFunc(idle, func() { giveUp(fmt.Errorf("the server sent nothing for %s", idle)) })
	return {context: ctx, giveUp: giveUp, idle: idle, timer: timer}
}

func (p *patience) end() {
	p.timer.Stop()
	p.giveUp(nil)
}

func (p *patience) reason(err error) error {
	if p.context.Err() != nil {
		return context.Cause(p.context)
	}
	return err
}

type patientReader struct {
	source   io.Reader
	patience *patience
	err      error
}

func (r *patientReader) Read(space []byte) (int, error) {
	r.patience.timer.Reset(r.patience.idle)
	length, err := r.source.Read(space)
	r.patience.timer.Stop()
	if err != nil && err != io.EOF {
		r.err = r.patience.reason(err)
	}
	return length, err
}
