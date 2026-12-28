package read

import "encoding/json/jsontext"

type Tool struct {
	Directory string
}

func (Tool) Name() string               { return "read" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }

const description = `Read a text file with line numbers. Use this instead of cat, head, tail, or sed. Continue a large file with offset.`

const parameters = `{
	"type": "object",
	"properties": {
		"file_path": {"type": "string", "description": "Absolute path, or relative to the working directory."},
		"offset": {"type": "integer", "description": "First line to return, starting at 1. Defaults to 1."},
		"limit": {"type": "integer", "description": "Maximum number of lines. Defaults to 2000."}
	},
	"required": ["file_path"]
}`
