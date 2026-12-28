package ask_user_question

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
)

type User interface {
	Ask(context.Context, []Question) ([]Answer, error)
}

type QuestionID string

type Question struct {
	ID          QuestionID `json:"id"`
	Text        string     `json:"question"`
	Header      string     `json:"header"`
	Options     []Option   `json:"options"`
	MultiSelect bool       `json:"multi_select"`
}

type Option struct {
	Label       string `json:"label"`
	Description string `json:"description"`
}

type Answer struct {
	ID       QuestionID `json:"id"`
	Selected []string   `json:"selected"`
	Custom   string     `json:"custom,omitzero"`
}

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments struct {
		Questions []Question `json:"questions"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if len(arguments.Questions) == 0 {
		return "", errors.New("invalid arguments: questions must not be empty")
	}
	answers, err := t.User.Ask(ctx, arguments.Questions)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(map[string][]Answer{"answers": answers})
	return string(encoded), err
}
