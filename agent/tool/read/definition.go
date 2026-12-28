package read

import "encoding/json/jsontext"

type Tool struct {
	Directory      string
	MaxOutputBytes int
}

func (Tool) Name() string               { return "read" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = `Read a UTF-8 text file and return line-numbered content. Continue a large file with offset.`

const parameters = `{
	"type": "object",
	"properties": {
		"file_path": {"type": "string", "description": "Path to read; a relative path resolves against the session workspace."},
		"offset": {"type": "integer", "description": "1-based first line to return. Defaults to 1."},
		"limit": {"type": "integer", "description": "Maximum number of lines to return. Defaults to as many as fit in one result."}
	},
	"required": ["file_path"]
}`
