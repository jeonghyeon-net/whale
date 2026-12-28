package ollama

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/session"
)

var (
	png = session.File{MediaType: "image/png", Data: []byte("\x89PNG\r\n\x1a\n")}
	pdf = session.File{MediaType: "application/pdf", Data: []byte("%PDF-1.7")}
)

func encodedMessages(t *testing.T, model Model, messages ...session.Message) string {
	request := model.chatRequest({Context: {Setup: {System: "be brief"}, Messages: messages}})
	encoded, err := json.Marshal(request.Messages)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(string(encoded), "]")
}

func requireSame(t *testing.T, got, want string) {
	t.Helper()
	if want = strings.ReplaceAll(want, "\n", ""); got != want {
		t.Fatalf("\n got %s\nwant %s", got, want)
	}
}

func TestToolStepWithFiles(t *testing.T) {
	model := Model{choice: {ID: "deep"}, seesImages: true}
	calls := []session.ToolCall{{ID: "a", Name: "read", Arguments: `{"n":1}`}, {ID: "b", Name: "read", Arguments: "{}"}}
	step := []session.Message{
		userSays("go"),
		session.AssistantMessage{Model: "deep", Reasoning: "hm", ToolCalls: calls},
		session.ToolResult{CallID: "a", Content: {{Text: "one", File: png}, {Text: "two"}}},
		session.ToolResult{CallID: "b", Content: {{File: pdf}}},
	}
	want := `[{"role":"system","content":"be brief"},
{"role":"user","content":[{"type":"text","text":"go"}]},
{"role":"assistant","content":"","reasoning":"hm","tool_calls":[
{"id":"a","type":"function","function":{"name":"read","arguments":"{\"n\":1}"}},
{"id":"b","type":"function","function":{"name":"read","arguments":"{}"}}]},
{"role":"tool","tool_call_id":"a","content":"one\ntwo"},
{"role":"tool","tool_call_id":"b","content":"[application/pdf file left out: this model cannot read it]"},
{"role":"user","content":[{"type":"text","text":"[files returned by the tool calls above]"},
{"type":"image_url","image_url":{"url":"data:image/png;base64,iVBORw0KGgo="}}]}`
	first := encodedMessages(t, model, step...)
	requireSame(t, first, want)
	second := encodedMessages(t, model, append(step, userSays("wait"), userSays("go on"))...)
	if !strings.HasPrefix(second, first) {
		t.Fatalf("the next step changed the cached prefix\n%s\n%s", first, second)
	}
}

func TestMessageOfAnotherModel(t *testing.T) {
	foreign := session.AssistantMessage{
		Model:        "other",
		Text:         "ok",
		Reasoning:    "secret",
		ToolCalls:    {{ID: "call_1|fc_2", Name: "bash", Arguments: "{\"cut\xff"}},
		ProviderData: []byte(`[{"encrypted":"x"}]`),
	}
	want := `[{"role":"system","content":"be brief"},
{"role":"assistant","content":"ok","tool_calls":[{"id":"call_1|fc_2","type":"function",
"function":{"name":"bash","arguments":"{\"invalid_arguments\":\"{\\\"cut�\"}"}}]}`
	requireSame(t, encodedMessages(t, {choice: {ID: "deep"}}, foreign), want)
}

func TestUnreadableFilesBecomeNotes(t *testing.T) {
	gif := session.File{MediaType: "image/gif", Data: []byte("GIF89a")}
	mislabeled := session.File{MediaType: "image/png", Data: []byte("hello")}
	message := session.UserMessage{Content: {{File: gif}, {File: mislabeled}}}
	want := `[{"role":"system","content":"be brief"},
{"role":"user","content":[{"type":"text","text":"[image/gif file left out: this model cannot read it]"},
{"type":"text","text":"[image/png file left out: this model cannot read it]"}]}`
	requireSame(t, encodedMessages(t, {seesImages: true}, message), want)
	blind := encodedMessages(t, {}, session.UserMessage{Content: {{File: png}}})
	if strings.Contains(blind, "image_url") {
		t.Fatal(blind)
	}
}
