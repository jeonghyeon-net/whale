package main

import (
	"cmp"
	"context"
	"errors"
	"sync"

	"github.com/jeonghyeon-net/whale/agent"
)

func errNoSession() error { return errors.New(say.errNoSession) }

type launch struct {
	options      agent.Options
	isContinued  bool
	isResuming   bool
	firstMessage string
	sessionKeep  int
	notifies     bool
	pruneTasks   *sync.WaitGroup
	pruneLife    context.Context
}

func readLaunch(home, directory string, arguments []string) (launch, error) {
	asked := readFlags(arguments)
	saved, err := readSettings(home)
	if err := cmp.Or(err, asked.applyTo(&saved)); err != nil {
		return {}, err
	}
	options, err := saved.options(home, directory)
	if err != nil {
		return {}, err
	}
	options.Route, err = asked.model.completedBy({saved.Model, saved.Effort}).completedBy(readLastModel(home)).route()
	keep := cmp.Or(saved.Sessions.Keep, defaultSessionKeep)
	return {
		options: options, isContinued: asked.isContinued && !asked.isResuming, isResuming: asked.isResuming,
		firstMessage: asked.message, sessionKeep: keep, notifies: !saved.Notifications.Disabled,
	}, err
}

func (l launch) open(ctx context.Context, options agent.Options) (*agent.Agent, error) {
	opened, err := l.openSession(ctx, options)
	if err == nil && l.sessionKeep > 0 {
		l.startPrune(l.pruneContext(ctx))
	}
	return opened, err
}

func (l launch) pruneContext(ctx context.Context) context.Context {
	if l.pruneLife != nil {
		return l.pruneLife
	}
	return ctx
}

func (l launch) startPrune(ctx context.Context) {
	run := func() {
		if ctx.Err() != nil {
			return
		}
		l.prune()
	}
	if l.pruneTasks == nil {
		go run()
		return
	}
	l.pruneTasks.Add(1)
	go func() {
		defer l.pruneTasks.Done()
		run()
	}()
}

func (l launch) openSession(ctx context.Context, options agent.Options) (*agent.Agent, error) {
	if !l.isContinued {
		return agent.Start(ctx, options)
	}
	sessions, err := l.sessionsHere()
	if err != nil {
		return nil, err
	}
	if len(sessions) == 0 {
		return nil, errNoSession()
	}
	return agent.Resume(ctx, sessions[0].Path, options)
}

func (l launch) hasNoSession() bool {
	sessions, err := l.sessionsHere()
	return err == nil && len(sessions) == 0
}
