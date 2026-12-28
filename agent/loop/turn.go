package loop

import (
	"context"
	"errors"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func (a *Agent) run() {
	for ctx, found := a.nextTurn(); found; ctx, found = a.nextTurn() {
		a.show(TurnStarted{})
		answer, err := a.turn(ctx)
		a.show(TurnFinished{Answer: answer, Err: err})
	}
}

func (a *Agent) nextTurn() (ctx context.Context, found bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.stopTurn()
	if a.isClosed || len(a.inbox) == 0 {
		a.isRunning = false
		close(a.idle)
		return nil, false
	}
	a.isReading = true
	ctx, a.stopTurn = context.WithCancel(context.Background())
	return ctx, true
}

func (a *Agent) turn(ctx context.Context) (answer string, err error) {
	var last session.AssistantMessage
	for hasWork := true; hasWork && err == nil; hasWork = len(last.ToolCalls) > 0 || a.claimInput() {
		last, err = a.readInboxAndStep(ctx, len(last.ToolCalls) > 0)
	}
	return last.Text, err
}

func (a *Agent) readInboxAndStep(ctx context.Context, hasUnread bool) (session.AssistantMessage, error) {
	if err := a.readInbox(hasUnread); err != nil {
		return {}, err
	}
	if err := a.remind(); err != nil {
		return {}, err
	}
	return a.step(ctx)
}

func (a *Agent) remind() error {
	text := a.options.Reminder()
	if text == "" {
		return nil
	}
	err := a.options.Session.Append(session.UserMessage{Content: {{Text: text}}})
	if errors.Is(err, session.ErrMessageTooLarge) {
		return nil
	}
	return err
}
