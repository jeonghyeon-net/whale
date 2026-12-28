package apply_patch

import "encoding/json/jsontext"

type Tool struct {
	Directory string
}

func (Tool) Name() string               { return "apply_patch" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = "Create, update, delete, or move UTF-8 text files with one patch; prefer it over multiple edit calls when a change spans several files or separated regions."

const parameters = `{
	"type": "object",
	"properties": {
		"input": {"type": "string", "description": "Patch text: start with *** Begin Patch and end with *** End Patch. Use *** Add File: path with + lines; *** Update File: path, optionally followed by *** Move to: path, with @@ or @@ context and space-prefixed context, + added, or - removed lines; *** End of File anchors the last hunk to the file end. Use *** Delete File: path to delete. Name each file once. Paths are relative to the Session working directory."}
	},
	"required": ["input"]
}`
