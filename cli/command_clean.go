package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type cleaning struct {
	directory string
	keep      int
}

func (l launch) readCleaning(argument string) (cleaning, error) {
	asked := cleaning{keep: l.sessionKeep}
	number, isHere := strings.CutPrefix(argument, "here")
	if isHere {
		asked.directory = l.options.Directory
	}
	var err error
	if number = strings.TrimSpace(number); number != "" {
		asked.keep, err = strconv.Atoi(number)
	}
	if err != nil || asked.keep < 1 {
		return {}, errors.New(say.cleanUsage)
	}
	return asked, nil
}

func (c *chat) cleanSessions(argument string) {
	asked, err := c.launch.readCleaning(argument)
	if err != nil {
		c.feed.fail(err)
		return
	}
	root := agent.SessionsFolder(c.launch.options.Home)
	c.inBackground(say.busyCleaning, func(context.Context) (report func(), err error) {
		removed, err := session.Prune(root, asked.directory, asked.keep)
		return func() { c.feed.note(asked.describe(removed)) }, err
	})
}

func (c cleaning) describe(removed []session.Overview) string {
	scope := say.cleanScopeAll
	if c.directory != "" {
		scope = say.cleanScopeHere
	}
	if len(removed) == 0 {
		return fmt.Sprintf(say.cleanEmpty, scope, c.keep)
	}
	directories := map[string]bool{}
	for _, one := range removed {
		directories[one.Directory] = true
	}
	return fmt.Sprintf(say.cleanDone, say.sessions.of(len(removed)), say.directories.of(len(directories)), scope, c.keep)
}

func (l launch) prune() {
	session.Prune(agent.SessionsFolder(l.options.Home), "", l.sessionKeep)
}
