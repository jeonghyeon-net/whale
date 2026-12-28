package main

import (
	"context"
	"errors"
	"flag"
	"os"
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

var errNoSession = errors.New("there is no earlier session in this directory")

type launch struct {
	options       agent.Options
	isContinued   bool
	firstMessage  string
	sessionKeep   int
	notifications bool
}

func readLaunch(home, directory string, arguments []string) (launch, error) {
	saved, err := readSettings(home)
	if err != nil {
		return {}, err
	}
	flags := flag.NewFlagSet("whale", flag.ExitOnError)
	model := flags.String("m", "", "`provider/model` to use")
	effort := flags.String("e", "", "reasoning `effort`")
	isContinued := flags.Bool("c", false, "continue the last session of this directory")
	flags.Usage = func() {
		os.Stderr.WriteString("whale [-m provider/model] [-e effort] [-c] [message]\nwhale models | usage | login <provider> <account>\n\n")
		flags.PrintDefaults()
	}
	flags.Parse(arguments)
	options, err := saved.options(home, directory)
	if err != nil {
		return {}, err
	}
	options.Route, err = modelChoice{*model, loop.Effort(*effort)}.completedBy({saved.Model, saved.Effort}).completedBy(readLastModel(home)).route()
	return {options: options, isContinued: *isContinued, firstMessage: strings.Join(flags.Args(), " "), sessionKeep: saved.sessionKeep(), notifications: saved.notificationsEnabled()}, err
}

func (l launch) open(ctx context.Context, options agent.Options) (*agent.Agent, error) {
	if l.sessionKeep > 0 {
		_, _ = session.Prune(agent.SessionsFolder(options.Home), options.Directory, l.sessionKeep)
	}
	if !l.isContinued {
		return agent.Start(ctx, options)
	}
	sessions, err := l.sessionsHere()
	if err != nil {
		return nil, err
	}
	if len(sessions) == 0 {
		return nil, errNoSession
	}
	return agent.Resume(ctx, sessions[0].Path, options)
}

func (l launch) hasNoSession() bool {
	sessions, err := l.sessionsHere()
	return err == nil && len(sessions) == 0
}

func resuming(path string) opener {
	return func(ctx context.Context, options agent.Options) (*agent.Agent, error) {
		return agent.Resume(ctx, path, options)
	}
}
