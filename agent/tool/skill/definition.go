package skill

import "encoding/json/jsontext"

type Tool struct {
	Skills Skills
}

type Skills interface {
	LoadForModel(name string) (string, error)
}

func (Tool) Name() string               { return "skill" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "Load the full instructions for a skill. Call it before acting on a task that names or clearly matches a skill in the session skill catalog."

const parameters = `{
	"type": "object",
	"properties": {
		"name": {"type": "string", "description": "The exact skill name from the available skills list."}
	},
	"required": ["name"]
}`
