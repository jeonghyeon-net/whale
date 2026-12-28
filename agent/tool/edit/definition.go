package edit

import "encoding/json/jsontext"

type Tool struct {
	Directory string
}

func (Tool) Name() string               { return "edit" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }

const description = `Replace exact text in an existing file. Read the file first, and leave out the line numbers that read adds.`

const parameters = `{
	"type": "object",
	"properties": {
		"file_path": {"type": "string", "description": "Absolute path, or relative to the working directory."},
		"old_string": {"type": "string", "description": "Exact text to replace. Must appear once unless replace_all is true."},
		"new_string": {"type": "string", "description": "Replacement text. Empty deletes old_string."},
		"replace_all": {"type": "boolean", "description": "Replace every occurrence. Defaults to false."}
	},
	"required": ["file_path", "old_string", "new_string"]
}`
