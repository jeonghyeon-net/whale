package job_output

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"time"
)

type arguments struct {
	JobID     string `json:"job_id"`
	Wait      bool   `json:"wait"`
	TimeoutMS int    `json:"timeout_ms"`
}

func parseArguments(data jsontext.Value) (arguments, error) {
	var parsed arguments
	if err := json.Unmarshal(data, &parsed); err != nil {
		return parsed, fmt.Errorf("invalid arguments: %w", err)
	}
	return parsed, parsed.validate()
}

func (a arguments) validate() error {
	if a.JobID == "" {
		return errors.New("job_id is required")
	}
	return nil
}

const (
	defaultWait = 30 * time.Second
	longestTime = math.MaxInt64 / int(time.Millisecond)
)

func (a arguments) waitTime() time.Duration {
	if !a.Wait {
		return 0
	}
	milliseconds := min(max(a.TimeoutMS, 0), longestTime)
	return cmp.Or(time.Duration(milliseconds)*time.Millisecond, defaultWait)
}
