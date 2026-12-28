package job_kill

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
)

type arguments struct {
	JobID  string `json:"job_id"`
	Reason string `json:"reason"`
}

func (t Tool) Run(_ context.Context, data jsontext.Value) (string, error) {
	var parsed arguments
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if parsed.JobID == "" {
		return "", errors.New("job_id is required")
	}
	return t.Jobs.Kill(parsed.JobID, parsed.Reason)
}
