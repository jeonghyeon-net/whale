package openai

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type fakeOpenAI struct {
	*httptest.Server
	mutex     sync.Mutex
	routes    *http.ServeMux
	refreshes int
	onRefresh func()
	answers   map[bearerToken][]string
	requests  []receivedRequest
}

type receivedRequest struct {
	token bearerToken
	body  string
}

const (
	helloAnswer = `data: {"type":"response.output_text.delta","delta":"hello"}

data: {"type":"response.output_item.done","item":{"type":"message","id":"msg_1","role":"assistant","status":"completed","content":[{"type":"output_text","text":"hello"}]}}

data: {"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":10,"output_tokens":5,"input_tokens_details":{"cached_tokens":4}}}}

`
	callAnswer = `data: {"type":"response.reasoning_summary_text.delta","delta":"think"}

data: {"type":"response.output_item.done","item":{"type":"reasoning","id":"rs_1","summary":[],"encrypted_content":"secret"}}

data: {"type":"response.output_item.done","item":{"type":"function_call","id":"fc_1","call_id":"call_1","name":"bash","namespace":"functions","arguments":"{\"command\":\"ls\"}","status":"completed"}}

data: {"type":"response.completed","response":{"status":"completed"}}

`
	halfAnswer   = "data: {\"type\":\"response.output_text.delta\",\"delta\":\"half\"}\n\n"
	limitInside  = halfAnswer + `data: {"type":"response.failed","response":{"error":{"code":"subscription_sharing_usage_limit_exceeded","message":"Usage limit reached."}}}` + "\n\n"
	limitFailure = `429 {"error":{"type":"rate_limit_error","code":"subscription_sharing_usage_limit_exceeded","message":"Usage limit reached."}}`
)

func startFake(t *testing.T) *fakeOpenAI {
	fake := &fakeOpenAI{routes: http.NewServeMux(), answers: map[bearerToken][]string{}, onRefresh: func() {}}
	fake.Server = httptest.NewServer(fake.routes)
	t.Cleanup(fake.Close)
	fake.routes.HandleFunc("POST /api/accounts/oauth/token", fake.refresh)
	fake.routes.HandleFunc("GET /v1/models", fake.models)
	fake.routes.HandleFunc("POST /v1/responses", fake.respond)
	return fake
}

func (f *fakeOpenAI) refresh(writer http.ResponseWriter, request *http.Request) {
	f.mutex.Lock()
	onRefresh, count := f.onRefresh, f.refreshes
	f.refreshes++
	f.mutex.Unlock()
	onRefresh()
	if request.FormValue("refresh_token") != fmt.Sprint("refresh-", count) {
		http.Error(writer, `{"error":"refresh_token_reused"}`, http.StatusBadRequest)
		return
	}
	fmt.Fprintf(writer, `{"access_token":"access-%d","refresh_token":"refresh-%d","expires_in":3600}`, count+1, count+1)
}

func (f *fakeOpenAI) models(writer http.ResponseWriter, request *http.Request) {
	token := f.remember(request)
	switch {
	case strings.HasPrefix(string(token), "sk-bad"):
		http.Error(writer, `{"error":{"code":"invalid_api_key"}}`, http.StatusUnauthorized)
	case strings.HasPrefix(string(token), "sk-"):
		io.WriteString(writer, `{"data":[{"id":"gpt-6"},{"id":"gpt-4o"}]}`)
	default:
		io.WriteString(writer, `{"models":[{"slug":"gpt-6","visibility":"list","context_window":500000},{"slug":"secret","visibility":"hide"}]}`)
	}
}

func (f *fakeOpenAI) respond(writer http.ResponseWriter, request *http.Request) {
	answer := f.nextAnswer(f.remember(request))
	status := 0
	if fmt.Sscanf(answer, "%d", &status); status != 0 {
		writer.WriteHeader(status)
		answer = answer[4:]
	}
	io.WriteString(writer, answer)
	if answer == halfAnswer {
		http.NewResponseController(writer).Flush()
		<-request.Context().Done()
	}
}

func (f *fakeOpenAI) remember(request *http.Request) bearerToken {
	body, _ := io.ReadAll(request.Body)
	token := bearerToken(strings.TrimPrefix(request.Header.Get("Authorization"), "Bearer "))
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.requests = append(f.requests, {token: token, body: string(body)})
	return token
}

func (f *fakeOpenAI) nextAnswer(token bearerToken) string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	answers := f.answers[token]
	if len(answers) == 0 {
		return helloAnswer
	}
	f.answers[token] = answers[1:]
	return answers[0]
}

func (f *fakeOpenAI) lastBody() string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.requests[len(f.requests)-1].body
}

func (f *fakeOpenAI) wantTokens(t *testing.T, want ...bearerToken) {
	t.Helper()
	f.mutex.Lock()
	defer f.mutex.Unlock()
	var got []bearerToken
	for _, request := range f.requests {
		got = append(got, request.token)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("the server saw %v, want %v", got, want)
	}
	f.requests = nil
}

func (f *fakeOpenAI) wantRefreshes(t *testing.T, want int) {
	t.Helper()
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.refreshes != want {
		t.Fatalf("%d refreshes, want %d", f.refreshes, want)
	}
}

func (f *fakeOpenAI) save(t *testing.T, accounts ...accountSettings) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "openai.json")
	saved := settings{BaseURL: f.URL + "/v1", AuthURL: f.URL, Accounts: accounts}
	mustNot(t, settingsFile{path: path}.write(saved))
	return path
}

func (f *fakeOpenAI) open(t *testing.T, accounts ...accountSettings) *Provider {
	t.Helper()
	return mustOpen(t, f.save(t, accounts...))
}

func (f *fakeOpenAI) openModel(t *testing.T, accounts ...accountSettings) *Model {
	t.Helper()
	model, err := f.open(t, accounts...).Model(t.Context(), {ID: "gpt-6"})
	mustNot(t, err)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.requests = nil
	return model.(*Model)
}

func keyAccount(name loop.AccountName) accountSettings {
	return {Name: name, APIKey: bearerToken("sk-" + name)}
}

func planAccount(name loop.AccountName, validFor time.Duration) accountSettings {
	return {Name: name, ChatGPT: {
		ClientID:     "oaiapp_1",
		Subject:      "user_1",
		AccessToken:  "access-0",
		RefreshToken: "refresh-0",
		RefreshAt:    time.Now().Add(validFor - 5*time.Minute),
		ExpiresAt:    time.Now().Add(validFor),
	}}
}

func mustOpen(t *testing.T, path string) *Provider {
	t.Helper()
	provider, err := Open(path)
	mustNot(t, err)
	return provider
}

func mustNot(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got error %v, want %q", err, want)
	}
}

func ask(messages ...session.Message) loop.Request {
	return {SessionID: "s1", Context: {Messages: messages}, Show: func(loop.Delta) {}}
}

func userSays(text string) session.UserMessage {
	return {Content: {{Text: text}}}
}

func mustReply(t *testing.T, model *Model, request loop.Request) loop.Reply {
	t.Helper()
	reply, err := model.Reply(t.Context(), request)
	mustNot(t, err)
	return reply
}

func inputOf(t *testing.T, body string) []string {
	t.Helper()
	var request struct {
		Input []responses.JSONSchema `json:"input"`
	}
	mustNot(t, json.Unmarshal([]byte(body), &request))
	var items []string
	for _, item := range request.Input {
		items = append(items, string(item))
	}
	return items
}

func wantLines(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	mustNot(t, err)
	return string(data)
}
