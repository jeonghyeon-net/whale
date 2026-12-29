package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (c *chat) compact(string) {
	if c.lead.IsRunning() {
		c.feed.fail(errors.New(say.compactBusy))
		return
	}
	lead := c.lead
	c.inBackground(say.busySummarizing, func(ctx context.Context) (report func(), err error) {
		return func() { c.feed.note(say.noteSummarized) }, lead.Compact(ctx)
	})
}

func (c *chat) startNew(string) { c.open(agent.Start, "") }

func (c *chat) chooseSession(argument string) {
	c.pickSession(argument == "all", "", nil)
}

func (c *chat) resumeAtStart() {
	c.launch.isResuming = false
	c.pickSession(true, c.launch.firstMessage, func() { c.open(c.launch.open, c.launch.firstMessage) })
}

func (c *chat) pickSession(all bool, firstMessage string, whenCanceled func()) {
	current := ""
	if c.lead != nil {
		current = c.lead.SessionPath()
	}
	sessions, err := c.launch.resumeList(all, current)
	if err != nil {
		c.feed.fail(err)
		if whenCanceled != nil {
			whenCanceled()
		}
		return
	}
	if len(sessions) == 0 {
		c.feed.fail(errNoSession())
		if whenCanceled != nil {
			whenCanceled()
		}
		return
	}
	resume := func(index int) {
		one := sessions[index]
		if one.Path == current || one.InUse() {
			return
		}
		if _, err := os.Stat(one.Directory); err != nil {
			c.feed.fail(err)
			return
		}
		c.openIn(one.Directory, resuming(one.Path), firstMessage)
	}
	p := c.launch.sessionPicker(sessions, all, current)
	p.done = func(answer picked) {
		if len(answer.indexes) > 0 {
			resume(answer.indexes[0])
			return
		}
		if whenCanceled != nil {
			whenCanceled()
		}
	}
	c.pick(p)
}

func (l launch) sessionPicker(sessions []session.Overview, all bool, current string) *picker {
	scope := shortPath(l.options.Home, l.options.Directory)
	if all {
		scope = "/resume all"
	}
	p := &picker{title: say.pickerSession + " · " + clean(scope)}
	for i, one := range sessions {
		item := l.sessionChoice(one, all)
		switch {
		case one.Path == current:
			p.current, item.tint = i, green
		case one.InUse():
			item.tint = yellow
		}
		p.choices = append(p.choices, item)
	}
	return p
}

func (l launch) sessionsHere() ([]session.Overview, error) {
	return l.resumeList(false, "")
}

func (l launch) resumeList(all bool, current string) ([]session.Overview, error) {
	recent, err := session.Recent(agent.SessionsFolder(l.options.Home), math.MaxInt)
	return slices.DeleteFunc(recent, func(one session.Overview) bool {
		if one.Path == current {
			return false
		}
		if !filepath.IsAbs(one.Directory) || (!all && one.Directory != l.options.Directory) {
			return true
		}
		return one.Name() == "" && (current == "" || !one.InUse())
	}), err
}

func (l launch) sessionChoice(one session.Overview, all bool) choice {
	id := session.ID(one.Path)
	label := formatSessionTime(one.LastUsed) + " · " + id[max(0, len(id)-8):]
	text := one.Name()
	if all {
		text = shortPath(l.options.Home, one.Directory) + " · " + text
	}
	return choice{label: clean(label), description: clean(text)}
}

func describeGoal(goal agent.Goal) string {
	if goal.Objective == "" {
		return say.goalNone
	}
	text := fmt.Sprintf(say.goalStatus, say.goalPhases[string(goal.Phase)], goal.Rounds(), goal.Objective)
	if goal.BlockedReason != "" {
		text += " — " + goal.BlockedReason
	}
	return text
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
		err = errors.New(say.goalEditUsage)
	case action == "edit":
		err = c.lead.EditGoal(objective)
	default:
		err = c.lead.SetGoal(argument)
	}
	if err != nil {
		c.feed.fail(err)
		return
	}
	c.feed.note(describeGoal(c.lead.Goal()))
}
