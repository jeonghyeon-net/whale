package agent

import (
	"context"
	"errors"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/subagent"
	"github.com/jeonghyeon-net/whale/agent/tool/subagent_fork"
)

var errClosed = errors.New("whale is shutting down")

type subagents struct {
	parent *Agent
}

func (s subagents) Start(ctx context.Context, task subagent.Task) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	model, err := s.parent.modelFor(ctx, task)
	if err != nil {
		return "", err
	}
	open := func(created *Agent) (*session.Session, loop.SessionID, error) {
		opened, err := s.parent.session.Spawn(model.setup, created.sessionOptions(model))
		return opened, newSessionID(opened), err
	}
	return s.start(ctx, {name: Name(task.Name), description: task.Description, model: model}, task.Prompt, open)
}

func (s subagents) Fork(ctx context.Context, task subagent_fork.Task) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	open := func(created *Agent) (*session.Session, loop.SessionID, error) {
		opened, err := s.parent.session.Fork(created.sessionOptions(created.currentModel()))
		return opened, s.parent.sessionID, err
	}
	return s.start(ctx, {name: Name(task.Name), description: task.Description, model: s.parent.currentModel()}, task.Prompt, open)
}

func (s subagents) start(ctx context.Context, added member, prompt string, open func(*Agent) (*session.Session, loop.SessionID, error)) (string, error) {
	team := s.parent.team
	if s.parent != team.lead {
		return "", errors.New("a subagent cannot delegate: " + depthLimit)
	}
	team.mutex.Lock()
	if team.isClosed {
		team.mutex.Unlock()
		return "", errClosed
	}
	if err := ctx.Err(); err != nil {
		team.mutex.Unlock()
		return "", err
	}
	name, err := team.chooseName(added.name)
	if err != nil {
		team.mutex.Unlock()
		return "", err
	}
	team.pendingNames[name] = struct{}{}
	created := team.newAgent(name, added.model)
	team.tasks.Add(1)
	team.mutex.Unlock()
	dropPending := func() {
		team.mutex.Lock()
		delete(team.pendingNames, name)
		team.mutex.Unlock()
	}
	opened, id, err := open(created)
	if err != nil {
		created.jobs.Close()
		dropPending()
		team.tasks.Done()
		return "", err
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		closeErr := opened.Close()
		created.jobs.Close()
		dropPending()
		team.tasks.Done()
		return "", errors.Join(ctxErr, closeErr)
	}
	team.mutex.Lock()
	if team.isClosed {
		delete(team.pendingNames, name)
		team.mutex.Unlock()
		closeErr := opened.Close()
		created.jobs.Close()
		team.tasks.Done()
		return "", errors.Join(errClosed, closeErr)
	}
	delete(team.pendingNames, name)
	created.run(opened, id)
	added.name, added.path, added.sessionID, added.awake = name, opened.Path(), id, created
	added.beginChangingLocked()
	team.members = append(team.members, &added)
	team.mutex.Unlock()
	created.loop.Send({Text: firstMessage(name, prompt)})
	team.mutex.Lock()
	added.endChangingLocked()
	team.mutex.Unlock()
	team.sleepIfIdle(created)
	team.tasks.Done()
	return string(name), nil
}

func newSessionID(opened *session.Session) loop.SessionID {
	if opened == nil {
		return ""
	}
	return loop.SessionID(session.ID(opened.Path()))
}
