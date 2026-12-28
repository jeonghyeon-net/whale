package main

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (c *chat) compact(string) {
	lead := c.lead
	c.inBackground("summarizing the conversation", func(ctx context.Context) (report func(), err error) {
		return func() { c.feed.note("the conversation was summarized") }, lead.Compact(ctx)
	})
}

func (c *chat) startNew(string) { c.open(agent.Start, "") }

func (c *chat) chooseSession(string) {
	sessions, err := c.launch.sessionsHere()
	sessions = slices.DeleteFunc(sessions, func(one session.Overview) bool { return one.Path == c.lead.SessionPath() })
	if err != nil || len(sessions) == 0 {
		c.feed.fail(errors.Join(errNoSession, err))
		return
	}
	var choices []choice
	for _, one := range sessions {
		description := clean(one.Title)
		if description == "" {
			description = clean(one.FirstMessage)
		}
		choices = append(choices, {label: one.LastUsed.Format("01-02 15:04"), description: description})
	}
	resume := func(index int) { c.open(resuming(sessions[index].Path), "") }
	c.pick(&picker{title: "Session", choices: choices, done: func(answer picked) { answer.first(resume) }})
}

func (l launch) sessionsHere() ([]session.Overview, error) {
	recent, err := session.Recent(agent.SessionsFolder(l.options.Home), math.MaxInt)
	return slices.DeleteFunc(recent, func(one session.Overview) bool { return one.Directory != l.options.Directory }), err
}

func (c *chat) steerGoal(argument string) {
	action, objective, _ := strings.Cut(argument, " ")
	objective = strings.TrimSpace(objective)
	var err error
	switch {
	case argument == "":
	case argument == "pause":
		err = c.lead.PauseGoal()
	case argument == "resume":
		err = c.lead.ResumeGoal()
	case argument == "clear":
		err = c.lead.ClearGoal()
	case argument == "edit":
		err = errors.New("say what the goal should be: /goal edit <objective>")
	case action == "edit":
		err = c.lead.EditGoal(objective)
	default:
		err = c.lead.SetGoal(argument)
	}
	if err != nil {
		c.feed.fail(err)
		return
	}
	c.feed.note(c.lead.DescribeGoal())
}
