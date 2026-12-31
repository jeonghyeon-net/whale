package mcp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

const (
	sessionVersion   protocolVersion = "2025-11-25"
	statelessVersion protocolVersion = "2026-07-28"
)

var whale = &clientInfo{Name: "whale", Version: "1"}

type connection struct {
	lifetime  context.Context
	timeout   time.Duration
	transport transport
	version   protocolVersion
	greeting  greeting
	lastID    atomic.Int64
	ready     chan struct{}
	closed    chan struct{}
	err       error
}

type greeting struct {
	ProtocolVersion protocolVersion `json:"protocolVersion"`
	Instructions    string          `json:"instructions"`
	Capabilities    struct {
		Tools     *struct{} `json:"tools"`
		Resources *struct{} `json:"resources"`
	} `json:"capabilities"`
}

func newConnection(lifetime context.Context, settings serverSettings) *connection {
	return &connection{
		lifetime: lifetime,
		timeout:  settings.timeout(),
		ready:    make(chan struct{}),
		closed:   make(chan struct{}),
	}
}

func (c *connection) isUsable() bool {
	select {
	case <-c.ready:
		return c.err == nil && c.transport.life().Err() == nil
	default:
		return true
	}
}

func (c *connection) failure() error {
	if c.err != nil {
		return c.err
	}
	return context.Cause(c.transport.life())
}

func (c *connection) greet(ctx context.Context) error {
	refusal := c.initialize(ctx)
	if !isRefusal(refusal) {
		return refusal
	}
	c.version = statelessVersion
	found, err := c.ask[greeting](ctx, {Method: methodDiscover})
	if err != nil {
		return fmt.Errorf("%w; with protocol %s: %w", refusal, statelessVersion, err)
	}
	c.greeting = found
	return nil
}

func (c *connection) initialize(ctx context.Context) error {
	hello := parameters{ProtocolVersion: sessionVersion, Capabilities: &capabilities{}, ClientInfo: whale}
	found, err := c.ask[greeting](ctx, {Method: methodInitialize, Params: hello})
	if err != nil {
		return err
	}
	c.greeting, c.version = found, found.ProtocolVersion
	c.transport.notify(ctx, {Method: methodInitialized, version: c.version})
	return nil
}

func isRefusal(err error) bool {
	if remote, isRemote := errors.AsType[*remoteError](err); isRemote {
		return remote.Code == -32601
	}
	status, isStatus := errors.AsType[*statusError](err)
	return isStatus && status.code == http.StatusBadRequest
}
