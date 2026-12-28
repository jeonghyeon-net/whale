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
	next := a.firstInput()
	err = a.options.Session.Append(next.message)
	if hasUnread && errors.Is(err, session.ErrMessageTooLarge) {
		return false, nil
	}
	a.removeFirstInput()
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

func (a *Agent) firstInput() input {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.inbox[0]
}

func (a *Agent) removeFirstInput() {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.inbox = a.inbox[1:]
}
