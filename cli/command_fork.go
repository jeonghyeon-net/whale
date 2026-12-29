package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
)

func (c *chat) forkSession(prompt string) {
	path, err := c.lead.ForkSessionPath()
	if err != nil {
		c.feed.fail(err)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	started := newFork(path, prompt, cancel)
	if prompt == "" {
		cancel()
		c.feed.note(fmt.Sprintf(say.forkCreated, started.shortName()))
		return
	}
	options := c.launch.options
	options.Route = c.lead.Route()
	c.forks = append(c.forks, started)
	c.forking.Go(func() { c.runFork(ctx, started, path, options) })
	c.feed.note(fmt.Sprintf(say.forkRunning, started.shortName(), shorten(prompt, 80)))
}

func (c *chat) runFork(ctx context.Context, started *fork, path string, options agent.Options) {
	defer started.cancel()
	err := started.run(ctx, path, options)
	c.update(func() { c.endFork(started, err) })
}

func (c *chat) endFork(ended *fork, err error) {
	c.forks = slices.DeleteFunc(c.forks, func(one *fork) bool { return one == ended })
	switch {
	case errors.Is(err, context.Canceled):
	case err != nil:
		c.feed.fail(fmt.Errorf(say.forkFailed, err))
	default:
		note := fmt.Sprintf(say.forkFinished, ended.shortName()) + ": " + shorten(ended.ending.Answer, 200)
		c.feed.note(strings.TrimSuffix(note, ": "))
	}
}

func (c *chat) showForks(argument string) {
	action, name, _ := strings.Cut(argument, " ")
	switch {
	case action == "cancel" && name == "":
		c.feed.fail(errors.New(say.forkCancelUsage))
	case action == "cancel":
		c.cancelFork(strings.TrimSpace(name))
	case action != "":
		c.feed.fail(errors.New(say.forkUsage))
	case len(c.forks) == 0:
		c.feed.note(say.forkNone)
	default:
		c.listForks()
	}
}

func (c *chat) cancelFork(name string) {
	index := slices.IndexFunc(c.forks, func(one *fork) bool { return one.isCalled(name) })
	if index < 0 {
		c.feed.fail(fmt.Errorf(say.forkNotFound, name))
		return
	}
	c.forks[index].cancel()
	c.feed.note(fmt.Sprintf(say.forkCanceling, c.forks[index].shortName()))
}

func (c *chat) listForks() {
	var lines []string
	for _, running := range c.forks {
		lines = append(lines, running.describe())
	}
	c.feed.note(strings.Join(lines, "\n"))
}

func (c *chat) stopForks() {
	c.mutex.Lock()
	for _, running := range c.forks {
		running.cancel()
	}
	c.mutex.Unlock()
	c.forking.Wait()
}
