package agent

import (
	"context"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/tool/apply_patch"
	"github.com/jeonghyeon-net/whale/agent/tool/ask_user_question"
	"github.com/jeonghyeon-net/whale/agent/tool/bash"
	"github.com/jeonghyeon-net/whale/agent/tool/create_goal"
	"github.com/jeonghyeon-net/whale/agent/tool/edit"
	"github.com/jeonghyeon-net/whale/agent/tool/get_goal"
	"github.com/jeonghyeon-net/whale/agent/tool/glob"
	"github.com/jeonghyeon-net/whale/agent/tool/grep"
	"github.com/jeonghyeon-net/whale/agent/tool/interrupt_agent"
	"github.com/jeonghyeon-net/whale/agent/tool/job_kill"
	"github.com/jeonghyeon-net/whale/agent/tool/job_list"
	"github.com/jeonghyeon-net/whale/agent/tool/job_output"
	"github.com/jeonghyeon-net/whale/agent/tool/list_agents"
	"github.com/jeonghyeon-net/whale/agent/tool/list_mcp_resource_templates"
	"github.com/jeonghyeon-net/whale/agent/tool/list_mcp_resources"
	"github.com/jeonghyeon-net/whale/agent/tool/list_subagent_models"
	memorytool "github.com/jeonghyeon-net/whale/agent/tool/memory"
	"github.com/jeonghyeon-net/whale/agent/tool/read"
	"github.com/jeonghyeon-net/whale/agent/tool/read_image"
	"github.com/jeonghyeon-net/whale/agent/tool/read_mcp_resource"
	"github.com/jeonghyeon-net/whale/agent/tool/send_message"
	sessiontitletool "github.com/jeonghyeon-net/whale/agent/tool/session_title"
	sessionstool "github.com/jeonghyeon-net/whale/agent/tool/sessions"
	"github.com/jeonghyeon-net/whale/agent/tool/skill"
	"github.com/jeonghyeon-net/whale/agent/tool/subagent"
	"github.com/jeonghyeon-net/whale/agent/tool/subagent_fork"
	"github.com/jeonghyeon-net/whale/agent/tool/todo_write"
	"github.com/jeonghyeon-net/whale/agent/tool/update_goal"
	"github.com/jeonghyeon-net/whale/agent/tool/wait_agent"
	"github.com/jeonghyeon-net/whale/agent/tool/web_fetch"
	"github.com/jeonghyeon-net/whale/agent/tool/web_search"
	"github.com/jeonghyeon-net/whale/agent/tool/write"
)

func (a *Agent) tools(model *model) []loop.Tool {
	directory, maxBytes := a.team.options.Directory, model.maxOutputBytes
	tools := []loop.Tool{
		bash.Tool{Directory: directory, Jobs: a.jobs},
		read.Tool{Directory: directory, MaxOutputBytes: maxBytes},
		write.Tool{Directory: directory},
		edit.Tool{Directory: directory},
		apply_patch.Tool{Directory: directory},
		job_output.Tool{Jobs: a.jobs},
		job_list.Tool{Jobs: a.jobs},
		job_kill.Tool{Jobs: a.jobs},
		subagent.Tool{Subagents: subagents{a}},
		subagent_fork.Tool{Subagents: subagents{a}},
		list_subagent_models.Tool{Models: subagentModels{a.team}},
		send_message.Tool{Agents: agents{a}},
		interrupt_agent.Tool{Agents: agents{a}},
		list_agents.Tool{Agents: agents{a}},
		wait_agent.Tool{Inbox: a},
		todo_write.Tool{},
		sessiontitletool.Tool{Sessions: sessionTitles{team: a.team}},
		sessionstool.Tool{Home: a.team.options.Home, Directory: directory, MaxOutputBytes: maxBytes, Location: a.team.options.Location, Current: func() string {
			if a.team.lead == nil || a.team.lead.session == nil {
				return ""
			}
			return a.team.lead.session.Path()
		}},
		memorytool.Tool{Home: a.team.options.Home},
		create_goal.Tool{Goals: goals{a}},
		get_goal.Tool{Goals: goals{a}},
		update_goal.Tool{Goals: goals{a}},
		skill.Tool{Skills: model.skills},
		web_search.Tool{Services: a.team.options.SearchServices, MaxOutputBytes: maxBytes},
		web_fetch.Tool{MaxOutputBytes: maxBytes},
	}
	if grep.IsAvailable() {
		tools = append(tools, glob.Tool{Directory: directory, MaxOutputBytes: maxBytes}, grep.Tool{Directory: directory, MaxOutputBytes: maxBytes})
	}
	if model.ReadsImages() {
		tools = append(tools, read_image.Tool{Directory: directory})
	}
	if user := a.team.options.User; user != nil {
		tools = append(tools, ask_user_question.Tool{User: user})
	}
	if servers := a.team.servers; servers.HasResources() {
		tools = append(tools, list_mcp_resources.Tool{Servers: servers}, list_mcp_resource_templates.Tool{Servers: servers}, read_mcp_resource.Tool{Servers: servers})
	}
	for _, tool := range a.team.servers.Tools() {
		tools = append(tools, tool)
	}
	return tools
}

func (a *Agent) WaitForInput(ctx context.Context, limit time.Duration) bool {
	return a.loop.WaitForInput(ctx, limit)
}
