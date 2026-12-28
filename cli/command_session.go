package main

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (c *chat) compact(string) {
	if c.lead.IsRunning() {
		c.feed.fail(errors.New(tr("compact_busy")))
		return
	}
	lead := c.lead
	c.inBackground("summarizing the conversation", func(ctx context.Context) (report func(), err error) {
		return func() { c.feed.note(tr("note_summarized")) }, lead.Compact(ctx)
	})
}

func (c *chat) startNew(string) { c.open(agent.Start, "") }

func (c *chat) chooseSession(string) {
	sessions, err := c.launch.sessionsHere()
	sessions = slices.DeleteFunc(sessions, func(one session.Overview) bool { return one.Path == c.lead.SessionPath() })
	if err != nil {
		c.feed.fail(err)
		return
	}
	var resumable []session.Overview
	var choices []choice
	for _, one := range sessions {
		description := clean(one.Title)
		if description == "" {
			description = clean(one.FirstMessage)
		}
		if description == "" {
			continue
		}
		resumable = append(resumable, one)
		choices = append(choices, {label: formatSessionTime(one.LastUsed), description: description})
	}
	if len(resumable) == 0 {
		c.feed.fail(errNoSession())
		return
	}
	resume := func(index int) { c.open(resuming(resumable[index].Path), "") }
	c.pick(&picker{title: tr("picker_session"), choices: choices, done: func(answer picked) { answer.first(resume) }})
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
		err = errors.New(tr("goal_edit_usage"))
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
		text = ""
	} else if rest, isHere := strings.CutPrefix(text, "here "); isHere {
		directory = c.launch.options.Directory
		text = strings.TrimSpace(rest)
	} else if text != "" {
		value, err := strconv.Atoi(text)
		if err != nil || value < 1 {
			c.feed.fail(errors.New(tr("clean_usage")))
			return
		}
		keep = value
		text = ""
	}
	if text != "" && directory != "" {
		value, err := strconv.Atoi(text)
		if err != nil || value < 1 {
			c.feed.fail(errors.New(tr("clean_usage")))
			return
		}
		keep = value
	}
	root := agent.SessionsFolder(c.launch.options.Home)
	removed, err := session.Prune(root, directory, keep)
	if err != nil {
		c.feed.fail(err)
		return
	}
	scope := tr("clean_scope_all")
	if directory != "" {
		scope = tr("clean_scope_here")
	}
	if len(removed) == 0 {
		c.feed.note(trf("clean_empty_fmt", keep, scope))
		return
	}
	dirs := map[string]bool{}
	for _, one := range removed {
		dirs[one.Directory] = true
	}
	if activeLanguage == "en" {
		sessionWord, directoryWord := pluralWord(len(removed), "session", "sessions"), pluralWord(len(dirs), "directory", "directories")
		c.feed.note(trf("clean_done_en_fmt", len(removed), sessionWord, len(dirs), directoryWord, keep, scope))
		return
	}
	c.feed.note(trf("clean_done_fmt", len(removed), len(dirs), keep, scope))
}

func pluralWord(count int, singular, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}
