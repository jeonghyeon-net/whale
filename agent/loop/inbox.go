package loop

import (
	"context"
	"errors"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type input struct {
	message    session.UserMessage
	isFromUser bool
}

func (a *Agent) Send(content ...session.Content) {
	a.receive({message: {Content: content}, isFromUser: true})
}

func (a *Agent) Notify(text string) {
	a.receive({message: {Content: {{Text: text}}}})
}

func (a *Agent) receive(received input) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.isClosed {
		return
	}
	a.inbox = append(a.inbox, received)
	close(a.arrived)
	a.arrived = make(chan struct{})
	if !a.isRunning {
		a.isRunning = true
		a.idle = make(chan struct{})
		go a.run()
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

func (a *Agent) readInbox(hasUnread bool) error {
	var err error
	for hasMore := a.hasInput(); hasMore; hasUnread = true {
		hasMore, err = a.readFirstInput(hasUnread)
	}
	return err
}

func (a *Agent) readFirstInput(hasUnread bool) (hasMore bool, err error) {
	next, found := a.startReading()
	if !found {
		return false, nil
	}
	err = a.options.Session.Append(next.message)
	isPostponed := hasUnread && errors.Is(err, session.ErrMessageTooLarge)
	a.endReading(isPostponed)
	if isPostponed {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	a.repeats.forgetAfter(next)
	a.show(InputRead{next.message})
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

func (a *Agent) startReading() (first input, found bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if len(a.inbox) == 0 {
		return {}, false
	}
	a.isReading = true
	return a.inbox[0], true
}

func (a *Agent) endReading(isPostponed bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.isReading = false
	if !isPostponed {
		a.inbox = a.inbox[1:]
	}
}
