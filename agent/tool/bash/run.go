package bash

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"fmt"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	arguments, err := parseArguments(data)
	if err != nil {
		return "", err
	}
	timeout := arguments.timeout()
	limited, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	result, err := runCommand(limited, arguments.Command, t.resolve(arguments.Workdir))
	if err := cmp.Or(ctx.Err(), err); err != nil {
		return "", err
	}
	if limited.Err() != nil {
		return fmt.Sprintf("%s\n[timed out after %s]", result, timeout), nil
	}
	return result, nil
}
