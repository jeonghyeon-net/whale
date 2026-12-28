package agent

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

var errClosed = errors.New("whale is shutting down")

type subagentKind string

const (
	freshSubagent  subagentKind = "subagent"
	forkedSubagent subagentKind = "subagent_fork"
)

type subagents struct {
	parent *Agent
	kind   subagentKind
}

func (s subagents) Start(_ context.Context, name, description, prompt string) (string, error) {
	team := s.parent.team
	if s.parent != team.lead {
		return "", fmt.Errorf("a subagent cannot delegate: "+depthLimit, s.kind)
	}
	team.mutex.Lock()
	defer team.mutex.Unlock()
	if team.isClosed {
		return "", errClosed
	}
	chosen, err := team.chooseName(Name(name))
	if err != nil {
		return "", err
	}
	created := team.newAgent(chosen)
	opened, id, err := s.openSession(created.sessionOptions())
	if err != nil {
		return "", err
	}
	created.run(opened, id)
	team.members = append(team.members, &member{name: chosen, description: description, path: opened.Path(), sessionID: id, awake: created})
	created.loop.Send({Text: firstMessage(chosen, prompt)})
	return string(chosen), nil
}

func (s subagents) openSession(options session.Options) (*session.Session, loop.SessionID, error) {
	if s.kind == forkedSubagent {
		forked, err := s.parent.session.Fork(options)
		return forked, s.parent.sessionID, err
	}
	created, err := s.parent.session.Spawn(s.parent.team.setup, options)
	if err != nil {
		return nil, "", err
	}
	return created, loop.SessionID(filepath.Base(created.Path())), nil
}
