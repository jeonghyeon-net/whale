package agent

import (
	"context"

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
	model     *model
	clock     clock
	loop      *loop.Agent
	jobs      *bash.Jobs
}

func (a *Agent) Send(content ...session.Content) {
	a.loop.Send(content...)
	a.jobs.StopWaiting()
}

func (a *Agent) TakeBack() bool                 { return a.loop.TakeBack() }
func (a *Agent) ReadsImages() bool              { return a.model.ReadsImages() }
func (a *Agent) Interrupt()                     { a.loop.Interrupt() }
func (a *Agent) Wait(ctx context.Context) error { return a.loop.Wait(ctx) }
func (a *Agent) SessionPath() string            { return a.session.Path() }
func (a *Agent) Problems() []error              { return a.team.servers.Problems() }

func (a *Agent) Close() error {
	a.loop.Close()
	a.team.close()
	return a.stop()
}

func (a *Agent) stop() error {
	a.loop.Close()
	a.jobs.Close()
	return a.session.Close()
}

func (a *Agent) Route() Route                      { return a.model.route }
func (a *Agent) ContextTokens() int                { return a.model.ContextTokens() }
func (a *Agent) Efforts() []loop.Effort            { return a.model.Efforts() }
func (a *Agent) Compact(ctx context.Context) error { return a.session.Compact(ctx) }
func (a *Agent) DescribeJobs() string              { return a.jobs.List() }
func (a *Agent) DescribeAgents() string            { return agents{a}.List() }

func (a *Agent) ChangeModel(ctx context.Context, route Route) error {
	next, err := a.team.openModel(ctx, route)
	if err != nil {
		return err
	}
	return a.loop.ChangeModel(func() (loop.Model, []loop.Tool, error) {
		a.model = next
		return next, a.tools(), a.session.ChangeModel(a.sessionOptions(), next.setup)
	})
}

func (a *Agent) Messages() []session.Message { return a.session.Messages() }
func (a *Agent) AreJobsRunning() bool        { return a.jobs.AreRunning() }
func (a *Agent) IsPursuingGoal() bool        { return a.team.goal.isActive() }
func (a *Agent) IsRunning() bool             { return a.loop.IsRunning() }

func (a *Agent) IsAnyoneBusy() bool {
	return a.team.isAnyMemberBusy() || a.isBusy() || a.team.goal.isActive()
}

func (a *Agent) isBusy() bool {
	return a.jobs.AreRunning() || a.loop.IsRunning()
}

func (a *Agent) run(opened *session.Session, id loop.SessionID) {
	a.session, a.sessionID = opened, id
	a.loop = loop.New({
		Session:   opened,
		SessionID: id,
		Model:     a.model,
		Tools:     a.tools(),
		Reminder:  a.clock.remind,
		Show:      func(event loop.Event) { a.team.show(a, event) },
	})
}

func (a *Agent) sessionOptions() session.Options {
	return {ContextTokens: a.model.ContextTokens(), OutputTokens: a.model.OutputTokens(), Summarize: a.summarize}
}

func (a *Agent) summarize(ctx context.Context, request session.SummaryRequest) (string, error) {
	return loop.Summarize(ctx, a.model, a.sessionID, request)
}
