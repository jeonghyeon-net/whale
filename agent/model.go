package agent

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/mcp"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/skill"
)

const (
	bytesPerToken        = 3
	shareOfToolText      = 20
	DefaultContextTokens = 200_000
	DefaultOutputTokens  = 32_768
)

type model struct {
	loop.Model
	route          Route
	contextTokens  int
	outputTokens   int
	maxOutputBytes int
	skills         skill.Skills
	servers        *mcp.Servers
	setup          session.Setup
}

func (m *model) ContextTokens() int { return m.contextTokens }
func (m *model) OutputTokens() int  { return m.outputTokens }

func (t *team) openModel(ctx context.Context, route Route) (*model, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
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
	contextTokens, outputTokens := t.options.budgets(found)
	opened := model{
		Model: found, route: route,
		contextTokens: contextTokens, outputTokens: outputTokens,
		maxOutputBytes: outputBytes(contextTokens),
	}
	opened.skills = skill.New(t.options.Home, t.options.Directory, opened.maxOutputBytes)
	if err := t.waitServers(ctx); err != nil {
		return nil, err
	}
	t.models[route] = t.equip(opened, t.servers)
	return t.models[route], nil
}

func (t *team) equip(bare model, servers *mcp.Servers) *model {
	bare.servers = servers.LimitedTo(bare.maxOutputBytes)
	helper := Agent{team: t}
	bare.setup = {System: t.systemPrompt(&bare), Tools: loop.Definitions(helper.tools(&bare))}
	return &bare
}

func outputBytes(contextTokens int) int { return contextTokens * bytesPerToken / shareOfToolText }

func (o Options) budgets(found loop.Model) (contextTokens, outputTokens int) {
	contextTokens = atMost(cmp.Or(o.ContextTokens, DefaultContextTokens), found.ContextTokens())
	outputTokens = atMost(cmp.Or(o.OutputTokens, DefaultOutputTokens), found.OutputTokens())
	if outputTokens >= contextTokens {
		outputTokens = max(contextTokens/4, 1)
	}
	return contextTokens, outputTokens
}

func atMost(wanted, limit int) int {
	if limit <= 0 {
		return wanted
	}
	return min(wanted, limit)
}
