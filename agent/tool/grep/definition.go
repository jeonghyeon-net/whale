package grep

import (
	"encoding/json/jsontext"
)

type Tool struct {
	Directory      string
	MaxOutputBytes int
}

func (Tool) Name() string               { return "grep" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "Search file contents with a ripgrep regular expression. Returns matching lines with line numbers, grouped by file. Hidden and gitignored files are searched only when path names the file. A result that is too long is cut and says so."

const parameters = `{
	"type": "object",
	"properties": {
		"pattern": {"type": "string", "description": "Regular expression to search for (ripgrep syntax)."},
		"path": {"type": "string", "description": "File or directory to search. Defaults to the session workspace; a relative path resolves against it."},
		"include": {"type": "string", "description": "One glob filter for which files to search (e.g. \"*.ts\", \"*.{js,jsx}\"). A glob with a slash is matched from the session workspace, not from path. Not a list; negation is not supported."}
	},
	"required": ["pattern"]
}`
