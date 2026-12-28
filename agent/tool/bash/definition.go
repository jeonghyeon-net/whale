package bash

import "encoding/json/jsontext"

type Tool struct {
	Directory string
	Jobs      *Jobs
}

func (Tool) Name() string               { return "bash" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = "Execute a bash command (`bash -c`) and return its stdout/stderr. Each call runs in a fresh shell; pass `workdir` instead of using `cd`. Long output is truncated to its tail; the full output is saved to a file whose path is reported when available. Provide `description` before `command` in the arguments. Before any delete or move, verify that the resolved absolute target path is the intended one; never run it against a computed path you have not checked. An unset variable expands to an empty string, so guard variables in such paths with `${VAR:?}`."

const parameters = `{
	"type": "object",
	"properties": {
		"description": {"type": "string", "description": "Clear, concise description of what this command does in active voice, 5-10 words (shown in the UI). Examples: \"ls\" → \"List files in current directory\"; \"git status\" → \"Show working tree status\"; \"npm install\" → \"Install package dependencies\"."},
		"command": {"type": "string", "description": "The bash command to execute."},
		"timeout_ms": {"type": "integer", "description": "Timeout in milliseconds. Defaults to 120000; on expiry the command moves to the background as a job instead of being killed."},
		"workdir": {"type": "string", "description": "Working directory for this command. Defaults to the session workspace; a relative path is resolved against it."},
		"run_in_background": {"type": "boolean", "description": "Run in the background and return a job id immediately (collect with job_output, stop with job_kill). No timeout applies."}
	},
	"required": ["description", "command"]
}`
