package hooks

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// No queue: even during bursts we retain at most two serialized payloads.
type background struct {
	mu       sync.Mutex
	ctx      context.Context
	cancel   context.CancelFunc
	active   int
	lastDrop time.Time
	drained  chan struct{}
}

// SetWarning installs the team's thread-safe callback before the first event.
func (r *Runner) SetWarning(report func(error)) {
	if r != nil {
		r.warning = report
	}
}
func (r *Runner) warn(err error) {
	if r.warning != nil {
		r.warning(err)
	}
}

func (r *Runner) reserve() bool {
	b := &r.async
	b.mu.Lock()
	if b.drained != nil {
		b.mu.Unlock()
		return false
	}
	if b.active >= 2 {
		report := time.Since(b.lastDrop) >= time.Second
		if report {
			b.lastDrop = time.Now()
		}
		b.mu.Unlock()
		if report {
			r.warn(errors.New("async hook skipped: workers busy"))
		}
		return false
	}
	if b.ctx == nil {
		b.ctx, b.cancel = context.WithCancel(context.Background())
	}
	b.active++
	b.mu.Unlock()
	return true
}

func (r *Runner) release() {
	b := &r.async
	b.mu.Lock()
	b.active--
	if b.drained != nil && b.active == 0 {
		close(b.drained)
	}
	b.mu.Unlock()
}

func (r *Runner) runAsync(h rule, data []byte) {
	defer r.release()
	if _, err := h.run(r.async.ctx, r.cwd, data); err != nil && r.async.ctx.Err() == nil {
		r.warn(fmt.Errorf("%s async hook: %w", h.Event, err))
	}
}

// Close lets short observers finish, then cancels the remaining processes.
func (r *Runner) Close() {
	if r == nil {
		return
	}
	b := &r.async
	b.mu.Lock()
	if b.drained == nil {
		b.drained = make(chan struct{})
		if b.active == 0 {
			close(b.drained)
		}
	}
	done, cancel := b.drained, b.cancel
	b.mu.Unlock()
	if cancel == nil {
		return
	}
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
	}
	cancel()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
	}
}
