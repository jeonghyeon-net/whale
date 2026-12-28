package write

import "encoding/json/jsontext"

type Tool struct {
	Directory string
}

func (Tool) Name() string               { return "write" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = `Create or fully replace a UTF-8 text file.`

const parameters = `{
	"type": "object",
	"properties": {
		"file_path": {"type": "string", "description": "Path to write; a relative path resolves against the session workspace. Provide ` + "`file_path` before `content`" + ` in the arguments."},
		"content": {"type": "string", "description": "Full UTF-8 text content to write."}
	},
	"required": ["file_path", "content"]
}`
