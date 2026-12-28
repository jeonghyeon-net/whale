package main

import (
	"encoding/json/v2"
	"os"
	"path/filepath"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

type modelChoice struct {
	Model  string      `json:"model"`
	Effort loop.Effort `json:"effort,omitzero"`
}

func (m modelChoice) completedBy(other modelChoice) modelChoice {
	if m.Model == "" {
		m.Model = other.Model
	}
	if m.Effort == "" && m.Model == other.Model {
		m.Effort = other.Effort
	}
	return m
}

func (m modelChoice) route() (agent.Route, error) {
	if m.Model == "" {
		return {}, nil
	}
	return agent.ParseRoute(m.Model, m.Effort)
}

func lastModelPath(home string) string { return filepath.Join(home, ".whale", "last_model.json") }

func readLastModel(home string) modelChoice {
	var last modelChoice
	content, err := os.ReadFile(lastModelPath(home))
	if err != nil || json.Unmarshal(content, &last) != nil {
		return {}
	}
	return last
}

func rememberModel(home string, route agent.Route) error {
	content, err := json.Marshal(modelChoice{Model: route.Path(), Effort: route.Effort})
	if err != nil {
		return err
	}
	path := lastModelPath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o600)
}
