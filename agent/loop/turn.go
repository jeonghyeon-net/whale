package loop

import (
	"context"
	"errors"

	"github.com/jeonghyeon-net/whale/agent/hooks"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (a *Agent) run(ctx context.Context) {
	for hasTurn := true; hasTurn; ctx, hasTurn = a.nextTurn() {
		a.show(TurnStarted{})
		if a.options.Subagent {
			a.Observe(ctx, hooks.Payload{Event: hooks.SubagentStart})
		}
		answer, err := a.turn(ctx)
		if a.options.Hooks != nil && ctx.Err() == nil {
			p := hooks.Payload{Event: hooks.Stop, Answer: answer}
			if err != nil {
				p.Event = hooks.StopFailure
				p.Failure = err.Error()
			}
			a.Observe(ctx, p)
			if a.options.Subagent {
				p.Event = hooks.SubagentStop
				a.Observe(ctx, p)
			}
		}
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
	return a.startTurn(), true
}

func (a *Agent) startTurn() context.Context {
	ctx, stop := context.WithCancel(context.Background())
	a.isReading, a.stopTurn = true, stop
	for index := range a.inbox {
		a.inbox[index].startsTheRun = true
	}
	return ctx
}

func (a *Agent) turn(ctx context.Context) (answer string, err error) {
	var last session.AssistantMessage
	hasUnread := !a.hasPostponed && a.options.Session.HasUnread()
	for hasWork := true; hasWork && err == nil; hasWork = hasUnread || a.claimInput() {
		last, err = a.readInboxAndStep(ctx, hasUnread)
		hasUnread = len(last.ToolCalls) > 0
	}
	return last.Text, err
}

func (a *Agent) readInboxAndStep(ctx context.Context, hasUnread bool) (session.AssistantMessage, error) {
	if err := a.readInbox(ctx, hasUnread); err != nil {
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
	err := a.options.Session.Append(session.UserMessage{Content: {{Text: text}}, IsNotice: true})
	if errors.Is(err, session.ErrMessageTooLarge) {
		return nil
	}
	return err
}
