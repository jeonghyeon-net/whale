package loop

import (
	"context"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type Options struct {
	Session   *session.Session
	SessionID SessionID
	Model     Model
	Tools     []Tool
	Show      func(Event)
}

type Agent struct {
	options   Options
	tools     map[session.ToolName]Tool
	repeats   repeats
	showing   sync.Mutex
	mutex     sync.Mutex
	inbox     []input
	arrived   chan struct{}
	idle      chan struct{}
	stopTurn  context.CancelFunc
	isRunning bool
	isClosed  bool
}

func New(options Options) *Agent {
	created := &Agent{
		options:  options,
		tools:    make(map[session.ToolName]Tool),
		arrived:  make(chan struct{}),
		idle:     make(chan struct{}),
		stopTurn: func() {},
	}
	close(created.idle)
	for _, tool := range options.Tools {
		created.tools[session.ToolName(tool.Name())] = tool
	}
	return created
}

func (a *Agent) Interrupt() {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.stopTurn()
}

func (a *Agent) Close() {
	a.mutex.Lock()
	a.isClosed = true
	a.stopTurn()
	idle := a.idle
	a.mutex.Unlock()
	<-idle
}

func (a *Agent) IsRunning() bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.isRunning
}

func (a *Agent) Wait(ctx context.Context) error {
	a.mutex.Lock()
	idle := a.idle
	a.mutex.Unlock()
	select {
	case <-idle:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (a *Agent) show(event Event) {
	a.showing.Lock()
	defer a.showing.Unlock()
	a.options.Show(event)
}
