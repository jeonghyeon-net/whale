package apply_patch

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments struct {
		Input string `json:"input"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	operations, err := parsePatch(arguments.Input)
	if err != nil {
		return "", err
	}
	changes, err := t.prepareAll(ctx, operations)
	defer closeAll(changes)
	if err != nil {
		return "", fmt.Errorf("the patch was rejected before any change:\n%w", err)
	}
	return applyAll(changes)
}

func (t Tool) prepareAll(ctx context.Context, operations []*operation) ([]*change, error) {
	if len(operations) == 0 {
		return nil, errors.New("it has no file operations")
	}
	var changes []*change
	var problems []error
	isUsed := map[string]bool{}
	for _, operation := range operations {
		prepared, err := t.prepareUnused(ctx, operation, isUsed)
		changes, problems = append(changes, prepared), append(problems, err)
	}
	return changes, errors.Join(problems...)
}

func (t Tool) prepareUnused(ctx context.Context, operation *operation, isUsed map[string]bool) (*change, error) {
	paths := t.touchedBy(operation)
	if at := slices.IndexFunc(paths, func(path string) bool { return isUsed[path] }); at >= 0 {
		return &change{}, fmt.Errorf("- %s appears twice; name each file once and put all its hunks under one header", paths[at])
	}
	for _, path := range paths {
		isUsed[path] = true
	}
	prepared, err := t.prepare(ctx, operation)
	if err != nil {
		return prepared, fmt.Errorf("- %s %s: %w", operation.action, operation.path, err)
	}
	return prepared, nil
}

func closeAll(changes []*change) {
	for _, change := range changes {
		change.close()
	}
}

func applyAll(changes []*change) (string, error) {
	var done []string
	var err error
	for len(done) < len(changes) && err == nil {
		next := changes[len(done)]
		err = next.apply()
		if err == nil {
			done = append(done, next.describe())
		}
	}
	if err != nil {
		failed := changes[len(done)]
		applied := strings.Join(done, ", ")
		if applied == "" {
			applied = "(none)"
		}
		return "", fmt.Errorf("the patch stopped at %s: %w\nalready applied: %s\nnot applied: %d more", failed.describe(), err, applied, len(changes)-len(done)-1)
	}
	return "Success. Updated the following files:\n" + strings.Join(done, "\n"), nil
}
