package agent

import (
	"context"
	"slices"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/mcp"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/skill"
	"github.com/jeonghyeon-net/whale/agent/tool/bash"
)

const LeadName Name = "lead"

type team struct {
	options  Options
	setup    session.Setup
	skills   skill.Skills
	servers  *mcp.Servers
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
	awake       *Agent
}

func (t *team) newAgent(name Name) *Agent {
	created := &Agent{name: name, team: t}
	created.jobs = bash.NewJobs(func(notice string) { created.loop.Notify(notice) }, t.options.MaxOutputBytes)
	return created
}

func (t *team) show(from *Agent, event loop.Event) {
	t.showing.Lock()
	t.options.Show(from.name, event)
	t.showing.Unlock()
	if finished, isFinished := event.(loop.TurnFinished); isFinished && from != t.lead {
		t.lead.loop.Notify(from.finishedNotice(finished))
		go t.sleepWhenIdle(from)
	}
}

func (t *team) sleepWhenIdle(finished *Agent) {
	finished.loop.Wait(context.Background())
	t.mutex.Lock()
	defer t.mutex.Unlock()
	member := t.find(finished.name)
	if !t.isClosed && member.awake == finished && !finished.isBusy() {
		member.awake = nil
		finished.stop()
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
