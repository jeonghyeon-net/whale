package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type chatOptions struct {
	settings
	isContinued  bool
	firstMessage string
}

func readChatOptions(home string, arguments []string) (chatOptions, error) {
	saved, err := readSettings(home)
	if err != nil {
		return {}, err
	}
	flags := flag.NewFlagSet("whale", flag.ExitOnError)
	model := flags.String("m", "", "`provider/model` to use")
	effort := flags.String("e", "", "reasoning `effort`")
	isContinued := flags.Bool("c", false, "continue the last session of this directory")
	if err := flags.Parse(arguments); err != nil {
		return {}, err
	}
	saved.Model = cmp.Or(modelPath(*model), saved.Model)
	saved.Effort = cmp.Or(loop.Effort(*effort), saved.Effort)
	return {settings: saved, isContinued: *isContinued, firstMessage: strings.Join(flags.Args(), " ")}, nil
}

func (o chatOptions) start(ctx context.Context, home string, screen *screen) (*agent.Agent, error) {
	directory, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	model, err := o.openModel(ctx, home)
	if err != nil {
		return nil, err
	}
	options := agent.Options{Home: home, Directory: directory, Model: model, ModelID: session.ModelID(o.Model), SearchServices: o.SearchServices, Show: screen.show}
	if !o.isContinued {
		return agent.Start(options)
	}
	path, err := lastSession(home, directory)
	if err != nil {
		return nil, err
	}
	return agent.Resume(path, options)
}

func lastSession(home, directory string) (string, error) {
	recent, err := session.Recent(agent.SessionsFolder(home), math.MaxInt)
	if err != nil {
		return "", err
	}
	isHere := func(one session.Overview) bool { return one.Directory == directory }
	index := slices.IndexFunc(recent, isHere)
	if index < 0 {
		return "", errors.New("there is no earlier session in this directory")
	}
	return recent[index].Path, nil
}
