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
	"github.com/jeonghyeon-net/whale/agent/session"
)

func errNoSession() error { return errors.New(tr("err_no_session")) }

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
	language := flags.String("lang", "", "language: en, ko, ja, zh-Hans, zh-Hant")
	timezone := flags.String("tz", "", "timezone name, for example Asia/Seoul")
	contextTokens := flags.Int("context-tokens", 0, "context token budget (capped by model support)")
	outputTokens := flags.Int("output-tokens", 0, "maximum output tokens per reply (capped by model support)")
	flags.Usage = func() {
		os.Stderr.WriteString("whale [-m provider/model] [-e effort] [-c] [-lang code] [-tz zone] [--context-tokens N] [--output-tokens N] [message]\nwhale models | usage | login <provider> <account>\n\n")
		flags.PrintDefaults()
	}
	flags.Parse(arguments)
	if *contextTokens < 0 || *outputTokens < 0 {
		return {}, errors.New("--context-tokens and --output-tokens must not be negative")
	}
	if err := configureLocale(cmp.Or(*language, os.Getenv("WHALE_LANG"), saved.Language), cmp.Or(*timezone, os.Getenv("WHALE_TZ"), saved.Timezone)); err != nil {
		return {}, err
	}
	if *contextTokens > 0 {
		saved.Limits.ContextTokens = *contextTokens
	}
	if *outputTokens > 0 {
		saved.Limits.OutputTokens = *outputTokens
	}
	options, err := saved.options(home, directory)
	options.Location = currentLocation()
	if err != nil {
		return {}, err
	}
	options.Route, err = modelChoice{*model, loop.Effort(*effort)}.completedBy({saved.Model, saved.Effort}).completedBy(readLastModel(home)).route()
	return {options: options, isContinued: *isContinued, firstMessage: strings.Join(flags.Args(), " "), sessionKeep: saved.sessionKeep(), notifications: saved.notificationsEnabled()}, err
}

func (l launch) open(ctx context.Context, options agent.Options) (*agent.Agent, error) {
	if l.sessionKeep > 0 {
		_, _ = session.Prune(agent.SessionsFolder(options.Home), "", l.sessionKeep)
	}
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

func resuming(path string) opener {
	return func(ctx context.Context, options agent.Options) (*agent.Agent, error) {
		return agent.Resume(ctx, path, options)
	}
}
