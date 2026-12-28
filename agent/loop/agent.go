package loop

import (
	"context"
	"errors"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/session"
)

var ErrRunning = errors.New("the agent is working; interrupt it or wait first")

type Options struct {
	Session   *session.Session
	SessionID SessionID
	Model     Model
	Tools     []Tool
	Reminder  func() string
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
	isReading bool
	isClosed  bool
}

func New(options Options) *Agent {
	created := &Agent{
		options:  options,
		arrived:  make(chan struct{}),
		idle:     make(chan struct{}),
		stopTurn: func() {},
	}
	close(created.idle)
	created.setTools(options.Tools)
	return created
}

func (a *Agent) setTools(tools []Tool) {
	a.tools = make(map[session.ToolName]Tool)
	for _, tool := range tools {
		a.tools[session.ToolName(tool.Name())] = tool
	}
}

// WithIdle runs change only while the loop is idle and installs the returned
// tools atomically. Sends and model changes wait on the loop mutex while
// change runs, and an active turn returns ErrRunning without running it.
func (a *Agent) WithIdle(change func() ([]Tool, error)) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.isRunning || a.isReading || a.isClosed {
		return ErrRunning
	}
	tools, err := change()
	if err != nil {
		return err
	}
	a.options.Tools = tools
	a.setTools(tools)
	return nil
}

func (a *Agent) ChangeModel(change func() (Model, []Tool, error)) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.isRunning {
		return ErrRunning
	}
	model, tools, err := change()
	if err != nil {
		return err
	}
	a.options.Model = model
	a.setTools(tools)
	return nil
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
