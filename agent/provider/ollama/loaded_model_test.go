package ollama

import (
	"strings"
	"testing"
)

const localDetails = `{"details":{"format":"gguf"},"model_info":{"general.architecture":"whale","whale.context_length":40000}}`

func TestALocalModelHasTheRoomItWasLoadedWith(t *testing.T) {
	missing := respond(404, `{"error":"model not found"}`)
	provider := openWithTwoAccounts(t, answers{
		"Bearer 1 /api/show": respond(200, localDetails), "Bearer 2 /api/show": missing,
		"Bearer 1 /api/generate": respond(200, `{"done":true}`),
		"Bearer 1 /api/ps":       respond(200, `{"models":[{"name":"deep:latest","context_length":4096}]}`),
	})
	model, err := provider.Model(t.Context(), {ID: "deep"})
	if err != nil || model.ContextTokens() != 4096 {
		t.Fatal(model, err)
	}
}

func TestOnlyAccountsWithTheModelAreAsked(t *testing.T) {
	provider := openWithTwoAccounts(t, answers{
		"Bearer 1 /api/show": respond(404, `{"error":"model not found"}`), "Bearer 2 /api/show": respond(200, details),
		"Bearer 2 /v1/chat/completions": say("hello"),
	})
	model, err := provider.Model(t.Context(), {ID: "deep"})
	if err != nil {
		t.Fatal(err)
	}
	if reply, err := model.Reply(t.Context(), requestShowing(ignore)); err != nil || !strings.Contains(reply.Message.Text, "hello") {
		t.Fatal(reply, err)
	}
}
