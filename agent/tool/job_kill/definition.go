package job_kill

import "encoding/json/jsontext"

type Jobs interface {
	Kill(id, reason string) (string, error)
}

type Tool struct {
	Jobs Jobs
}

func (Tool) Name() string               { return "job_kill" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = `Request cancellation of a running background job.`

const parameters = `{
	"type": "object",
	"properties": {
		"job_id": {"type": "string", "description": "Job id returned by the tool that started the background work."},
		"reason": {"type": "string", "description": "Optional short reason, recorded in the status of the job."}
	},
	"required": ["job_id"]
}`
