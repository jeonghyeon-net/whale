package agent

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/skill"
)

const (
	bytesPerToken   = 3
	shareOfToolText = 20
)

type model struct {
	loop.Model
	route          Route
	maxOutputBytes int
	skills         skill.Skills
	setup          session.Setup
}

func (t *team) openModel(ctx context.Context, route Route) (*model, error) {
	t.opening.Lock()
	defer t.opening.Unlock()
	if known := t.models[route]; known != nil {
		return known, nil
	}
	provider, err := t.provider(route.Provider)
	if err != nil {
		return nil, err
	}
	found, err := provider.Model(ctx, {ID: route.Model, Effort: route.Effort})
	if err != nil {
		return nil, err
	}
	if efforts := found.Efforts(); route.Effort != "" && len(efforts) > 0 && !slices.Contains(efforts, route.Effort) {
		return nil, fmt.Errorf("%s has no reasoning effort %q; it has %v", route.Path(), route.Effort, efforts)
	}
	opened := &model{Model: found, route: route, maxOutputBytes: found.ContextTokens() * bytesPerToken / shareOfToolText}
	opened.skills = skill.New(t.options.Home, t.options.Directory, opened.maxOutputBytes)
	if t.servers == nil {
		t.openServers(opened.maxOutputBytes)
	}
	opened.setup = {System: t.systemPrompt(opened), Tools: loop.Definitions(t.newAgent("", opened).tools())}
	t.models[route] = opened
	return opened, nil
}

func (t *team) provider(name loop.ProviderName) (loop.Provider, error) {
	provider := t.options.Providers[name]
	if provider == nil {
		return nil, fmt.Errorf("the provider %q is not set up; available: %v", name, slices.Sorted(maps.Keys(t.options.Providers)))
	}
	return provider, nil
}
