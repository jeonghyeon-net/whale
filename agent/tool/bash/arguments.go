package bash

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"time"
)

type arguments struct {
	Command   string `json:"command"`
	Workdir   string `json:"workdir"`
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
	if strings.TrimSpace(a.Command) == "" {
		return errors.New("command is required")
	}
	return nil
}

const (
	defaultTimeout = 2 * time.Minute
	maxTimeout     = 10 * time.Minute
)

func (a arguments) timeout() time.Duration {
	milliseconds := min(max(a.TimeoutMS, 0), int(maxTimeout/time.Millisecond))
	return cmp.Or(time.Duration(milliseconds)*time.Millisecond, defaultTimeout)
}
