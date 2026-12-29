package hooks

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"
)

type Result struct {
	UpdatedInput      jsontext.Value `json:"updatedInput"`
	AdditionalContext string         `json:"additionalContext"`
}

const maxResponse = 64 << 10

func (h rule) run(ctx context.Context, cwd string, data []byte) (Result, error) {
	child, cancel := context.WithTimeout(ctx, time.Duration(h.Timeout)*time.Second)
	defer cancel()
	if !h.JSON {
		return Result{}, execute(child, cwd, h.Command, data)
	}
	stdout := capture{limit: maxResponse + 1, onOverflow: cancel}
	err := launch(child, cwd, h.Command, data, &stdout)
	if len(stdout.data) > maxResponse {
		return Result{}, errors.New("JSON response exceeds 64 KiB")
	}
	if err != nil {
		return Result{}, err
	}
	return h.decode(stdout.data)
}

func (h rule) decode(data jsontext.Value) (Result, error) {
	if data.Kind() != '{' {
		return Result{}, errors.New("expected a JSON object")
	}
	var response struct {
		Result
		Decision jsontext.Value `json:"decision"`
		Reason   string         `json:"reason"`
	}
	if err := json.Unmarshal(data, &response, json.RejectUnknownMembers(true)); err != nil {
		return Result{}, fmt.Errorf("invalid JSON response: %s", cleanDiagnostic(err.Error()))
	}
	if response.Decision != nil {
		var decision string
		if !h.Event.gate() || json.Unmarshal(response.Decision, &decision) != nil || decision != "block" {
			return Result{}, errors.New("expected decision block on a pre-event")
		}
		if reason := cleanDiagnostic(response.Reason); reason != "" {
			return Result{}, fmt.Errorf("blocked: %s", reason)
		}
		return Result{}, errors.New("blocked")
	}
	if response.Reason != "" {
		return Result{}, errors.New("expected decision block on a pre-event")
	}
	if response.UpdatedInput != nil && (h.Event != PreToolUse || response.UpdatedInput.Kind() != '{') {
		return Result{}, errors.New("updatedInput requires a PreToolUse object")
	}
	return response.Result, nil
}
