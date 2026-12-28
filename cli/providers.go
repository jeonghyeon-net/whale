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

type keySaver func(settingsPath string, name loop.AccountName, key string) error

var keySavers = map[loop.ProviderName]keySaver{
	"ollama":   ollama.SaveKey,
	"opencode": opencode.SaveKey,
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
	return opened, errors.Join(problems...)
}

func isSetUp(home string, name loop.ProviderName, provider loop.Provider) bool {
	_, needsLogin := provider.(browserLogin)
	_, err := os.Stat(settingsPath(home, name))
	return provider != nil && (err == nil || !needsLogin)
}

func settingsPath(home string, name loop.ProviderName) string {
	return filepath.Join(home, ".whale", "provider", string(name)+".json")
}

func checkProviderName(name loop.ProviderName) error {
	if openers[name] == nil {
		return fmt.Errorf("unknown provider %q, use one of %v", name, providerNames())
	}
	return nil
}

func withProvider(providers map[loop.ProviderName]loop.Provider, name loop.ProviderName, added loop.Provider) map[loop.ProviderName]loop.Provider {
	changed := maps.Clone(providers)
	changed[name] = added
	return changed
}

func openProvider(home string, name loop.ProviderName) (loop.Provider, error) {
	if err := checkProviderName(name); err != nil {
		return nil, err
	}
	provider, err := openers[name](settingsPath(home, name))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return provider, nil
}
