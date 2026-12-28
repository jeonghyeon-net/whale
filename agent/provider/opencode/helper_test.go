package opencode

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const testCatalog = `{"data":[
	{"id":"glm","type":"chat","limit":{"context":1000,"output":100},"cost":{"text":{"input":{"price":1}}},
		"modalities":{"input":["text","image/png"]},"capabilities":{"tools":{"supported":true}},
		"api":{"chat-completions":{"compatibility":{"reasoning_field":"reasoning_content"}}}},
	{"id":"gpt","type":"chat","limit":{"context":1000,"input":850,"output":400},"cost":{"text":{"input":{"price":1}}},
		"modalities":{"input":["text","image/png","application/pdf"]},"capabilities":{"tools":{"supported":true}},
		"api":{"responses":{}}},
	{"id":"claude","type":"chat","limit":{"context":1000,"output":100},"cost":{"text":{"input":{"price":1}}},
		"modalities":{"input":["text"]},"capabilities":{"tools":{"supported":true}},"api":{"messages":{}}},
	{"id":"free","type":"chat","limit":{"context":1000,"output":100},"cost":{"text":{"input":{"price":0}}},
		"modalities":{"input":["text"]},"capabilities":{"tools":{"supported":true}},"api":{"chat-completions":{}}},
	{"id":"talk","type":"chat","limit":{"context":1000,"output":100},"capabilities":{"tools":{"supported":false}}},
	{"id":"embed","type":"embedding","limit":{"context":1000,"output":100},"capabilities":{"tools":{"supported":true}}}
]}`

type answers map[string]http.HandlerFunc

func (a answers) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/v1/models" {
		io.WriteString(w, testCatalog)
		return
	}
	name := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer key-")
	if r.URL.Path == "/v1/usage" {
		name += " usage"
	}
	answer, isKnown := a[name]
	if !isKnown {
		answer = http.NotFound
	}
	answer(w, r)
}

func open(t *testing.T, answers answers, names ...string) *Provider {
	t.Helper()
	server := httptest.NewServer(answers)
	t.Cleanup(server.Close)
	var accounts []string
	for _, name := range names {
		accounts = append(accounts, fmt.Sprintf(`{"name":%q,"api_key":"key-%s","url":%q}`, name, name, server.URL))
	}
	provider, err := Open(save(t, `{"accounts":[`+strings.Join(accounts, ",")+`]}`))
	mustNot(t, err)
	return provider
}

func save(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "opencode.json")
	mustNot(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func mustModel(t *testing.T, provider *Provider, id session.ModelID) *Model {
	t.Helper()
	model, err := provider.Model(t.Context(), {ID: id})
	mustNot(t, err)
	return model.(*Model)
}

func mustNot(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func mustEqual[Value comparable](t *testing.T, got, want Value) {
	t.Helper()
	if got != want {
		t.Fatalf("\n got %v\nwant %v", got, want)
	}
}

func say(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		io.WriteString(w, body)
	}
}

func refuse(status int, kind, message string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, fmt.Sprintf(`{"type":"error","error":{"type":%q,"message":%q}}`, kind, message), status)
	}
}

func chatText(text string) string {
	return fmt.Sprintf("data: {\"choices\":[{\"delta\":{\"content\":%q},\"finish_reason\":\"stop\"}]}\n\n", text)
}

type recorder struct {
	mutex  sync.Mutex
	bodies []string
	header http.Header
}

func (r *recorder) record(answer string) http.HandlerFunc {
	return func(w http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		r.mutex.Lock()
		defer r.mutex.Unlock()
		r.bodies = append(r.bodies, string(body))
		r.header = request.Header
		io.WriteString(w, answer)
	}
}

type screen struct{ text string }

func (s *screen) show(delta loop.Delta) {
	if delta.Restarted {
		s.text += "|"
	}
	s.text += delta.Text
}

func ask(messages ...session.Message) loop.Request {
	return {SessionID: "s1", Context: {Messages: messages}, Show: func(loop.Delta) {}}
}

func user(text string) session.UserMessage {
	return {Content: {{Text: text}}}
}
