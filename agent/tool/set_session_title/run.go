package set_session_title

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
)

type arguments struct {
	Title string `json:"title"`
}

func (t Tool) Run(_ context.Context, data jsontext.Value) (string, error) {
	var arguments arguments
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	return "The title is set.", t.Session.SetTitle(arguments.Title)
}
