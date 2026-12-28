package agent

import (
	"context"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/tool/bash"
	"github.com/jeonghyeon-net/whale/agent/tool/edit"
	"github.com/jeonghyeon-net/whale/agent/tool/interrupt_agent"
	"github.com/jeonghyeon-net/whale/agent/tool/job_kill"
	"github.com/jeonghyeon-net/whale/agent/tool/job_list"
	"github.com/jeonghyeon-net/whale/agent/tool/job_output"
	"github.com/jeonghyeon-net/whale/agent/tool/list_agents"
	"github.com/jeonghyeon-net/whale/agent/tool/read"
	"github.com/jeonghyeon-net/whale/agent/tool/send_message"
	"github.com/jeonghyeon-net/whale/agent/tool/skill"
	"github.com/jeonghyeon-net/whale/agent/tool/subagent"
	"github.com/jeonghyeon-net/whale/agent/tool/subagent_fork"
	"github.com/jeonghyeon-net/whale/agent/tool/wait_agent"
	"github.com/jeonghyeon-net/whale/agent/tool/web_fetch"
	"github.com/jeonghyeon-net/whale/agent/tool/web_search"
	"github.com/jeonghyeon-net/whale/agent/tool/write"
)

func (a *Agent) tools() []loop.Tool {
	directory, maxBytes := a.team.options.Directory, a.team.options.MaxOutputBytes
	tools := []loop.Tool{
		bash.Tool{Directory: directory, Jobs: a.jobs},
		read.Tool{Directory: directory, MaxOutputBytes: maxBytes},
		write.Tool{Directory: directory},
		edit.Tool{Directory: directory},
		job_output.Tool{Jobs: a.jobs},
		job_list.Tool{Jobs: a.jobs},
		job_kill.Tool{Jobs: a.jobs},
		subagent.Tool{Subagents: subagents{parent: a, kind: freshSubagent}},
		subagent_fork.Tool{Subagents: subagents{parent: a, kind: forkedSubagent}},
		send_message.Tool{Agents: agents{a}},
		interrupt_agent.Tool{Agents: agents{a}},
		list_agents.Tool{Agents: agents{a}},
		wait_agent.Tool{Inbox: a},
		skill.Tool{Skills: a.team.skills},
		web_search.Tool{Services: a.team.options.SearchServices, MaxOutputBytes: maxBytes},
		web_fetch.Tool{MaxOutputBytes: maxBytes},
	}
	for _, tool := range a.team.servers.Tools() {
		tools = append(tools, tool)
	}
	return tools
}

func (a *Agent) WaitForInput(ctx context.Context, limit time.Duration) bool {
	return a.loop.WaitForInput(ctx, limit)
}
