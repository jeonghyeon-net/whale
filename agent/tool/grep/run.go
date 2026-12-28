package grep

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type arguments struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path"`
	Include string `json:"include"`
}

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments arguments
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if arguments.Pattern == "" {
		return "", errors.New("invalid arguments: pattern must be a non-empty string")
	}
	if strings.HasPrefix(arguments.Include, "!") {
		return "", errors.New("invalid arguments: include must be a positive glob filter")
	}
	found, err := t.search(ctx, t.options(arguments)...)
	if found == "" && err == nil {
		return "No matches found" + hintFor(arguments.Include), nil
	}
	return found, err
}

func (t Tool) options(arguments arguments) []string {
	longestLine := strconv.Itoa(max(1, t.MaxOutputBytes/linesPerOutput))
	options := []string{"--no-config", "--color=never", "--heading", "--line-number", "--max-columns=" + longestLine, "--max-columns-preview"}
	if arguments.Include != "" {
		options = append(options, "--glob="+arguments.Include)
	}
	options = append(options, "--regexp="+arguments.Pattern, "--")
	if arguments.Path != "" {
		return append(options, expandHome(arguments.Path))
	}
	return append(options, "./")
}

func hintFor(include string) string {
	if strings.Contains(include, ",") && !strings.Contains(include, "{") {
		return "; include is one glob, so write *.{ts,js} instead of *.ts,*.js"
	}
	return ""
}

const linesPerOutput = 50
