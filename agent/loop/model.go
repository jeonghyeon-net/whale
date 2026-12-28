package loop

import (
	"context"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type Model interface {
	ContextTokens() int
	OutputTokens() int
	Efforts() []Effort
	ReadsImages() bool
	Reply(context.Context, Request) (Reply, error)
}

type Request struct {
	SessionID SessionID
	Context   session.Context
	MaxTokens int
	Show      func(Delta)
}

type SessionID string

type Delta struct {
	Text      string
	Reasoning string
	Restarted bool
}

type Reply struct {
	Message  session.AssistantMessage
	Usage    Usage
	CutShort bool
}

type Usage struct {
	InputTokens  int
	CachedTokens int
	OutputTokens int
}

type Failure interface {
	error
	Retryable() bool
	RetryDelay() time.Duration
	ContextTooLong() bool
}
