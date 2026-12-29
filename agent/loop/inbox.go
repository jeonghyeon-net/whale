package loop

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent/hooks"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type input struct {
	message       session.UserMessage
	isFromUser    bool
	startsTheRun  bool
	promptChecked bool
}

func (a *Agent) Send(content ...session.Content) {
	a.receive({message: {Content: content}, isFromUser: true})
}

func (a *Agent) Steer(content ...session.Content) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.stopTurn()
	a.receiveLocked({message: {Content: content}, isFromUser: true})
}

func (a *Agent) Notify(text string) {
	a.receive({message: {Content: {{Text: text}}, IsNotice: true}})
}

func (a *Agent) receive(received input) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.receiveLocked(received)
}

func (a *Agent) receiveLocked(received input) {
	if a.isClosed {
		return
	}
	a.inbox = append(a.inbox, received)
	close(a.arrived)
	a.arrived = make(chan struct{})
	if !a.isRunning {
		a.isRunning = true
		a.idle = make(chan struct{})
		go a.run(a.startTurn())
	}
}

func (a *Agent) WaitForInput(ctx context.Context, limit time.Duration) bool {
	a.mutex.Lock()
	hasInput, arrived := len(a.inbox) > 0, a.arrived
	a.mutex.Unlock()
	if hasInput {
		return true
	}
	select {
	case <-arrived:
		return true
	case <-time.After(limit):
	case <-ctx.Done():
	}
	return false
}

func (a *Agent) readInbox(ctx context.Context, hasUnread bool) error {
	var err error
	a.hasPostponed = false
	for hasMore := a.hasInput(); hasMore; hasUnread = true {
		hasMore, err = a.readFirstInput(ctx, hasUnread)
	}
	return err
}

func (a *Agent) readFirstInput(ctx context.Context, hasUnread bool) (hasMore bool, err error) {
	next, found := a.startReading(ctx)
	if !found {
		return false, nil
	}
	if next.isFromUser && !next.promptChecked && a.options.Hooks.Has(hooks.UserPromptSubmit) {
		var prompt strings.Builder
		for _, part := range next.message.Content {
			if prompt.Len() > 0 {
				prompt.WriteByte('\n')
			}
			prompt.WriteString(part.Text)
		}
		if err := a.hook(ctx, hooks.Payload{Event: hooks.UserPromptSubmit, Prompt: prompt.String()}); err != nil {
			a.endReading(false)
			a.show(InputRead{next.message})
			return false, err
		}
	}
	err = a.options.Session.Append(next.message)
	isPostponed := hasUnread && errors.Is(err, session.ErrMessageTooLarge)
	a.endReading(isPostponed)
	a.hasPostponed = isPostponed
	if isPostponed {
		return false, nil
	}
	a.show(InputRead{next.message})
	if err != nil {
		return false, err
	}
	a.repeats.forgetAfter(next)
	return a.hasInput(), nil
}

func (a *Agent) hasInput() bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return len(a.inbox) > 0
}

func (a *Agent) claimInput() (found bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.isReading = len(a.inbox) > 0
	return a.isReading
}

func (a *Agent) startReading(ctx context.Context) (first input, found bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if len(a.inbox) == 0 || ctx.Err() != nil && !a.inbox[0].startsTheRun {
		return {}, false
	}
	a.isReading = true
	return a.inbox[0], true
}

func (a *Agent) endReading(isPostponed bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.isReading = false
	if isPostponed {
		a.inbox[0].promptChecked = true
	} else {
		a.inbox[0] = input{}
		a.inbox = a.inbox[1:]
	}
}
