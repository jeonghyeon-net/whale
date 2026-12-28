package memory

import "encoding/json/jsontext"

type Tool struct {
	Home string
}

func (Tool) Name() string               { return "memory" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = "Read, search, save, and delete persistent memories shared across whale sessions. Use this instead of bash or file tools for memory."

const parameters = `{
	"type": "object",
	"properties": {
		"action": {"type": "string", "enum": ["list", "read", "save", "delete", "search"]},
		"name": {"type": "string", "description": "Memory name for read, save, or delete (for example short-subject; .md is added automatically)."},
		"description": {"type": "string", "description": "One-line description for save."},
		"type": {"type": "string", "enum": ["user", "feedback", "project", "reference"], "description": "Memory kind for save."},
		"content": {"type": "string", "description": "The fact and why it matters, for save."},
		"query": {"type": "string", "description": "Search text for search."}
	},
	"required": ["action"]
}`
