package opencode

import (
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const chatToolCall = `data: {"choices":[{"delta":{"reasoning_content":"think"}}]}

data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"functions.bash:0","function":{"name":"bash","arguments":"{}"},"extra_content":{"google":{"thought_signature":"sig"}}}]}}]}

data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}

data: {"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":5,"prompt_tokens_details":{"cached_tokens":4}}}

data: [DONE]

`

func chatBody(t *testing.T, id session.ModelID, messages ...session.Message) string {
	t.Helper()
	encoded, err := json.Marshal(chatMessages({Messages: messages}, mustModel(t, open(t, answers{}, "a"), id).offers[0].model))
	mustNot(t, err)
	return string(encoded)
}

func TestChatToolCallReturnsAsItCame(t *testing.T) {
	model := mustModel(t, open(t, answers{"a": say(chatToolCall)}, "a"), "glm")
	reply, err := model.Reply(t.Context(), ask(user("hi")))
	mustNot(t, err)
	mustEqual(t, reply.Usage, loop.Usage{InputTokens: 10, CachedTokens: 4, OutputTokens: 5})
	mustEqual(t, reply.Message.ContextTokens, 15)
	result := session.ToolResult{CallID: reply.Message.ToolCalls[0].ID, Content: {{Text: "done"}}}
	mustEqual(t, chatBody(t, "glm", reply.Message, result), `[`+
		`{"role":"assistant","content":"","reasoning_content":"think","tool_calls":[{"id":"functions.bash:0","type":"function",`+
		`"function":{"name":"bash","arguments":"{}"},"extra_content":{"google":{"thought_signature":"sig"}}}]},`+
		`{"role":"tool","tool_call_id":"functions.bash:0","content":"done"}]`)
}

func TestChatRebuildsForeignMessages(t *testing.T) {
	image := session.Content{File: {MediaType: "image/png", Data: []byte("i")}}
	video := session.Content{File: {MediaType: "video/mp4", Data: []byte("v")}}
	foreign := session.AssistantMessage{
		Model:        "glm",
		Text:         "reading",
		Reasoning:    "secret",
		ToolCalls:    {{ID: "call|one", Name: "read", Arguments: `{"a":1}`}, {ID: "call|two", Name: "read", Arguments: "{}"}},
		ProviderData: []byte(`[{"provider":"opencode"}]`),
	}
	got := chatBody(t, "glm", user("hi"), foreign,
		session.ToolResult{CallID: "call|two", Content: {image, video}},
		session.ToolResult{CallID: "call|one"},
		session.AssistantMessage{Model: "glm"},
		user(" "),
	)
	one, two := string(idForEveryModel("call|one")), string(idForEveryModel("call|two"))
	mustEqual(t, got, `[{"role":"user","content":[{"type":"text","text":"hi"}]},`+
		`{"role":"assistant","content":"reading","reasoning_content":"","tool_calls":[`+
		`{"id":"`+one+`","type":"function","function":{"name":"read","arguments":"{\"a\":1}"}},`+
		`{"id":"`+two+`","type":"function","function":{"name":"read","arguments":"{}"}}]},`+
		`{"role":"tool","tool_call_id":"`+two+`","content":"[image/png file attached in the next user message]\n[video/mp4 file left out: this model cannot read it]"},`+
		`{"role":"tool","tool_call_id":"`+one+`","content":"[empty]"},`+
		`{"role":"user","content":[{"type":"image_url","image_url":{"url":"data:image/png;base64,aQ=="}}]},`+
		`{"role":"user","content":[{"type":"text","text":"[empty]"}]}]`)
}

const (
	chatCutShort      = `data: {"choices":[{"delta":{"content":"half"},"finish_reason":"length"}]}`
	responsesCutShort = `data: {"type":"response.output_text.delta","delta":"half"}

data: {"type":"response.incomplete","response":{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"}}}`
)

func TestCutShortAnswers(t *testing.T) {
	for id, body := range map[session.ModelID]string{"glm": chatCutShort, "gpt": responsesCutShort} {
		reply, err := mustModel(t, open(t, answers{"a": say(body + "\n\n")}, "a"), id).Reply(t.Context(), ask(user("hi")))
		mustNot(t, err)
		mustEqual(t, reply.Message.Text, "half")
		mustEqual(t, reply.CutShort, true)
	}
}

func TestCutShortChatDoesNotRunPartialToolCalls(t *testing.T) {
	for _, reason := range []string{"length", "content_filter"} {
		body := `data: {"choices":[{"delta":{"content":"half","tool_calls":[{"index":0,"id":"c","function":{"name":"bash","arguments":"{\"cmd\":"}}]}}]}

data: {"choices":[{"delta":{},"finish_reason":"` + reason + `"}]}

`
		reply, err := mustModel(t, open(t, answers{"a": say(body)}, "a"), "glm").Reply(t.Context(), ask(user("hi")))
		mustNot(t, err)
		if !reply.CutShort || reply.Message.Text != "half" || reply.Message.ToolCalls != nil || len(reply.Message.ProviderData) != 0 {
			t.Fatalf("%s: %+v", reason, reply)
		}
	}
}

func TestChatSendsPromptCacheKey(t *testing.T) {
	var seen recorder
	model := mustModel(t, open(t, answers{"a": seen.record(chatText("ok"))}, "a"), "glm")
	_, err := model.Reply(t.Context(), ask(user("hi")))
	mustNot(t, err)
	if !strings.Contains(seen.bodies[0], `"prompt_cache_key":"s1"`) {
		t.Fatal(seen.bodies[0])
	}
}

func TestBusyUpstreamIsRetried(t *testing.T) {
	busy := `data: {"choices":[{"delta":{"content":"half"},"finish_reason":"insufficient_system_resource"}]}`
	model := mustModel(t, open(t, answers{"a": say(busy + "\n\n")}, "a"), "glm")
	_, err := model.Reply(t.Context(), ask(user("hi")))
	if failure, isFailure := errors.AsType[loop.Failure](err); !isFailure || !failure.Retryable() {
		t.Fatal(err)
	}
}
