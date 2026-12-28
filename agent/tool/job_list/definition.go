package job_list

import (
	"context"
	"encoding/json/jsontext"
)

type Jobs interface {
	List() string
}

type Tool struct {
	Jobs Jobs
}

func (Tool) Name() string               { return "job_list" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

func (t Tool) Run(context.Context, jsontext.Value) (string, error) {
	return t.Jobs.List(), nil
}

const description = `List your background jobs (running and finished) with their ids, kinds, and statuses.`

const parameters = `{
	"type": "object",
	"properties": {}
}`
