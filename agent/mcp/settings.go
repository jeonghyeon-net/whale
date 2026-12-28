package mcp

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"time"
)

type (
	serverName   string
	milliseconds int
)

type settingsFile struct {
	Servers map[serverName]jsontext.Value `json:"mcpServers"`
}

type serverSettings struct {
	Type           transportType           `json:"type"`
	Command        expandedText            `json:"command"`
	Arguments      []expandedText          `json:"args"`
	Environment    map[string]expandedText `json:"env"`
	Directory      expandedText            `json:"cwd"`
	URL            expandedText            `json:"url"`
	Headers        map[string]expandedText `json:"headers"`
	Timeout        milliseconds            `json:"timeout"`
	StartupTimeout milliseconds            `json:"startupTimeoutMs"`
	IsDisabled     bool                    `json:"disabled"`
}

func readSettingsFile(path string) (file settingsFile, err error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return file, nil
	}
	if err != nil {
		return file, err
	}
	return file, json.Unmarshal(content, &file)
}

const (
	defaultTimeout        = time.Minute
	defaultStartupTimeout = 10 * time.Second
)

func (s serverSettings) timeout() time.Duration {
	return cmp.Or(s.Timeout.duration(), defaultTimeout)
}

func (s serverSettings) startupTimeout() time.Duration {
	return cmp.Or(s.StartupTimeout.duration(), defaultStartupTimeout)
}

func (m milliseconds) duration() time.Duration {
	return time.Duration(m) * time.Millisecond
}
