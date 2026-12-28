package agent

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/skill"
)

const (
	bytesPerToken        = 3
	shareOfToolText      = 20
	DefaultContextTokens = 200_000
	DefaultOutputTokens  = 32_768
	maxSummaryMaxTokens  = 4_096
)

type model struct {
	loop.Model
	route          Route
	contextTokens  int
	outputTokens   int
	maxOutputBytes int
	skills         skill.Skills
	setup          session.Setup
}

func (m *model) ContextTokens() int { return m.contextTokens }
func (m *model) OutputTokens() int  { return m.outputTokens }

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
	contextBudget := cmp.Or(t.options.ContextTokens, DefaultContextTokens)
	if found.ContextTokens() > 0 {
		contextBudget = min(contextBudget, found.ContextTokens())
	}
	outputBudget := cmp.Or(t.options.OutputTokens, DefaultOutputTokens)
	if found.OutputTokens() > 0 {
		outputBudget = min(outputBudget, found.OutputTokens())
	}
	if outputBudget >= contextBudget {
		outputBudget = max(contextBudget/4, 1)
	}
	opened := &model{
		Model: found, route: route,
		contextTokens: contextBudget, outputTokens: outputBudget,
		maxOutputBytes: contextBudget * bytesPerToken / shareOfToolText,
	}
	opened.skills = skill.New(t.options.Home, t.options.Directory, opened.maxOutputBytes)
	if t.servers == nil {
		t.openServers(opened.maxOutputBytes)
	}
	opened.setup = {System: t.systemPrompt(opened), Tools: loop.Definitions(t.newAgent("", opened).tools(opened))}
	t.models[route] = opened
	return opened, nil
}
