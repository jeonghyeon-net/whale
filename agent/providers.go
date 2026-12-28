package agent

import (
	"fmt"
	"maps"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func (a *Agent) AddProvider(name loop.ProviderName, provider loop.Provider) {
	a.team.addProvider(name, provider)
}

func (t *team) addProvider(name loop.ProviderName, provider loop.Provider) {
	t.opening.Lock()
	defer t.opening.Unlock()
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.options.Providers = maps.Clone(t.options.Providers)
	t.options.Providers[name] = provider
	maps.DeleteFunc(t.models, func(route Route, _ *model) bool { return route.Provider == name })
}

func (t *team) providers() map[loop.ProviderName]loop.Provider {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.options.Providers
}

func (t *team) provider(name loop.ProviderName) (loop.Provider, error) {
	providers := t.providers()
	if providers[name] == nil {
		return nil, fmt.Errorf("the provider %q is not set up; available: %v", name, slices.Sorted(maps.Keys(providers)))
	}
	return providers[name], nil
}
