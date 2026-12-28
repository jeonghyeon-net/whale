package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/web_search"
)

type modelPath string

type settings struct {
	Model          modelPath             `json:"model"`
	Effort         loop.Effort           `json:"effort"`
	SearchServices []*web_search.Service `json:"search_services"`
}

func readSettings(home string) (settings, error) {
	var found settings
	path := filepath.Join(home, ".whale", "settings.json")
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return found, nil
	}
	if err != nil {
		return found, err
	}
	if err := json.Unmarshal(content, &found); err != nil {
		return found, fmt.Errorf("%s: %w", path, err)
	}
	return found, nil
}

func (s settings) openModel(ctx context.Context, home string) (loop.Model, error) {
	name, id, isComplete := strings.Cut(string(s.Model), "/")
	if !isComplete {
		return nil, errors.New("choose a model with -m <provider>/<model> or \"model\" in ~/.whale/settings.json; `whale models` lists them")
	}
	provider, err := openProvider(home, providerName(name))
	if err != nil {
		return nil, err
	}
	return provider.Model(ctx, {ID: session.ModelID(id), Effort: s.Effort})
}
