package write

import "encoding/json/jsontext"

type Tool struct {
	Directory string
}

func (Tool) Name() string               { return "write" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }

const description = `Create a text file or replace all of its content. Missing directories are created. Prefer edit for changing part of an existing file.`

const parameters = `{
	"type": "object",
	"properties": {
		"file_path": {"type": "string", "description": "Absolute path, or relative to the working directory."},
		"content": {"type": "string", "description": "The complete content of the file."}
	},
	"required": ["file_path", "content"]
}`
