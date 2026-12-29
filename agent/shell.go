package agent

import (
	"context"
	"encoding/json/v2"
	"math"

	"github.com/jeonghyeon-net/whale/agent/tool/bash"
)

func (a *Agent) RunShell(ctx context.Context, command string) (string, error) {
	arguments, err := json.Marshal(struct {
		Command   string `json:"command"`
		TimeoutMS int    `json:"timeout_ms"`
	}{command, math.MaxInt})
	if err != nil {
		return "", err
	}
	return bash.Tool{Directory: a.team.options.Directory, Jobs: a.jobs}.Run(ctx, arguments)
}

func (a *Agent) DescribeServers() string { return a.currentModel().servers.Describe() }
