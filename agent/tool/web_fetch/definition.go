package web_fetch

import "encoding/json/jsontext"

type Tool struct {
	MaxOutputBytes int
}

func (Tool) Name() string               { return "web_fetch" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = `Fetch the content of a specific HTTP(S) URL and return it decoded to text. A long text is cut; the full text is saved to a file whose path is reported.`

const parameters = `{
	"type": "object",
	"properties": {
		"url": {"type": "string", "description": "The HTTP(S) URL to fetch."},
		"idle_timeout_ms": {"type": "integer", "description": "Milliseconds to wait while the server sends nothing. Defaults to 30000."}
	},
	"required": ["url"]
}`
