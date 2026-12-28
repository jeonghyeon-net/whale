package mcp

import (
	"context"
	"sync"
)

type outbox struct {
	mutex  sync.Mutex
	lines  []byte
	filled chan struct{}
}

func (o *outbox) add(line []byte) bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if len(o.lines)+len(line) > maxMessageBytes() {
		return false
	}
	o.lines = append(append(o.lines, line...), '\n')
	select {
	case o.filled <- struct{}{}:
	default:
	}
	return true
}

func (o *outbox) wait(ctx context.Context) bool {
	select {
	case <-o.filled:
		return true
	case <-ctx.Done():
		return false
	}
}

func (o *outbox) take() []byte {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	lines := o.lines
	o.lines = nil
	return lines
}
