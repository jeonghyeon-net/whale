package glob

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments struct {
		Pattern string `json:"pattern"`
		Path    string `json:"path"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if arguments.Pattern == "" {
		return "", errors.New("invalid arguments: pattern must be a non-empty string")
	}
	options := []string{"--no-config", "--color=never", "--files", "--hidden", "--no-ignore", "--sortr=modified",
		"--glob=" + arguments.Pattern, "--glob=!.git"}
	if arguments.Path != "" {
		t.Directory = t.resolve(arguments.Path)
		options = append(options, "--", t.Directory)
	}
	found, err := t.search(ctx, options...)
	if found == "" && err == nil {
		return "No files found", nil
	}
	return found, err
}
