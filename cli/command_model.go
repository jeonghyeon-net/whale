package main

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

func (c *chat) chooseModel(path string) {
	if path != "" {
		c.changeModel(path, "")
		return
	}
	launch := c.launch
	c.inBackground("loading models", func(ctx context.Context) (report func(), err error) {
		paths, err := launch.modelPaths(ctx)
		return func() { c.offerModels(paths, err) }, nil
	})
}

func (c *chat) offerModels(paths []string, problem error) {
	if problem != nil {
		c.feed.fail(problem)
	}
	switch {
	case len(paths) == 0:
		c.feed.note("there are no models yet; /login signs in or adds an api key")
	case len(paths) == 1 && c.lead == nil:
		c.changeModel(paths[0], "")
	default:
		c.pick(choosing(tr("picker_model"), paths, func(path string) { c.changeModel(path, "") }))
	}
}

func (c *chat) changeModel(path string, effort loop.Effort) {
	route, err := agent.ParseRoute(path, effort)
	if err != nil {
		c.feed.fail(err)
		return
	}
	lead := c.lead
	if lead == nil {
		c.launch.options.Route = route
		c.open(c.launch.open, c.launch.firstMessage)
		return
	}
	c.inBackground("changing the model", func(ctx context.Context) (report func(), err error) {
		return func() { c.useRoute(route) }, lead.ChangeModel(ctx, route)
	})
}

func (c *chat) useRoute(route agent.Route) {
	c.launch.options.Route = route
	c.feed.note("now using " + route.String())
	c.remember(route)
}

func (c *chat) remember(route agent.Route) {
	if err := rememberModel(c.launch.options.Home, route); err != nil {
		c.feed.fail(err)
	}
}

func (c *chat) chooseEffort(effort string) {
	path := c.lead.Route().Path()
	if effort != "" {
		c.changeModel(path, loop.Effort(effort))
		return
	}
	var labels []string
	for _, effort := range c.lead.Efforts() {
		labels = append(labels, string(effort))
	}
	if len(labels) == 0 {
		c.feed.note("this model has no reasoning efforts to choose")
		return
	}
	c.pick(choosing(tr("picker_effort"), labels, func(label string) { c.changeModel(path, loop.Effort(label)) }))
}

func (l launch) modelPaths(ctx context.Context) ([]string, error) {
	names := slices.Sorted(maps.Keys(l.options.Providers))
	paths, problems := make([][]string, len(names)), make([]error, len(names))
	var loading sync.WaitGroup
	for index, name := range names {
		loading.Go(func() { paths[index], problems[index] = l.modelPathsOf(ctx, name) })
	}
	loading.Wait()
	return slices.Concat(paths...), errors.Join(problems...)
}

func (l launch) modelPathsOf(ctx context.Context, provider loop.ProviderName) ([]string, error) {
	models, err := l.options.Providers[provider].Models(ctx)
	var paths []string
	for _, model := range models {
		paths = append(paths, agent.Route{Provider: provider, Model: model}.Path())
	}
	return paths, err
}
