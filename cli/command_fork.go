package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type runningFork struct {
	name    string
	short   string
	prompt  string
	cancel  context.CancelFunc
	started time.Time
}

func (c *chat) forkSession(argument string) {
	if c.isClosed {
		c.feed.fail(errors.New("whale is closing"))
		return
	}
	prompt := strings.TrimSpace(argument)
	path, err := c.lead.ForkSessionPath()
	if err != nil {
		c.feed.fail(err)
		return
	}
	name := strings.TrimSuffix(filepath.Base(path), ".jsonl")
	short := shortSessionName(name)
	if prompt == "" {
		c.feed.note("Forked this conversation into session " + name + ". Continue it with /resume.")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	options := c.launch.options
	options.Route = c.lead.Route()
	options.User = nil
	var state struct {
		sync.Mutex
		err    error
		answer string
	}
	options.Show = func(from agent.Name, event loop.Event) {
		if from != agent.LeadName || ctx.Err() != nil {
			return
		}
		finished, isFinished := event.(loop.TurnFinished)
		if !isFinished {
			return
		}
		state.Lock()
		state.err, state.answer = finished.Err, finished.Answer
		state.Unlock()
	}
	c.cancelForks = append(c.cancelForks, cancel)
	if c.forkRuns == nil {
		c.forkRuns = map[string]*runningFork{}
	}
	c.forkRuns[name] = &runningFork{name: name, short: short, prompt: prompt, cancel: cancel, started: time.Now()}
	c.forks.Add(1)
	go func() {
		defer c.forks.Done()
		defer cancel()
		defer c.update(func() { delete(c.forkRuns, name) })
		opened, err := agent.Open(ctx, path, options)
		if err != nil {
			if ctx.Err() == nil {
				c.update(func() { c.feed.fail(fmt.Errorf("forked session: %w", err)) })
			}
			return
		}
		defer opened.Close()
		opened.Send(session.Content{Text: prompt})
		for {
			err := opened.Wait(ctx)
			if err != nil {
				if !errors.Is(err, context.Canceled) {
					c.update(func() { c.feed.fail(fmt.Errorf("forked session: %w", err)) })
				}
				return
			}
			if !opened.IsAnyoneBusy() {
				break
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(50 * time.Millisecond):
			}
		}
		state.Lock()
		failure, answer := state.err, state.answer
		state.Unlock()
		if ctx.Err() != nil {
			return
		}
		note := "Forked session " + short + " finished"
		switch {
		case failure != nil:
			note += ": " + failure.Error()
		case strings.TrimSpace(answer) != "":
			note += ": " + shorten(answer, 200)
		}
		c.update(func() { c.feed.note(note) })
	}()
	c.feed.note("Forked session " + short + " is running: " + shorten(prompt, 80))
}

func (c *chat) forksCommand(argument string) {
	action, requested, _ := strings.Cut(strings.TrimSpace(argument), " ")
	requested = strings.TrimSpace(requested)
	switch action {
	case "cancel", "stop":
		if requested == "" {
			c.feed.fail(errors.New("say which fork to cancel: /forks cancel <session>"))
			return
		}
		for name, run := range c.forkRuns {
			if name == requested || run.short == requested || strings.HasPrefix(name, requested) {
				run.cancel()
				c.feed.note("Canceling forked session " + run.short)
				return
			}
		}
		c.feed.fail(errors.New("no running fork named " + requested))
	case "":
		if len(c.forkRuns) == 0 {
			c.feed.note("No forked sessions are running.")
			return
		}
		runs := make([]*runningFork, 0, len(c.forkRuns))
		for _, run := range c.forkRuns {
			runs = append(runs, run)
		}
		slices.SortFunc(runs, func(a, b *runningFork) int { return a.started.Compare(b.started) })
		lines := make([]string, len(runs))
		for i, run := range runs {
			lines[i] = fmt.Sprintf("%s running %s — %s", run.short, time.Since(run.started).Round(time.Second), shorten(run.prompt, 80))
		}
		c.feed.note(strings.Join(lines, "\n"))
	default:
		c.feed.fail(errors.New("use /forks or /forks cancel <session>"))
	}
}

func shortSessionName(name string) string {
	if dash := strings.LastIndexByte(name, '-'); dash >= 0 && len(name)-dash-1 > 0 {
		return name[dash+1:]
	}
	if len(name) > 12 {
		return name[len(name)-12:]
	}
	return name
}
