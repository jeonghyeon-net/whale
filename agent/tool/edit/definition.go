package edit

import "encoding/json/jsontext"

type Tool struct {
	Directory string
}

func (Tool) Name() string               { return "edit" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = `Edit an existing UTF-8 text file by replacing literal text.`

const parameters = `{
	"type": "object",
	"properties": {
		"file_path": {"type": "string", "description": "Path to edit; a relative path resolves against the session workspace. Provide ` + "`file_path` before `old_string` and `new_string`" + ` in the arguments."},
		"old_string": {"type": "string", "description": "Literal text to replace."},
		"new_string": {"type": "string", "description": "Literal replacement text. Use an empty string to delete the match."},
		"replace_all": {"type": "boolean", "description": "Replace all matches. Defaults to false; when false, old_string must appear exactly once."}
	},
	"required": ["file_path", "old_string", "new_string"]
}`
