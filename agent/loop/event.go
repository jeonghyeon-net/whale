package loop

import (
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type Event interface{ isEvent() }

type (
	TurnStarted struct{}
	HookFailed  struct{ Err error }
	InputRead   struct{ Message session.UserMessage }
	Shown       struct{ Delta }
	Replied     struct{ Reply }
	Retrying    struct {
		Cause error
		After time.Duration
	}
	ToolStarted  struct{ Call session.ToolCall }
	ToolFinished struct {
		CallID session.ToolCallID
		Result ToolText
		Files  []session.Content
		Err    error
	}
	TurnFinished struct {
		Answer string
		Err    error
	}
)

type ToolText string

func (TurnStarted) isEvent()  {}
func (HookFailed) isEvent()   {}
func (InputRead) isEvent()    {}
func (Shown) isEvent()        {}
func (Replied) isEvent()      {}
func (Retrying) isEvent()     {}
func (ToolStarted) isEvent()  {}
func (ToolFinished) isEvent() {}
func (TurnFinished) isEvent() {}
