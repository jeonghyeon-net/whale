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
	if err := json.Unmarshal(content, &found); err != nil {
		return found, fmt.Errorf("%s: %w", path, err)
	}
	return found, nil
}

func (s settings) options(home, directory string) (agent.Options, error) {
	providers, err := openProviders(home)
	if err != nil {
		return {}, err
	}
	models, err := s.Subagents.models()
	return {Home: home, Directory: directory, Providers: providers, SubagentModels: models, SearchServices: s.SearchServices}, err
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
