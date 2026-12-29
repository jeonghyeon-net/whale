package agent

import (
	"cmp"
	"context"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/jeonghyeon-net/whale/agent/hooks"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/mcp"
	"github.com/jeonghyeon-net/whale/agent/tool/bash"
	"github.com/jeonghyeon-net/whale/agent/tool/web_search"
)

const LeadName Name = "lead"

type team struct {
	hooks    *hooks.Manager
	options  Options
	opening  sync.Mutex
	models   map[Route]*model
	loading  sync.WaitGroup
	servers  *mcp.Servers
	lifetime context.Context
	stop     context.CancelFunc
	goal     savedGoal
	lead     *Agent
	showing  sync.Mutex
	mutex    sync.Mutex
	members  []*member
	isClosed bool
}

type member struct {
	name        Name
	description string
	path        string
	sessionID   loop.SessionID
	model       *model
	awake       *Agent
	jobs        *bash.Jobs
}

func newTeam(options Options) *team {
	if options.SearchServices == nil {
		options.SearchServices = web_search.DefaultServices()
	}
	options.Location = cmp.Or(options.Location, time.Local)
	created := &team{options: options, models: map[Route]*model{}}
	created.lifetime, created.stop = context.WithCancel(context.Background())
	return created
}

func (t *team) openServers() *mcp.Servers {
	forAll := filepath.Join(t.options.Home, ".whale", "mcp.json")
	forProject := filepath.Join(t.options.Directory, ".mcp.json")
	return mcp.Open(t.lifetime, t.options.Directory, outputBytes(cmp.Or(t.options.ContextTokens, DefaultContextTokens)), forAll, forProject)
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
	defer t.mutex.Unlock()
	member := t.find(finished.name)
	if member != nil && !t.isClosed && member.awake == finished && !finished.isBusy() {
		member.awake, member.jobs = nil, finished.jobs
		finished.loop.Close()
		finished.session.Close()
	}
}

func (t *team) close() {
	t.mutex.Lock()
	t.isClosed = true
	remaining := t.awakeMembers()
	t.mutex.Unlock()
	var group sync.WaitGroup
	for _, member := range remaining {
		group.Go(func() { member.awake.stop() })
	}
	group.Wait()
	t.stop()
	t.loading.Wait()
	t.servers.Close()
}

func (t *team) isAnyMemberBusy() bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return slices.ContainsFunc(t.awakeMembers(), func(one *member) bool { return one.awake.isBusy() })
}

func (t *team) awakeMembers() []*member {
	return slices.DeleteFunc(slices.Clone(t.members), func(one *member) bool { return one.awake == nil })
}
