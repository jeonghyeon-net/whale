package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type agents struct {
	self *Agent
}

func (a agents) Message(ctx context.Context, name, text string) error {
	team := a.self.team
	text = fmt.Sprintf("Agent %s sent a message: %s", a.self.name, text)
	if Name(name) == a.self.name {
		return fmt.Errorf("you are agent %q", name)
	}
	if Name(name) == LeadName {
		team.lead.loop.Notify(text)
		return nil
	}
	return team.deliver(ctx, Name(name), text)
}

func (t *team) deliver(ctx context.Context, name Name, text string) error {
	for {
		t.mutex.Lock()
		if t.isClosed {
			t.mutex.Unlock()
			return errClosed
		}
		if t.reloading {
			reloaded := t.reloaded
			t.mutex.Unlock()
			select {
			case <-reloaded:
			case <-ctx.Done():
				return ctx.Err()
			case <-t.lifetime.Done():
				return errClosed
			}
			continue
		}
		member := t.find(name)
		if member == nil {
			t.mutex.Unlock()
			return unknownAgent(name)
		}
		if member.changing {
			changed := member.changed
			t.mutex.Unlock()
			select {
			case <-changed:
			case <-ctx.Done():
				return ctx.Err()
			case <-t.lifetime.Done():
				return errClosed
			}
			continue
		}
		if member.awake != nil {
			awake := member.awake
			member.beginChangingLocked()
			t.mutex.Unlock()
			awake.loop.Send({Text: text})
			t.mutex.Lock()
			member.endChangingLocked()
			t.mutex.Unlock()
			t.sleepIfIdle(awake)
			return nil
		}
		memberName, path, sessionID, model, jobs := member.name, member.path, member.sessionID, member.model, member.jobs
		member.beginChangingLocked()
		t.tasks.Add(1)
		t.mutex.Unlock()

		woken := &Agent{name: memberName, team: t, jobs: jobs, clock: clock{location: t.options.Location}}
		woken.model.Store(model)
		opened, err := session.Open(path, woken.sessionOptions(model))
		if err == nil {
			if configureErr := opened.Configure(model.setup); configureErr != nil {
				err = errors.Join(configureErr, opened.Close())
				opened = nil
			}
		}

		t.mutex.Lock()
		if err == nil && t.isClosed {
			err = errClosed
		}
		if err == nil {
			woken.run(opened, sessionID)
			woken.use(model)
			member.awake = woken
		}
		if err != nil {
			member.endChangingLocked()
			t.mutex.Unlock()
			if opened != nil {
				err = errors.Join(err, opened.Close())
			}
			t.tasks.Done()
			return err
		}
		t.mutex.Unlock()
		woken.loop.Send({Text: text})
		t.mutex.Lock()
		member.endChangingLocked()
		t.mutex.Unlock()
		t.sleepIfIdle(woken)
		t.tasks.Done()
		return nil
	}
}

func (a agents) Interrupt(name string) error {
	team := a.self.team
	team.mutex.Lock()
	member := team.find(Name(name))
	if member == nil || a.self != team.lead {
		team.mutex.Unlock()
		return unknownAgent(Name(name))
	}
	awake := member.awake
	team.mutex.Unlock()
	if awake != nil {
		awake.Interrupt()
		if awake.jobs != nil {
			awake.jobs.KillAll("the agent was interrupted")
		}
	}
	return nil
}

func unknownAgent(name Name) error {
	return fmt.Errorf("there is no agent %q under you; list_agents shows the names", name)
}

func (a agents) List() string {
	team := a.self.team
	type entry struct {
		name        Name
		awake       *Agent
		description string
	}
	team.mutex.Lock()
	entries := make([]entry, 0, len(team.members)+1)
	entries = append(entries, entry{name: LeadName, awake: team.lead, description: "root agent"})
	for _, member := range team.members {
		entries = append(entries, entry{name: member.name, awake: member.awake, description: member.description})
	}
	team.mutex.Unlock()
	lines := make([]string, 0, len(entries))
	for _, one := range entries {
		lines = append(lines, describe(one.name, one.awake, one.description))
	}
	return strings.Join(lines, "\n")
}

func describe(name Name, awake *Agent, description string) string {
	status := "inactive"
	switch {
	case awake == nil:
	case awake.loop.IsRunning():
		status = "running"
	case awake.jobs.AreRunning():
		status = "waiting for its background jobs"
	}
	return fmt.Sprintf("%s [%s] — %s", name, status, description)
}
