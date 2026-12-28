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
	loop      *loop.Agent
	jobs      *bash.Jobs
}

func (a *Agent) Send(content ...session.Content) {
	a.loop.Send(content...)
	a.jobs.StopWaiting()
}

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

func (a *Agent) IsRunning() bool { return a.loop.IsRunning() }

func (a *Agent) IsAnyoneBusy() bool {
	return a.team.isAnyMemberBusy() || a.isBusy()
}

func (a *Agent) isBusy() bool {
	return a.jobs.AreRunning() || a.loop.IsRunning()
}

func (a *Agent) run(opened *session.Session, id loop.SessionID) {
	a.session, a.sessionID = opened, id
	a.loop = loop.New({
		Session:   opened,
		SessionID: id,
		Model:     a.team.options.Model,
		Tools:     a.tools(),
		Show:      func(event loop.Event) { a.team.show(a, event) },
	})
}

func (a *Agent) sessionOptions() session.Options {
	model := a.team.options.Model
	return {ContextTokens: model.ContextTokens(), OutputTokens: model.OutputTokens(), Summarize: a.summarize}
}

func (a *Agent) summarize(ctx context.Context, request session.SummaryRequest) (string, error) {
	return loop.Summarize(ctx, a.team.options.Model, a.sessionID, request)
}
