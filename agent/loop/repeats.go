package loop

import (
	"fmt"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/session"
)

const maxShownArguments = 500

var waitingTools = []session.ToolName{"job_output", "wait_agent"}

type repeats struct {
	last  session.ToolCall
	times int
}

func (r *repeats) forgetAfter(received input) {
	if received.isFromUser {
		*r = {}
	}
}

func (r *repeats) count(call session.ToolCall) (warning string) {
	call.ID = ""
	if call != r.last || slices.Contains(waitingTools, call.Name) {
		*r = {last: call}
	}
	r.times++
	switch r.times {
	case 3:
		return "\n\n" + firstWarning
	case 5, 8:
		return "\n\n" + fmt.Sprintf(laterWarning, call.Name, r.times, shorten(string(call.Arguments)))
	}
	return ""
}

func shorten(text string) string {
	if len(text) <= maxShownArguments {
		return text
	}
	return fmt.Sprintf("%s… (+%d more bytes)", text[:maxShownArguments], len(text)-maxShownArguments)
}

const (
	firstWarning = `You are repeating the exact same tool call with identical arguments. Carefully analyze the previous result before calling again: if the task is not complete, try a different approach or different arguments instead of repeating the call.`

	laterWarning = `Repeated tool call detected:
- tool: %s
- consecutive_calls: %d
- arguments: %s
The repeated calls are not making progress. Do not call this tool with these exact arguments again. Inspect the latest result and choose a different action, different arguments, or finish the task if enough evidence has been gathered.`
)
