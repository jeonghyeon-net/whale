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
	schemas   map[session.ToolName]fitSchema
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
	changing  bool
	changed   chan struct{}

	hasPostponed bool
}

func New(options Options) *Agent {
	if options.Reminder == nil {
		options.Reminder = func() string { return "" }
	}
	if options.Show == nil {
		options.Show = func(Event) {}
	}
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
	a.schemas = make(map[session.ToolName]fitSchema)
	for _, tool := range tools {
		name := session.ToolName(tool.Name())
		a.tools[name] = tool
		a.schemas[name] = parseFitSchema(tool.Parameters())
	}
}

func (a *Agent) ChangeModel(change func() (Model, []Tool, error)) error {
	a.mutex.Lock()
	a.waitChangeLocked()
	if a.isRunning || a.isClosed {
		a.mutex.Unlock()
		return ErrRunning
	}
	a.changing = true
	a.changed = make(chan struct{})
	a.mutex.Unlock()

	var model Model
	var tools []Tool
	completed := false
	defer func() {
		a.mutex.Lock()
		if completed && !a.isClosed {
			a.options.Model = model
			a.setTools(tools)
		}
		a.changing = false
		close(a.changed)
		a.changed = nil
		a.mutex.Unlock()
	}()
	var err error
	model, tools, err = change()
	if err != nil {
		return err
	}
	completed = true
	return nil
}

func (a *Agent) waitChangeLocked() {
	for a.changing {
		changed := a.changed
		a.mutex.Unlock()
		<-changed
		a.mutex.Lock()
	}
}

func (a *Agent) Interrupt() {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.stopTurn()
}

func (a *Agent) Close() {
	a.mutex.Lock()
	a.waitChangeLocked()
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
