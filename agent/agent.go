package agent

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jeonghyeon-net/whale/agent/hooks"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/bash"
)

type Name string

type Agent struct {
	name      Name
	team      *team
	session   *session.Session
	sessionID loop.SessionID
	model     atomic.Pointer[model]
	clock     clock
	loop      *loop.Agent
	jobs      *bash.Jobs
	changes   sync.Mutex
	closeOnce sync.Once
	closeErr  error
}

func (a *Agent) Send(content ...session.Content) {
	a.loop.Send(content...)
	a.jobs.StopWaiting()
}

func (a *Agent) Steer(content ...session.Content) {
	a.loop.Steer(content...)
	a.jobs.StopWaiting()
}

func (a *Agent) TakeBack() bool                 { return a.loop.TakeBack() }
func (a *Agent) ReadsImages() bool              { return a.currentModel().ReadsImages() }
func (a *Agent) Interrupt()                     { a.loop.Interrupt() }
func (a *Agent) Wait(ctx context.Context) error { return a.loop.Wait(ctx) }
func (a *Agent) SessionPath() string            { return a.session.Path() }
func (a *Agent) SessionTitle() string           { return a.session.Title() }

func (a *Agent) Problems() []error {
	problems := slices.Clone(a.currentModel().servers.Problems())
	if a.team.goal.problem != nil {
		problems = append(problems, a.team.goal.problem)
	}
	return problems
}

func (a *Agent) HasBrokenServers() bool { return len(a.currentModel().servers.Problems()) > 0 }

func (a *Agent) ForkSessionPath() (string, error) {
	forked, err := a.session.ForkForUser(a.sessionOptions(a.currentModel()))
	if err != nil {
		return "", err
	}
	path := forked.Path()
	return path, forked.Close()
}

func (a *Agent) Close() error {
	a.closeOnce.Do(func() {
		a.loop.Close()
		a.team.close()
		a.closeErr = a.stop()
		if a.team.hooks != nil {
			// Closing must stay bounded even when a user command hangs.
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			a.loop.Observe(ctx, hooks.Payload{Event: hooks.SessionEnd, Reason: "close"})
			cancel()
			a.team.hooks.Close()
		}
	})
	return a.closeErr
}

func (a *Agent) stop() error {
	a.loop.Close()
	a.jobs.Close()
	return a.session.Close()
}

func (a *Agent) Route() Route                      { return a.currentModel().route }
func (a *Agent) ContextTokens() int                { return a.currentModel().ContextTokens() }
func (a *Agent) Efforts() []loop.Effort            { return a.currentModel().Efforts() }
func (a *Agent) Compact(ctx context.Context) error { return a.session.Compact(ctx) }
func (a *Agent) DescribeJobs() string              { return a.jobs.List() }
func (a *Agent) DescribeAgents() string            { return agents{a}.List() }

func (a *Agent) ChangeModel(ctx context.Context, route Route) error {
	a.changes.Lock()
	defer a.changes.Unlock()
	next, err := a.team.openModel(ctx, route)
	if err != nil {
		return err
	}
	err = a.loop.ChangeModel(func() (loop.Model, []loop.Tool, error) {
		return next, a.tools(next), a.session.ChangeModel(a.sessionOptions(next), next.setup)
	})
	if err != nil {
		return err
	}
	a.use(next)
	return nil
}

func (a *Agent) use(next *model) {
	a.model.Store(next)
	a.jobs.Serve(listener{a}, next.maxOutputBytes)
}

func (a *Agent) currentModel() *model { return a.model.Load() }

type listener struct{ agent *Agent }

func (l listener) Hear(notice string) { l.agent.loop.Notify(notice) }
func (l listener) Rest()              { l.agent.team.sleepIfIdle(l.agent) }

func (a *Agent) Messages() []session.Message { return a.session.Messages() }
func (a *Agent) AreJobsRunning() bool        { return a.jobs.AreRunning() }
func (a *Agent) IsPursuingGoal() bool        { return a.team.goal.isActive() }
func (a *Agent) IsRunning() bool             { return a.loop.IsRunning() }

func (a *Agent) IsAnyoneBusy() bool {
	return a.team.goal.isActive() || a.team.isAnyMemberBusy() || a.isBusy()
}

func (a *Agent) isBusy() bool {
	return a.jobs.AreRunning() || a.loop.IsRunning()
}

func (a *Agent) run(opened *session.Session, id loop.SessionID) {
	a.session, a.sessionID = opened, id
	a.loop = loop.New({
		Hooks:     a.team.hooks,
		Subagent:  a.name != LeadName,
		AgentName: string(a.name),
		Session:   opened,
		SessionID: id,
		Model:     a.currentModel(),
		Tools:     a.tools(a.currentModel()),
		Reminder:  a.clock.remind,
		Show:      func(event loop.Event) { a.team.show(a, event) },
	})
}

func (a *Agent) sessionOptions(model *model) session.Options {
	summarize := func(ctx context.Context, request session.SummaryRequest) (string, error) {
		a.loop.Observe(ctx, hooks.Payload{Event: hooks.PreCompact})
		text, err := loop.Summarize(ctx, model, a.sessionID, request)
		if err == nil {
			a.loop.Observe(ctx, hooks.Payload{Event: hooks.PostCompact})
		}
		return text, err
	}
	return {ContextTokens: model.ContextTokens(), OutputTokens: model.OutputTokens(), Summarize: summarize}
}
