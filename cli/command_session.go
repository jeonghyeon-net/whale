package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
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

func (c *chat) cleanSessions(argument string) {
	keep := c.launch.sessionKeep
	if keep <= 0 {
		keep = defaultSessionKeep
	}
	directory := ""
	text := strings.TrimSpace(argument)
	if text == "here" {
		directory = c.launch.options.Directory
	} else if rest, isHere := strings.CutPrefix(text, "here "); isHere {
		directory = c.launch.options.Directory
		text = strings.TrimSpace(rest)
	} else if text != "" {
		value, err := strconv.Atoi(text)
		if err != nil || value < 1 {
			c.feed.fail(errors.New("say how many recent sessions to keep: /clean [N], or /clean here [N]"))
			return
		}
		keep = value
		text = ""
	}
	if text != "" && directory != "" {
		value, err := strconv.Atoi(text)
		if err != nil || value < 1 {
			c.feed.fail(errors.New("say how many recent sessions to keep: /clean [N], or /clean here [N]"))
			return
		}
		keep = value
	}
	root := agent.SessionsFolder(c.launch.options.Home)
	removed, err := session.Prune(root, directory, keep)
	if err != nil {
		c.feed.fail(err)
	}
	scope := "overall"
	if directory != "" {
		scope = "in this directory"
	}
	if len(removed) == 0 {
		c.feed.note(fmt.Sprintf("No old sessions to clean (keeping the newest %d %s).", keep, scope))
		return
	}
	dirs := map[string]bool{}
	for _, one := range removed {
		dirs[one.Directory] = true
	}
	c.feed.note(fmt.Sprintf("Cleaned %d old session%s across %d director%s (keeping the newest %d %s).", len(removed), plural(len(removed)), len(dirs), map[bool]string{true: "y", false: "ies"}[len(dirs) == 1], keep, scope))
}

func plural(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}
