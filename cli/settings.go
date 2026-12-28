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

func (s tokenBudgetSettings) apply() (contextTokens, outputTokens int, err error) {
	if s.ContextTokens < 0 || s.OutputTokens < 0 {
		return 0, 0, errors.New("token limits must not be negative")
	}
	contextTokens = s.ContextTokens
	if contextTokens == 0 {
		contextTokens = agent.DefaultContextTokens
	}
	outputTokens = s.OutputTokens
	if outputTokens == 0 {
		outputTokens = agent.DefaultOutputTokens
	}
	if outputTokens >= contextTokens {
		return 0, 0, errors.New("limits.output_tokens must be smaller than limits.context_tokens")
	}
	return contextTokens, outputTokens, nil
}

type notificationSettings struct {
	Disabled bool `json:"disabled"`
}

func (s settings) notificationsEnabled() bool {
	return !s.Notifications.Disabled
}

type sessionSettings struct {
	Keep int `json:"keep"`
}

const defaultSessionKeep = 50

func (s settings) sessionKeep() int {
	if s.Sessions.Keep > 0 {
		return s.Sessions.Keep
	}
	return defaultSessionKeep
}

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
	if err := json.Unmarshal(content, &found, json.RejectUnknownMembers(true)); err != nil {
		return found, fmt.Errorf("%s: %w", path, err)
	}
	if found.Limits.ContextTokens < 0 || found.Limits.OutputTokens < 0 {
		return found, fmt.Errorf("%s: token limits must not be negative", path)
	}
	if found.Sessions.Keep < 0 {
		return found, fmt.Errorf("%s: sessions.keep must not be negative", path)
	}
	return found, nil
}

func (s settings) options(home, directory string) (agent.Options, error) {
	providers, err := openProviders(home)
	if err != nil {
		return {}, err
	}
	models, err := s.Subagents.models()
	if err != nil {
		return {}, err
	}
	contextTokens, outputTokens, err := s.Limits.apply()
	if err != nil {
		return {}, err
	}
	return {Home: home, Directory: directory, Providers: providers, SubagentModels: models, SearchServices: s.SearchServices, ContextTokens: contextTokens, OutputTokens: outputTokens}, nil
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
