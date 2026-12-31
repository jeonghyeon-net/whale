package mcp

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	errNotStarted = errors.New("the server was not started")
	errClosed     = errors.New("the server was closed")
)

type server struct {
	name     serverName
	settings serverSettings
	place    place
	lifetime context.Context
	stop     context.CancelCauseFunc
	running  sync.WaitGroup
	mutex    sync.Mutex
	current  *connection
	restart  restartDelay
}

func newServer(ctx context.Context, name serverName, settings serverSettings, place place) *server {
	nothing := newConnection(ctx, settings)
	nothing.err = errNotStarted
	close(nothing.ready)
	close(nothing.closed)
	created := &server{name: name, settings: settings, place: place, current: nothing}
	created.lifetime, created.stop = context.WithCancelCause(ctx)
	return created
}

func (s *server) close() {
	s.mutex.Lock()
	s.stop(errClosed)
	s.mutex.Unlock()
	s.running.Wait()
}

func (s *server) connect(ctx context.Context) (*connection, error) {
	if ctx.Err() != nil {
		return nil, context.Cause(ctx)
	}
	current, err := s.currentConnection()
	if err != nil {
		return nil, err
	}
	select {
	case <-current.ready:
		return current, current.err
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	}
}

func (s *server) currentConnection() (*connection, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.lifetime.Err() != nil {
		return nil, context.Cause(s.lifetime)
	}
	if s.current.isUsable() {
		return s.current, nil
	}
	if wait := s.restart.remaining(); wait > 0 {
		return nil, fmt.Errorf("the server keeps failing and can be started again in %s; last failure: %w", wait, s.current.failure())
	}
	previous, next := s.current, newConnection(s.lifetime, s.settings)
	s.current = next
	s.running.Go(func() { s.run(next, previous) })
	return next, nil
}

func (s *server) run(current, previous *connection) {
	defer close(current.closed)
	<-previous.closed
	if s.lifetime.Err() != nil {
		current.err = context.Cause(s.lifetime)
		close(current.ready)
		return
	}
	started := time.Now()
	current.transport, current.err = newTransport(s.lifetime, s.settings, s.place)
	if current.err == nil {
		defer current.transport.close()
		current.err = s.greet(current)
	}
	s.noteStart(time.Since(started))
	close(current.ready)
	if current.err == nil {
		<-current.transport.life().Done()
	}
}

func (s *server) greet(current *connection) error {
	ctx, cancel := s.limitStart(s.lifetime)
	defer cancel()
	return current.greet(ctx)
}

func (s *server) limitStart(ctx context.Context) (context.Context, context.CancelFunc) {
	limit := s.settings.startupTimeout()
	return context.WithTimeoutCause(ctx, limit, fmt.Errorf(`the server did not start within %s; raise "startupTimeoutMs" in its settings to wait longer`, limit))
}
