package skill

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"strings"
	"testing"
)

type fakeSkills map[string]string

func (s fakeSkills) LoadForModel(name string) (string, error) {
	if text, found := s[name]; found {
		return text, nil
	}
	return "", errors.New("unknown, use: deploy")
}

func TestRunLoadsTheNamedSkill(t *testing.T) {
	tool := Tool{Skills: fakeSkills{"deploy": "steps"}}
	text, err := tool.Run(t.Context(), jsontext.Value(`{"name": "deploy"}`))
	if text != "steps" || err != nil {
		t.Fatalf("got %q, %v", text, err)
	}
	if !tool.Parameters().IsValid() {
		t.Fatal("the parameters are not valid JSON")
	}
}

func TestRunFails(t *testing.T) {
	wantError(t, `{"name": "other"}`, "use: deploy")
	wantError(t, `{}`, "name is required")
	wantError(t, `{"name": 1}`, "invalid arguments")
	wantError(t, `{"name": `, "invalid arguments")
}

func wantError(t *testing.T, arguments, want string) {
	t.Helper()
	_, err := Tool{Skills: fakeSkills{}}.Run(t.Context(), jsontext.Value(arguments))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("%s: got %v, want %q", arguments, err, want)
	}
}

func TestRunStopsWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := Tool{Skills: fakeSkills{"deploy": "steps"}}.Run(ctx, jsontext.Value(`{"name": "deploy"}`))
	if err != context.Canceled {
		t.Fatalf("got %v", err)
	}
}
