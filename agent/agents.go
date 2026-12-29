package agent

import (
	"context"
	"fmt"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type agents struct {
	self *Agent
}

func (a agents) Message(_ context.Context, name, text string) error {
	team := a.self.team
	text = fmt.Sprintf("Agent %s sent a message: %s", a.self.name, text)
	if Name(name) == a.self.name {
		return fmt.Errorf("you are agent %q", name)
	}
	if Name(name) == LeadName {
		team.lead.loop.Notify(text)
		return nil
	}
	team.mutex.Lock()
	defer team.mutex.Unlock()
	return team.deliver(Name(name), text)
}

func (t *team) deliver(name Name, text string) error {
	member := t.find(name)
	if member == nil {
		return unknownAgent(name)
	}
	if err := t.wake(member); err != nil {
		return err
	}
	member.awake.loop.Send({Text: text})
	return nil
}

func (t *team) wake(asleep *member) error {
	if t.isClosed {
		return errClosed
	}
	if asleep.awake != nil {
		return nil
	}
	woken := t.newAgentWith(asleep.jobs, asleep.name, asleep.model)
	opened, err := session.Open(asleep.path, woken.sessionOptions(asleep.model))
	if err != nil {
		return err
	}
	if err := opened.Configure(asleep.model.setup); err != nil {
		opened.Close()
		return err
	}
	woken.run(opened, asleep.sessionID)
	asleep.awake = woken
	return nil
}

func (a agents) Interrupt(name string) error {
	team := a.self.team
	team.mutex.Lock()
	defer team.mutex.Unlock()
	member := team.find(Name(name))
	if member == nil || a.self != team.lead {
		return unknownAgent(Name(name))
	}
	if member.awake != nil {
		member.awake.Interrupt()
		member.awake.jobs.KillAll("the agent was interrupted")
	}
	return nil
}

func unknownAgent(name Name) error {
	return fmt.Errorf("there is no agent %q under you; list_agents shows the names", name)
}

func (a agents) List() string {
	team := a.self.team
	team.mutex.Lock()
	defer team.mutex.Unlock()
	lines := []string{describe(LeadName, team.lead, "root agent")}
	for _, member := range team.members {
		lines = append(lines, describe(member.name, member.awake, member.description))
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
