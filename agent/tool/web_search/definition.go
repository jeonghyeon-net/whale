package web_search

import "encoding/json/jsontext"

type Tool struct {
	Services       []*Service
	MaxOutputBytes int
}

func (Tool) Name() string               { return "web_search" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = `Search the web for current information. Returns a list of source URLs with excerpts.`

const parameters = `{
	"type": "object",
	"properties": {
		"queries": {"type": "array", "items": {"type": "string"}, "maxItems": 8, "description": "Search queries; their results are merged."},
		"max_results": {"type": "integer", "maximum": 100, "description": "Maximum number of sources to return. Defaults to 10."}
	},
	"required": ["queries"]
}`
