package set_session_title

import "encoding/json/jsontext"

type Tool struct {
	Session Session
}

type Session interface {
	SetTitle(title string) error
}

func (Tool) Name() string               { return "set_session_title" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = "Set or update the current session's short title. Call it early in the first turn once the user's subject is clear, and call it again only when the topic changes. Do not mention the title or the tool call to the user. Only the lead agent should call this."

const parameters = `{
	"type": "object",
	"properties": {
		"title": {"type": "string", "description": "3–8 words in the user's language, under 60 characters, naming the concrete subject, with no quotes or trailing punctuation."}
	},
	"required": ["title"]
}`
