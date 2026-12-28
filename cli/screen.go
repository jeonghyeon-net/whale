package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

type style string

const (
	plain style = ""
	dim   style = "\x1b[2m"
	red   style = "\x1b[31m"
	reset style = "\x1b[0m"
)

type screen struct {
	mutex     sync.Mutex
	turnEnded chan struct{}
	isMidLine bool
	last      style
}

func newScreen() *screen {
	return &screen{turnEnded: make(chan struct{}, 1)}
}

func (s *screen) show(from agent.Name, event loop.Event) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if from == agent.LeadName {
		s.showLead(event)
	} else {
		s.showSubagent(from, event)
	}
	if _, isEnd := event.(loop.TurnFinished); isEnd {
		s.announceEnd()
	}
}

func (s *screen) announceEnd() {
	select {
	case s.turnEnded <- struct{}{}:
	default:
	}
}

func (s *screen) note(text string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.line(dim, text)
}

func (s *screen) showLead(event loop.Event) {
	switch event := event.(type) {
	case loop.Shown:
		s.showDelta(event.Delta)
	case loop.ToolStarted:
		s.line(dim, "· "+string(event.Call.Name)+" "+string(event.Call.Arguments))
	case loop.ToolFinished:
		s.failure(event.Err)
	case loop.Retrying:
		s.line(dim, fmt.Sprintf("retrying in %s: %v", event.After.Round(1e8), event.Cause))
	case loop.TurnFinished:
		s.endLine()
		s.ending(event.Err)
	}
}

func (s *screen) showSubagent(from agent.Name, event loop.Event) {
	switch event := event.(type) {
	case loop.ToolStarted:
		s.line(dim, fmt.Sprintf("  %s · %s %s", from, event.Call.Name, event.Call.Arguments))
	case loop.TurnFinished:
		s.line(dim, fmt.Sprintf("  %s finished", from))
		s.ending(event.Err)
	}
}

func (s *screen) showDelta(delta loop.Delta) {
	if delta.Restarted {
		s.line(dim, "starting the answer again")
	}
	s.stream(dim, delta.Reasoning)
	s.stream(plain, delta.Text)
}

func (s *screen) stream(style style, text string) {
	if text != "" && style != s.last {
		s.endLine()
	}
	s.write(style, text)
}

func (s *screen) ending(err error) {
	if errors.Is(err, context.Canceled) {
		s.line(dim, "stopped")
	}
	s.failure(err)
}

func (s *screen) failure(err error) {
	if err != nil && !errors.Is(err, context.Canceled) {
		s.line(red, err.Error())
	}
}

func (s *screen) line(style style, text string) {
	s.endLine()
	first, _, _ := strings.Cut(text, "\n")
	if width := terminalWidth(); width > 0 && len([]rune(first)) >= width {
		first = string([]rune(first)[:width-1])
	}
	s.write(style, first+"\n")
}

func (s *screen) endLine() {
	if s.isMidLine {
		s.write(plain, "\n")
	}
}

func (s *screen) write(style style, text string) {
	if text == "" {
		return
	}
	s.last = style
	s.isMidLine = !strings.HasSuffix(text, "\n")
	if terminalWidth() > 0 && style != plain {
		text = string(style) + text + string(reset)
	}
	os.Stdout.WriteString(text)
}
