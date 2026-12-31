package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	p := c.launch.sessionPicker(sessions, all, current)
	var retry func()
	if c.lead == nil {
		// Keep the original filter and selection if the session disappears or is locked.
		retry = func() { c.pick(p) }
	}
	resume := func(index int) {
		one := sessions[index]
		if one.Path == current {
			return
		}
		c.openIn(one.Directory, resuming(one), firstMessage, retry)
	}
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

func resuming(one session.Overview) opener {
	return func(ctx context.Context, options agent.Options) (*agent.Agent, error) {
		info, err := os.Stat(one.Directory)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s: %w", one.Directory, os.ErrInvalid)
		}
		if one.InUse() {
			return nil, session.ErrInUse
		}
		return agent.Resume(ctx, one.Path, options)
	}
}

func (l launch) sessionPicker(sessions []session.Overview, all bool, current string) *picker {
	scope := shortPath(l.options.Home, l.options.Directory)
	if all {
		scope = "/resume all"
	}
	p := &picker{title: say.pickerSession + " · " + clean(scope), choices: make([]choice, len(sessions))}
	for i, one := range sessions {
		item := l.sessionChoice(one, all)
		switch {
		case one.Path == current:
			p.current, item.tint = i, green
		case one.InUse():
			item.tint = yellow
		}
		p.choices[i] = item
	}
	return p
}

func (l launch) sessionsHere() ([]session.Overview, error) {
	return l.resumeList(false, "")
}

func (l launch) resumeList(all bool, current string) ([]session.Overview, error) {
	candidates, err := session.RecentCandidates(agent.SessionsFolder(l.options.Home))
	if err != nil {
		return nil, err
	}
	kept := candidates[:0]
	for _, one := range candidates {
		if one.Path == current {
			kept = append(kept, one)
			continue
		}
		if !filepath.IsAbs(one.Directory) || (!all && one.Directory != l.options.Directory) {
			continue
		}
		kept = append(kept, one)
	}
	described := kept[:0]
	for _, one := range kept {
		if one.Describe() != nil {
			continue
		}
		if one.Path != current && one.Name() == "" && (current == "" || !one.InUse()) {
			continue
		}
		described = append(described, one)
	}
	return described, nil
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
