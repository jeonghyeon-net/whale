package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/tool/web_search"
)

type settings struct {
	Model          string                `json:"model"`
	Effort         loop.Effort           `json:"effort"`
	Subagents      subagentSettings      `json:"subagents"`
	SearchServices []*web_search.Service `json:"search_services"`
	Sessions       sessionSettings       `json:"sessions"`
	Notifications  notificationSettings  `json:"notifications"`
	Language       string                `json:"language"`
	Timezone       string                `json:"timezone"`
	Limits         tokenBudgetSettings   `json:"limits"`
}

type tokenBudgetSettings struct {
	ContextTokens int `json:"context_tokens"`
	OutputTokens  int `json:"output_tokens"`
}

type notificationSettings struct {
	Disabled bool `json:"disabled"`
}

type sessionSettings struct {
	Keep int `json:"keep"`
}

const defaultSessionKeep = 50

type subagentSettings struct {
	Model   string      `json:"model"`
	Effort  loop.Effort `json:"effort"`
	Allowed []string    `json:"allowed"`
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
	err = json.Unmarshal(content, &found, json.RejectUnknownMembers(true))
	if err == nil && found.Sessions.Keep < 0 {
		err = errors.New("sessions.keep must not be negative")
	}
	if err != nil {
		return found, fmt.Errorf("%s: %w", path, err)
	}
	return found, nil
}

func (s settings) options(home, directory string) (agent.Options, error) {
	providers, providersErr := openProviders(home)
	models, modelsErr := s.Subagents.models()
	limits := s.Limits
	var limitsErr error
	if limits.ContextTokens < 0 || limits.OutputTokens < 0 {
		limitsErr = errors.New("token limits must not be negative")
	}
	return {
		Home: home, Directory: directory, Location: zone,
		Providers: providers, SubagentModels: models, SearchServices: s.SearchServices,
		ContextTokens: limits.ContextTokens, OutputTokens: limits.OutputTokens,
	}, errors.Join(providersErr, modelsErr, limitsErr)
}

func (s subagentSettings) models() (models agent.SubagentModels, err error) {
	if s.Model != "" {
		models.Default, err = agent.ParseRoute(s.Model, s.Effort)
	}
	problems := []error{err}
	for _, path := range s.Allowed {
		route, err := agent.ParseRoute(path, "")
		models.Allowed, problems = append(models.Allowed, route), append(problems, err)
	}
	return models, errors.Join(problems...)
}
