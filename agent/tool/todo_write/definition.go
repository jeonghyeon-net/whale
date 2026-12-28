package todo_write

import (
	_ "embed"
	"encoding/json/jsontext"
)

type Tool struct{}

func (Tool) Name() string               { return "todo_write" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "Record and update a task list to plan multi-step work and show progress; skip it for trivial single-step tasks. Add one todo per concrete step before you start. While work remains, keep the todos being worked on `in_progress`, several only when work runs in parallel. Mark each todo `completed` as soon as it is done."

//go:embed parameters.json
var parameters string
