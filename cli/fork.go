package main

import (
	"cmp"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type fork struct {
	name    string
	prompt  string
	started time.Time
	cancel  context.CancelFunc
	ending  loop.TurnFinished
}

func newFork(path, prompt string, cancel context.CancelFunc) *fork {
	return {name: session.ID(path), prompt: prompt, started: time.Now(), cancel: cancel}
}

func (f *fork) shortName() string { return f.name[strings.LastIndexByte(f.name, '-')+1:] }

func (f *fork) isCalled(name string) bool {
	return f.shortName() == name || strings.HasPrefix(f.name, name)
}

func (f *fork) describe() string {
	return fmt.Sprintf(say.forkList, f.shortName(), elapsed(f.started), shorten(f.prompt, 80))
}

func (f *fork) run(ctx context.Context, path string, options agent.Options) error {
	options.User, options.Show = nil, f.listen
	opened, err := agent.Open(ctx, path, options)
	if err != nil {
		return err
	}
	opened.Send({Text: f.prompt})
	for opened.IsAnyoneBusy() && ctx.Err() == nil {
		time.Sleep(frameInterval)
	}
	err = cmp.Or(ctx.Err(), opened.Close())
	return cmp.Or(err, f.ending.Err)
}

func (f *fork) listen(from agent.Name, event loop.Event) {
	finished, isFinished := event.(loop.TurnFinished)
	if isFinished && from == agent.LeadName {
		f.ending = finished
	}
}
