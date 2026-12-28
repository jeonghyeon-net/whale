package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/provider/ollama"
	"github.com/jeonghyeon-net/whale/agent/provider/openai"
	"github.com/jeonghyeon-net/whale/agent/provider/opencode"
)

type providerName string

type opener func(settingsPath string) (loop.Provider, error)

var openers = map[providerName]opener{
	"ollama":   opening(ollama.Open),
	"openai":   opening(openai.Open),
	"opencode": opening(opencode.Open),
}

func opening[P loop.Provider](open func(string) (P, error)) opener {
	return func(settingsPath string) (loop.Provider, error) { return open(settingsPath) }
}

func providerNames() []providerName {
	return slices.Sorted(maps.Keys(openers))
}

func openProvider(home string, name providerName) (loop.Provider, error) {
	open, isKnown := openers[name]
	if !isKnown {
		return nil, fmt.Errorf("unknown provider %q, use one of %v", name, providerNames())
	}
	path := filepath.Join(home, ".whale", "provider", string(name)+".json")
	provider, err := open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("not set up, there is no %s", path)
	}
	return provider, err
}
