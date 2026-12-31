package agent

import (
	"cmp"
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/mcp"
	"github.com/jeonghyeon-net/whale/agent/tool/bash"
	"github.com/jeonghyeon-net/whale/agent/tool/web_search"
)

const LeadName Name = "lead"

type team struct {
	options       Options
	opening       sync.Mutex
	models        map[Route]*model
	serversLoaded chan struct{}
	servers       *mcp.Servers
	lifetime      context.Context
	stop          context.CancelFunc
	goal          savedGoal
	goalStarting  bool
	lead          *Agent
	showing       sync.Mutex
	mutex         sync.Mutex
	members       []*member
	pendingNames  map[Name]struct{}
	isClosed      bool
	reloading     bool
	reloaded      chan struct{}
	tasks         sync.WaitGroup
	closeErrors   []error
}

type member struct {
	name        Name
	description string
	path        string
	sessionID   loop.SessionID
	model       *model
	awake       *Agent
	jobs        *bash.Jobs
	changing    bool
	changed     chan struct{}
}

func (m *member) beginChangingLocked() {
	m.changing = true
	m.changed = make(chan struct{})
}

func (m *member) endChangingLocked() {
	m.changing = false
	close(m.changed)
	m.changed = nil
}

func newTeam(options Options) *team {
	if options.SearchServices == nil {
		options.SearchServices = web_search.DefaultServices()
	}
	options.Location = cmp.Or(options.Location, time.Local)
	created := &team{
		options: options, models: map[Route]*model{},
		pendingNames: map[Name]struct{}{},
	}
	created.lifetime, created.stop = context.WithCancel(context.Background())
	return created
}

func (t *team) openServers(ctx context.Context) *mcp.Servers {
	startup, cancel := context.WithCancelCause(t.lifetime)
	if err := ctx.Err(); err != nil {
		cancel(err)
	}
	stop := context.AfterFunc(ctx, func() { cancel(context.Cause(ctx)) })
	defer stop()
	forAll := filepath.Join(t.options.Home, ".whale", "mcp.json")
	forProject := filepath.Join(t.options.Directory, ".mcp.json")
	return mcp.Open(startup, t.options.Directory, outputBytes(cmp.Or(t.options.ContextTokens, DefaultContextTokens)), forAll, forProject)
}

func (t *team) waitServers(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	loaded := t.serversLoaded
	if loaded == nil {
		return nil
	}
	select {
	case <-loaded:
		return ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (t *team) newAgent(name Name, model *model) *Agent {
	return t.newAgentWith(bash.NewJobs(), name, model)
}

func (t *team) newAgentWith(jobs *bash.Jobs, name Name, model *model) *Agent {
	created := &Agent{name: name, team: t, jobs: jobs, clock: clock{location: t.options.Location}}
	created.use(model)
	return created
}

func (t *team) show(from *Agent, event loop.Event) {
	t.showing.Lock()
	t.options.Show(from.name, event)
	t.showing.Unlock()
	finished, isFinished := event.(loop.TurnFinished)
	if !isFinished {
		return
	}
	if from != t.lead {
		t.lead.loop.Notify(from.finishedNotice(finished))
	}
	t.continueAfter(from, finished.Err)
}

func (t *team) sleepIfIdle(finished *Agent) {
	t.mutex.Lock()
	member := t.find(finished.name)
	if member == nil || t.isClosed || member.changing || member.awake != finished {
		t.mutex.Unlock()
		return
	}
	member.beginChangingLocked()
	t.tasks.Add(1)
	t.mutex.Unlock()
	if finished.isBusy() {
		t.mutex.Lock()
		member.endChangingLocked()
		t.mutex.Unlock()
		t.tasks.Done()
		return
	}
	t.mutex.Lock()
	if t.isClosed || member.awake != finished {
		member.endChangingLocked()
		t.mutex.Unlock()
		t.tasks.Done()
		return
	}
	member.awake, member.jobs = nil, finished.jobs
	t.mutex.Unlock()
	finished.loop.Close()
	closeErr := finished.session.Close()
	t.mutex.Lock()
	if closeErr != nil {
		t.closeErrors = append(t.closeErrors, closeErr)
	}
	member.endChangingLocked()
	t.mutex.Unlock()
	t.tasks.Done()
}

func (t *team) goTask(task func()) bool {
	t.mutex.Lock()
	if t.isClosed {
		t.mutex.Unlock()
		return false
	}
	t.tasks.Add(1)
	t.mutex.Unlock()
	go func() {
		defer t.tasks.Done()
		task()
	}()
	return true
}

func (t *team) close() error {
	t.mutex.Lock()
	t.isClosed = true
	remaining := t.awakeAgentsLocked()
	asleepJobs := make([]*bash.Jobs, 0, len(t.members))
	for _, member := range t.members {
		if member.awake == nil && member.jobs != nil {
			asleepJobs = append(asleepJobs, member.jobs)
		}
	}
	t.mutex.Unlock()
	var group sync.WaitGroup
	stopErrors := make([]error, len(remaining))
	for index, awake := range remaining {
		group.Go(func() { stopErrors[index] = awake.stop() })
	}
	group.Wait()
	t.stop()
	t.tasks.Wait()
	t.mutex.Lock()
	closeErrors := slices.Clone(t.closeErrors)
	t.mutex.Unlock()
	for _, jobs := range asleepJobs {
		jobs.Close()
	}
	if loaded := t.serversLoaded; loaded != nil {
		<-loaded
	}
	if t.servers != nil {
		t.servers.Close()
	}
	return errors.Join(append(closeErrors, stopErrors...)...)
}

func (t *team) isAnyMemberBusy() bool {
	t.mutex.Lock()
	awake := t.awakeAgentsLocked()
	t.mutex.Unlock()
	for _, one := range awake {
		if one.isBusy() {
			return true
		}
	}
	return false
}

func (t *team) awakeMembers() []*member {
	return slices.DeleteFunc(slices.Clone(t.members), func(one *member) bool { return one.awake == nil })
}

func (t *team) awakeAgentsLocked() []*Agent {
	awake := make([]*Agent, 0, len(t.members))
	for _, member := range t.members {
		if member.awake != nil {
			awake = append(awake, member.awake)
		}
	}
	return awake
}
