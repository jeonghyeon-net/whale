package job_output

import (
	"context"
	"encoding/json/jsontext"
	"time"
)

type Jobs interface {
	Output(ctx context.Context, id string, wait time.Duration) (string, error)
}

type Tool struct {
	Jobs Jobs
}

func (Tool) Name() string               { return "job_output" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = `Read a background job: output since the previous read.`

const parameters = `{
	"type": "object",
	"properties": {
		"job_id": {"type": "string", "description": "Job id returned by the tool that started the background work."},
		"wait": {"type": "boolean", "description": "Block until the job finishes or the timeout expires; a timed-out wait leaves the job running. Defaults to false."},
		"timeout_ms": {"type": "integer", "description": "Max wait in milliseconds with wait: true. Defaults to 30000."}
	},
	"required": ["job_id"]
}`
