package agent

import (
	"context"
	"errors"
	"path/filepath"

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
	model, err := s.parent.modelFor(ctx, task)
	if err != nil {
		return "", err
	}
	open := func(created *Agent) (*session.Session, loop.SessionID, error) {
		opened, err := s.parent.session.Spawn(model.setup, created.sessionOptions(model))
		return opened, newSessionID(opened), err
	}
	return s.start({name: Name(task.Name), description: task.Description, model: model}, task.Prompt, open)
}

func (s subagents) Fork(_ context.Context, task subagent_fork.Task) (string, error) {
	open := func(created *Agent) (*session.Session, loop.SessionID, error) {
		opened, err := s.parent.session.Fork(created.sessionOptions(created.currentModel()))
		return opened, s.parent.sessionID, err
	}
	return s.start({name: Name(task.Name), description: task.Description, model: s.parent.currentModel()}, task.Prompt, open)
}

func (s subagents) start(added member, prompt string, open func(*Agent) (*session.Session, loop.SessionID, error)) (string, error) {
	team := s.parent.team
	if s.parent != team.lead {
		return "", errors.New("a subagent cannot delegate: " + depthLimit)
	}
	team.mutex.Lock()
	defer team.mutex.Unlock()
	if team.isClosed {
		return "", errClosed
	}
	name, err := team.chooseName(added.name)
	if err != nil {
		return "", err
	}
	created := team.newAgent(name, added.model)
	opened, id, err := open(created)
	if err != nil {
		return "", err
	}
	created.run(opened, id)
	added.name, added.path, added.sessionID, added.awake = name, opened.Path(), id, created
	team.members = append(team.members, &added)
	created.loop.Send({Text: firstMessage(name, prompt)})
	return string(name), nil
}

func newSessionID(opened *session.Session) loop.SessionID {
	if opened == nil {
		return ""
	}
	return loop.SessionID(filepath.Base(opened.Path()))
}
