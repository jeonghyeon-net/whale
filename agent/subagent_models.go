package agent

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/subagent"
)

type SubagentModels struct {
	Default Route
	Allowed []Route
}

func (s SubagentModels) allows(route Route) bool {
	return len(s.Allowed) == 0 || slices.ContainsFunc(s.Allowed, func(allowed Route) bool { return allowed.Path() == route.Path() })
}

func (a *Agent) modelFor(ctx context.Context, task subagent.Task) (*model, error) {
	rules := a.team.options.SubagentModels
	if task.Model == "" && rules.Default == (Route{}) {
		return a.currentModel(), nil
	}
	if task.Model == "" {
		return a.team.openModel(ctx, rules.Default)
	}
	route := Route{loop.ProviderName(task.Provider), session.ModelID(task.Model), loop.Effort(task.ReasoningEffort)}
	if !rules.allows(route) {
		return nil, fmt.Errorf("%s is not allowed for subagents; list_subagent_models shows the allowed ones", route.Path())
	}
	return a.team.openModel(ctx, route)
}

type subagentModels struct {
	team *team
}

func (s subagentModels) Describe(ctx context.Context, provider, model string) (string, error) {
	if provider == "" {
		return s.providers(), nil
	}
	if model == "" {
		return s.models(ctx, loop.ProviderName(provider))
	}
	opened, err := s.team.openModel(ctx, {Provider: loop.ProviderName(provider), Model: session.ModelID(model)})
	if err != nil {
		return "", err
	}
	return describeModel(opened), nil
}

func (s subagentModels) providers() string {
	names := slices.Sorted(maps.Keys(s.team.providers()))
	isUnusable := func(name loop.ProviderName) bool {
		allowed := s.team.options.SubagentModels.Allowed
		return len(allowed) > 0 && !slices.ContainsFunc(allowed, func(route Route) bool { return route.Provider == name })
	}
	var lines []string
	for _, name := range slices.DeleteFunc(names, isUnusable) {
		lines = append(lines, string(name))
	}
	return strings.Join(lines, "\n")
}

func (s subagentModels) models(ctx context.Context, name loop.ProviderName) (string, error) {
	provider, err := s.team.provider(name)
	if err != nil {
		return "", err
	}
	ids, err := provider.Models(ctx)
	if err != nil {
		return "", err
	}
	isForbidden := func(id session.ModelID) bool {
		return !s.team.options.SubagentModels.allows({Provider: name, Model: id})
	}
	lines := []string{"Models of " + string(name) + ":"}
	for _, id := range slices.DeleteFunc(ids, isForbidden) {
		lines = append(lines, string(id))
	}
	return strings.Join(lines, "\n"), nil
}

func describeModel(opened *model) string {
	lines := []string{fmt.Sprintf("%s — context %d tokens, reads images: %t", opened.route.Path(), opened.ContextTokens(), opened.ReadsImages())}
	if len(opened.Efforts()) == 0 {
		return lines[0] + "\n(no advertised reasoning efforts)"
	}
	lines = append(lines, "Reasoning efforts:")
	for _, effort := range opened.Efforts() {
		lines = append(lines, string(effort))
	}
	return strings.Join(lines, "\n")
}
