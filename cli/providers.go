package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/provider/ollama"
	"github.com/jeonghyeon-net/whale/agent/provider/openai"
	"github.com/jeonghyeon-net/whale/agent/provider/opencode"
)

var openers = map[loop.ProviderName]func(settingsPath string) (loop.Provider, error){
	"ollama":   opening(ollama.Open),
	"openai":   opening(openai.Open),
	"opencode": opening(opencode.Open),
}

func opening[P loop.Provider](open func(string) (P, error)) func(string) (loop.Provider, error) {
	return func(settingsPath string) (loop.Provider, error) { return open(settingsPath) }
}

func providerNames() []loop.ProviderName {
	return slices.Sorted(maps.Keys(openers))
}

func openProviders(home string) (map[loop.ProviderName]loop.Provider, error) {
	opened := map[loop.ProviderName]loop.Provider{}
	var problems []error
	for _, name := range providerNames() {
		var err error
		opened[name], err = openProvider(home, name)
		problems = append(problems, err)
	}
	maps.DeleteFunc(opened, func(name loop.ProviderName, provider loop.Provider) bool { return !isSetUp(home, name, provider) })
	problems = slices.DeleteFunc(problems, func(err error) bool { return errors.Is(err, fs.ErrNotExist) })
	if len(opened) == 0 {
		problems = append(problems, fmt.Errorf("no provider is set up; add %s", settingsPath(home, "<name>")))
	}
	return opened, errors.Join(problems...)
}

func isSetUp(home string, name loop.ProviderName, provider loop.Provider) bool {
	_, needsLogin := provider.(loginProvider)
	_, err := os.Stat(settingsPath(home, name))
	return provider != nil && (err == nil || !needsLogin)
}

func settingsPath(home string, name loop.ProviderName) string {
	return filepath.Join(home, ".whale", "provider", string(name)+".json")
}

func openProvider(home string, name loop.ProviderName) (loop.Provider, error) {
	open, isKnown := openers[name]
	if !isKnown {
		return nil, fmt.Errorf("unknown provider %q, use one of %v", name, providerNames())
	}
	provider, err := open(settingsPath(home, name))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return provider, nil
}
