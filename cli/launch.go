package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"os"
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

var errNoSession = errors.New("there is no earlier session in this directory")

type launch struct {
	options      agent.Options
	isContinued  bool
	firstMessage string
}

func readLaunch(home, directory string, arguments []string) (launch, error) {
	saved, err := readSettings(home)
	if err != nil {
		return {}, err
	}
	flags := flag.NewFlagSet("whale", flag.ExitOnError)
	model := flags.String("m", saved.Model, "`provider/model` to use")
	effort := flags.String("e", "", "reasoning `effort`")
	isContinued := flags.Bool("c", false, "continue the last session of this directory")
	flags.Usage = func() {
		os.Stderr.WriteString("whale [-m provider/model] [-e effort] [-c] [message]\nwhale models | usage | login <provider> <account>\n\n")
		flags.PrintDefaults()
	}
	flags.Parse(arguments)
	if *model == "" {
		return {}, errors.New("choose a model with -m <provider>/<model> or \"model\" in ~/.whale/settings.json; `whale models` lists them")
	}
	savedEffort := saved.Effort
	if *model != saved.Model {
		savedEffort = ""
	}
	options, err := saved.options(home, directory)
	if err != nil {
		return {}, err
	}
	options.Route, err = agent.ParseRoute(*model, cmp.Or(loop.Effort(*effort), savedEffort))
	return {options: options, isContinued: *isContinued, firstMessage: strings.Join(flags.Args(), " ")}, err
}

func (l launch) open(ctx context.Context, options agent.Options) (*agent.Agent, error) {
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

func resuming(path string) opener {
	return func(ctx context.Context, options agent.Options) (*agent.Agent, error) {
		return agent.Resume(ctx, path, options)
	}
}
