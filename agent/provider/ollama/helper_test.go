package ollama

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const details = `{"capabilities":["thinking","vision"],"model_info":{"general.architecture":"whale","whale.context_length":40000}}`

type answers map[string]http.HandlerFunc

func openWithTwoAccounts(t *testing.T, answers answers) *Provider {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answers[r.Header.Get("Authorization")+" "+r.URL.Path](w, r)
	}))
	t.Cleanup(server.Close)
	content := `{"accounts":[{"name":"main","api_key":"1","url":%q},{"name":"second","api_key":"2","url":%q}]}`
	provider, err := Open(writeSettings(t, fmt.Sprintf(content, server.URL, server.URL+"/")))
	if err != nil {
		t.Fatal(err)
	}
	return provider
}

func openModel(t *testing.T, first, second http.HandlerFunc) *Model {
	provider := openWithTwoAccounts(t, answers{
		"Bearer 1 /api/show":            respond(200, details),
		"Bearer 2 /api/show":            respond(200, details),
		"Bearer 1 /v1/chat/completions": first,
		"Bearer 2 /v1/chat/completions": second,
	})
	model, err := provider.Model(t.Context(), {ID: "deep"})
	if err != nil {
		t.Fatal(err)
	}
	return model.(*Model)
}

func writeSettings(t *testing.T, content string) string {
	path := filepath.Join(t.TempDir(), "ollama.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, body)
	}
}

func say(text string) http.HandlerFunc {
	return respond(200, fmt.Sprintf("data: {\"choices\":[{\"delta\":{\"content\":%q},\"finish_reason\":\"stop\"}]}\n\n", text))
}

func requestShowing(show func(loop.Delta)) loop.Request {
	return {SessionID: "s", Show: show, Context: {Messages: {userSays("hi")}}}
}

func userSays(text string) session.UserMessage {
	return {Content: {{Text: text}}}
}

func ignore(loop.Delta) {}
