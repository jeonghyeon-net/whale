package web_search

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, name string, handler http.HandlerFunc) *Service {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return {Name: name, URL: server.URL, Tool: "find", Arguments: {"q": ArgumentQuery, "n": ArgumentMaxResults}}
}

func respond(status int, contentType, body string) http.HandlerFunc {
	return func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", contentType)
		writer.WriteHeader(status)
		fmt.Fprint(writer, body)
	}
}

func receive(request *http.Request) call {
	var sent call
	json.UnmarshalRead(request.Body, &sent)
	return sent
}

func resultWith(text string) string {
	quoted, _ := json.Marshal(text)
	return fmt.Sprintf(`{"jsonrpc": "2.0", "id": 1, "result": {"content": [{"type": "text", "text": %s}]}}`, quoted)
}

func find(text string) http.HandlerFunc {
	return respond(200, "application/json", resultWith(text))
}

func run(t *testing.T, arguments string, services ...*Service) (string, error) {
	t.Helper()
	return Tool{Services: services, MaxOutputBytes: 1000}.Run(t.Context(), []byte(arguments))
}

func mustRun(t *testing.T, arguments string, services ...*Service) string {
	t.Helper()
	text, err := run(t, arguments, services...)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func mustFail(t *testing.T, arguments string, services ...*Service) string {
	t.Helper()
	text, err := run(t, arguments, services...)
	if err == nil {
		t.Fatalf("got %q, want an error", text)
	}
	return err.Error()
}

func wantContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Fatalf("got %.900q, want it to contain %q", text, want)
	}
}

func wantText(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
