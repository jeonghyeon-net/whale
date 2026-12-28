package bash

import "encoding/json/jsontext"

type Tool struct {
	Directory string
}

func (Tool) Name() string               { return "bash" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }

const description = `Run a bash command and return its combined stdout and stderr. Each call starts a fresh shell, so pass workdir instead of using cd. Long output keeps only the end; the full output is saved to a file. Check the [exit code: N] marker. Start long-running processes with redirected output: command > log 2>&1 &`

const parameters = `{
	"type": "object",
	"properties": {
		"command": {"type": "string", "description": "The command to run."},
		"workdir": {"type": "string", "description": "Directory to run in. Defaults to the working directory."},
		"timeout_ms": {"type": "integer", "description": "Milliseconds before the command is killed. Defaults to 120000, at most 600000."}
	},
	"required": ["command"]
}`
