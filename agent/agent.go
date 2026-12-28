package agent

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/mcp"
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
	reload    sync.Mutex
}

func (a *Agent) Send(content ...session.Content) {
	a.loop.Send(content...)
	a.jobs.StopWaiting()
}

func (a *Agent) TakeBack() bool                 { return a.loop.TakeBack() }
func (a *Agent) ReadsImages() bool              { return a.currentModel().ReadsImages() }
func (a *Agent) Interrupt()                     { a.loop.Interrupt() }
func (a *Agent) Wait(ctx context.Context) error { return a.loop.Wait(ctx) }
func (a *Agent) SessionPath() string            { return a.session.Path() }
func (a *Agent) SessionTitle() string           { return a.session.Title() }
func (a *Agent) Problems() []error              { return a.team.servers.Problems() }

// ReloadMCPServers re-reads MCP configuration, reconnects servers, and updates
// the provider tool definitions and runtime tool map without restarting the
// session. Call it while the agent is idle.
func (a *Agent) ReloadMCPServers() error {
	a.reload.Lock()
	defer a.reload.Unlock()
	current := a.currentModel()
	if current == nil {
		return errors.New("no active model")
	}
	team := a.team
	// Load and handshake new servers outside the model/loop locks so keyboard
	// input, rendering, and /model stay responsive while a slow server starts.
	loaded := team.loadServers(current.maxOutputBytes)
	var (
		previous  *mcp.Servers
		installed bool
		err       error
	)
	a.changes.Lock()
	if a.currentModel() != current {
		// The model changed while servers were starting. Reconnect once with the
		// new model's output limit before installing tools.
		loaded.Close()
		current = a.currentModel()
		if current == nil {
			a.changes.Unlock()
			return errors.New("no active model")
		}
		loaded = team.loadServers(current.maxOutputBytes)
	}
	err = a.loop.WithIdle(func() ([]loop.Tool, error) {
		team.opening.Lock()
		previous = team.servers
		savedSetups := make(map[Route]session.Setup, len(team.models))
		for route, known := range team.models {
			savedSetups[route] = known.setup
		}
		team.servers = loaded
		for _, known := range team.models {
			known.setup = session.Setup{
				System: team.systemPrompt(known),
				Tools:  loop.Definitions(team.newAgent("", known).tools(known)),
			}
		}
		team.opening.Unlock()
		if err := a.session.Configure(a.currentModel().setup); err != nil {
			team.opening.Lock()
			team.servers = previous
			for route, saved := range savedSetups {
				if known := team.models[route]; known != nil {
					known.setup = saved
				}
			}
			team.opening.Unlock()
			return nil, err
		}
		installed = true
		return a.tools(a.currentModel()), nil
	})
	a.changes.Unlock()
	if err != nil {
		if !installed {
			loaded.Close()
		}
		return err
	}
	if previous != nil {
		previous.Close()
	}
	return errors.Join(loaded.Problems()...)
}

func (a *Agent) ForkSessionPath() (string, error) {
	forked, err := a.session.ForkSession(a.sessionOptions(a.currentModel()))
	if err != nil {
		return "", err
	}
	path := forked.Path()
	return path, forked.Close()
}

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
		Model:     a.currentModel(),
		Tools:     a.tools(a.currentModel()),
		Reminder:  a.clock.remind,
		Show:      func(event loop.Event) { a.team.show(a, event) },
	})
}

func (a *Agent) sessionOptions(model *model) session.Options {
	summarize := func(ctx context.Context, request session.SummaryRequest) (string, error) {
		if request.MaxTokens > maxSummaryMaxTokens {
			request.MaxTokens = maxSummaryMaxTokens
		}
		return loop.Summarize(ctx, model, a.sessionID, request)
	}
	return {ContextTokens: model.ContextTokens(), OutputTokens: model.OutputTokens(), Summarize: summarize}
}
