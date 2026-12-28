package job_output

import (
	"context"
	"encoding/json/jsontext"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	arguments, err := parseArguments(data)
	if err != nil {
		return "", err
	}
	return t.Jobs.Output(ctx, arguments.JobID, arguments.waitTime())
}
