package session_title

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type Setter interface {
	SetTitle(string) error
}

type Tool struct {
	Sessions Setter
}

func (Tool) Name() string               { return "set_session_title" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = "Set or update the current session's short title. Call it early in the first turn once the user's subject is clear, and call it again only when the topic changes. Write 3–8 words in the user's language naming the concrete subject, with no quotes or trailing punctuation (under 60 characters). Do not mention the title or the tool call to the user. Only the lead agent should call this."

const parameters = `{
	"type": "object",
	"properties": {
		"title": {"type": "string", "description": "Short concrete session title in the user's language, 3–8 words, under 60 characters."}
	},
	"required": ["title"]
}`

func cleanTitle(raw string) string {
	var cleaned strings.Builder
	for _, letter := range raw {
		if unicode.IsControl(letter) {
			cleaned.WriteRune(' ')
		} else {
			cleaned.WriteRune(letter)
		}
	}
	return strings.Join(strings.Fields(cleaned.String()), " ")
}

func (t Tool) Run(_ context.Context, data jsontext.Value) (string, error) {
	var arguments struct {
		Title string `json:"title"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if t.Sessions == nil {
		return "", fmt.Errorf("session titles are unavailable")
	}
	title := cleanTitle(arguments.Title)
	if title == "" {
		return "", fmt.Errorf("title is required")
	}
	if utf8.RuneCountInString(title) > session.MaxTitleRunes {
		return "", fmt.Errorf("title must be %d characters or fewer", session.MaxTitleRunes)
	}
	if err := t.Sessions.SetTitle(title); err != nil {
		return "", err
	}
	return "Session title set to: " + title, nil
}
