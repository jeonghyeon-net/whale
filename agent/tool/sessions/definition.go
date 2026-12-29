package sessions

import (
	"encoding/json/jsontext"
	"time"
)

type Tool struct {
	Root           string
	Directory      string
	Current        Current
	MaxOutputBytes int
	Location       *time.Location
}

type Current interface {
	SessionPath() string
}

func (Tool) Name() string               { return "sessions" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "List, read, or search earlier whale sessions. Use list to find prior conversations and their titles, read to view a session transcript by id, and search to find past discussions. Use this instead of reading raw session files with bash or read."

const parameters = `{
	"type": "object",
	"properties": {
		"action": {"type": "string", "enum": ["list", "read", "search"]},
		"id": {"type": "string", "description": "Session id, or the unique beginning of one, for read."},
		"query": {"type": "string", "description": "Text to look for in transcripts, for search. Upper and lower case are the same."},
		"limit": {"type": "integer", "description": "How many sessions or matches (default 20), or messages for read (default 60)."},
		"offset": {"type": "integer", "description": "The first message for read, counted from 0."},
		"all": {"type": "boolean", "description": "For list and search, include the sessions of every directory."}
	},
	"required": ["action"]
}`
