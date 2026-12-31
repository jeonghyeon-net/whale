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
	var asked cleaning
	fields := strings.Fields(argument)
	if len(fields) > 0 && fields[0] == "here" {
		asked.directory = l.options.Directory
		fields = fields[1:]
	}
	var err error
	if len(fields) == 1 {
		asked.keep, err = strconv.Atoi(fields[0])
	}
	if len(fields) > 1 || err != nil || asked.keep < 0 {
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
	if c.keep == 0 {
		if len(removed) == 0 {
			return say.cleanAllEmpty
		}
		return fmt.Sprintf(say.cleanAllDone, len(removed))
	}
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

var pruneSessions = session.Prune

func (l launch) prune() {
	pruneSessions(agent.SessionsFolder(l.options.Home), "", l.sessionKeep)
}
