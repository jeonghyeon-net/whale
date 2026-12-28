package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

const depthLimit = "Delegation depth for `subagent` and `subagent_fork`: current 1, maximum 1, remaining levels 0. Do not call them at this depth; carry out the work directly."

const subagentTask = `<system-reminder>
You are a subagent delegated by agent "lead".
Your name is %q.
The root agent of your collaboration tree is "lead".
Messages from other agents begin with "Agent <name> sent a message:".

To message other agents, use send_message({ agent: "<agent-name>", message: "..." }).
Use list_agents({}) to find your collaborator agents and their names.

` + depthLimit + `
</system-reminder>

%s

Your final answer is delivered automatically if your parent is still online. Include the result and relevant evidence in that answer; the parent does not receive your full transcript, tool output, or reasoning.`

func firstMessage(name Name, prompt string) string {
	return fmt.Sprintf(subagentTask, name, prompt)
}

func (a *Agent) finishedNotice(finished loop.TurnFinished) string {
	notice := fmt.Sprintf("Background subagent %s %s\n", a.name, ending(finished.Err))
	if a.jobs.AreRunning() {
		notice = fmt.Sprintf("Background subagent %s ended its turn, but its background jobs still run and wake it when they end; it will report again.\n", a.name)
	}
	if finished.Answer == "" {
		return notice + "It left no closing message."
	}
	return notice + "Its closing message:\n" + a.shortened(finished.Answer)
}

func ending(err error) string {
	switch {
	case err == nil:
		return "finished and will do no further work unless you send it more."
	case errors.Is(err, context.Canceled):
		return "was stopped before it finished."
	case errors.Is(err, loop.ErrCutShort):
		return "ran out of room before it finished."
	}
	return "failed before it finished.\n" + err.Error()
}

func (a *Agent) shortened(answer string) string {
	maxBytes := min(a.currentModel().maxOutputBytes, a.team.lead.currentModel().maxOutputBytes)
	if len(answer) <= maxBytes {
		return answer
	}
	return strings.ToValidUTF8(answer[:maxBytes], "") + "\n[cut; the complete answer is in " + a.session.Path() + "]"
}
