package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

func (c *chat) noticeEnd(from agent.Name, event loop.Event, started time.Time) {
	finished, isFinished := event.(loop.TurnFinished)
	if !isFinished || from != agent.LeadName || !c.launch.notifies || errors.Is(finished.Err, context.Canceled) {
		return
	}
	c.notices = append(c.notices, endNotice(time.Since(started), finished.Err))
}

func endNotice(worked time.Duration, err error) string {
	if err != nil {
		return fmt.Sprintf(say.notifHelp, shorten(clean(err.Error()), 80))
	}
	text := say.notifFinishedQuick
	if worked >= time.Second {
		text = fmt.Sprintf(say.notifFinished, humanDuration(worked))
	}
	return text + " · " + oneOf(say.notifFlavors)
}

func (c *chat) sendNotices(notices []string) {
	for _, notice := range notices {
		notice = withoutSequences(notice)
		fmt.Fprint(c.display.output, noticeSequence(currentTerminal(), notice))
		go showOnDesktop(currentTerminal(), notice)
	}
}

func noticeSequence(terminal terminalKind, notice string) string {
	switch terminal {
	case appleTerminal:
		return ""
	case ghostty, wezTerm:
		return "\x1b]777;notify;" + mascotLabel() + ";" + notice + "\x07"
	case kitty:
		return "\x1b]99;i=whale:d=0;" + mascotLabel() + "\x1b\\\x1b]99;i=whale:d=1:p=body;" + notice + "\x1b\\"
	}
	return "\x1b]9;" + notice + "\x07"
}
