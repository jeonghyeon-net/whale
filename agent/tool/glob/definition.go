package glob

import (
	"encoding/json/jsontext"
)

type Tool struct {
	Directory      string
	MaxOutputBytes int
}

func (Tool) Name() string               { return "glob" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "Find files, not directories, whose paths match a glob pattern, including hidden and ignored files but not symbolic links. Returns the most recently modified paths first; a result that is too long is cut and says so."

const parameters = `{
	"type": "object",
	"properties": {
		"pattern": {"type": "string", "description": "Glob pattern to match file paths against (e.g. \"**/*.ts\", \"src/**/*.test.js\"). A pattern with no \"/\" matches the basename at any depth, so \"*\" and \"*.ts\" both search the whole tree; include a separator to anchor the depth."},
		"path": {"type": "string", "description": "Directory to search in. Defaults to the session workspace; a relative path resolves against it."}
	},
	"required": ["pattern"]
}`
