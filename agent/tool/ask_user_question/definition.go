package ask_user_question

import (
	_ "embed"
	"encoding/json/jsontext"
)

type Tool struct {
	User User
}

func (Tool) Name() string               { return "ask_user_question" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = "Ask the user a concise question when you need confirmation, a choice, or missing information before proceeding. An answer item with empty selected and no custom means the user skipped that question: continue without it, do not ask it again, and do not treat the skip as permission."

//go:embed parameters.json
var parameters string
