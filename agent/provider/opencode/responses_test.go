package opencode

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const (
	reasoningItem = `{"type":"reasoning","id":"rs_1","summary":[],"encrypted_content":"sealed"}`
	messageItem   = `{"type":"message","id":"msg_1","role":"assistant","content":[{"type":"output_text","text":"reading"}],"phase":"commentary"}`
	callItem      = `{"type":"function_call","call_id":"call_1","name":"read","arguments":"{}","id":"fc_1","status":"completed"}`
	resultItem    = `{"type":"function_call_output","call_id":"call_1","output":[{"type":"input_text","text":"done"}]}`
)

const responsesToolCall = `data: {"type":"response.reasoning_summary_text.delta","delta":"think"}

data: {"type":"response.output_item.done","output_index":0,"item":` + reasoningItem + `}

data: {"type":"response.output_text.delta","delta":"reading"}

data: {"type":"response.output_item.done","output_index":1,"item":` + messageItem + `}

data: {"type":"response.output_item.done","output_index":2,"item":` + callItem + `}

data: {"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":10,"output_tokens":5,"input_tokens_details":{"cached_tokens":4}}}}

`

func TestResponsesItemsReturnOnlyToTheirAccount(t *testing.T) {
	provider := open(t, answers{"a": say(responsesToolCall)}, "a", "b")
	model := mustModel(t, provider, "gpt")
	reply, err := model.Reply(t.Context(), ask(user("hi")))
	mustNot(t, err)
	mustEqual(t, reply.Message.Reasoning, "think")
	mustEqual(t, reply.Usage, loop.Usage{InputTokens: 10, CachedTokens: 4, OutputTokens: 5})
	conversation := []session.Message{reply.Message, session.ToolResult{CallID: "call_1", Content: {{Text: "done"}}}}

	requireInput(t, model.offers[0], conversation, "["+reasoningItem+","+messageItem+","+callItem+","+resultItem+"]")
	requireInput(t, model.offers[1], conversation, `[`+
		`{"type":"message","role":"assistant","content":[{"type":"output_text","text":"reading"}]},`+
		`{"type":"function_call","call_id":"call_1","name":"read","arguments":"{}"},`+resultItem+`]`)
}

func requireInput(t *testing.T, offer offer, messages []session.Message, want string) {
	t.Helper()
	encoded, err := json.Marshal(responsesInput({Messages: messages}, offer.model, offer.lastOrigin(messages)))
	mustNot(t, err)
	mustEqual(t, string(encoded), want)
}

func TestResponsesRebuildsForeignMessages(t *testing.T) {
	offer := mustModel(t, open(t, answers{}, "a"), "gpt").offers[0]
	foreign := session.AssistantMessage{
		Model:        "other",
		ToolCalls:    {{ID: "toolu_1", Name: "read", Arguments: "{}"}},
		ProviderData: providerData{Origin: {Account: offer.account.id()}, OutputItems: {{Type: "reasoning"}}}.encode(),
	}
	file := session.Content{File: {MediaType: "application/pdf", Data: []byte("f")}}
	id := string(idForEveryModel("toolu_1"))
	requireInput(t, offer, {foreign, session.ToolResult{CallID: "toolu_1", Content: {file}}}, `[`+
		`{"type":"function_call","call_id":"`+id+`","name":"read","arguments":"{}"},`+
		`{"type":"function_call_output","call_id":"`+id+`","output":[{"type":"input_text","text":"[application/pdf file attached in the next user message]"}]},`+
		`{"role":"user","content":[{"type":"input_file","filename":"document.pdf","file_data":"data:application/pdf;base64,Zg=="}]}]`)
}

func TestEachStepKeepsThePrefixOfTheLast(t *testing.T) {
	for id, answer := range map[session.ModelID]string{"gpt": responsesToolCall, "glm": chatToolCall} {
		requireSamePrefix(t, id, answer)
	}
}

func requireSamePrefix(t *testing.T, id session.ModelID, answer string) {
	t.Helper()
	var seen recorder
	model := mustModel(t, open(t, answers{"a": seen.record(answer)}, "a"), id)
	request := ask(user("hi"))
	request.Context.Setup = {System: "be brief", Tools: {{Name: "read", Parameters: []byte(`{"type":"object"}`)}}}
	for range 5 {
		reply, err := model.Reply(t.Context(), request)
		mustNot(t, err)
		result := session.ToolResult{CallID: reply.Message.ToolCalls[0].ID, Content: {{Text: "done"}}}
		request.Context.Messages = append(request.Context.Messages, reply.Message, result)
	}
	for i, body := range seen.bodies[1:] {
		before, _, _ := strings.Cut(seen.bodies[i], `],"tools"`)
		mustEqual(t, strings.HasPrefix(body, before), true)
	}
}

func TestResponsesRequestKeepsNothingOnTheServer(t *testing.T) {
	var seen recorder
	model := mustModel(t, open(t, answers{"a": seen.record(responsesToolCall)}, "a"), "gpt")
	model.choice.Effort = "high"
	_, err := model.Reply(t.Context(), ask(user("hi")))
	mustNot(t, err)
	mustEqual(t, seen.bodies[0], `{"model":"gpt","instructions":"","input":[{"role":"user","content":[{"type":"input_text","text":"hi"}]}],`+
		`"reasoning":{"effort":"high","summary":"auto"},"include":["reasoning.encrypted_content"],"prompt_cache_key":"s1","store":false,"stream":true}`)
}

func TestBrokenBytesDoNotSpoilProviderData(t *testing.T) {
	body := strings.Replace(responsesToolCall, `"text":"reading"`, "\"text\":\"\xff\"", 1)
	reply, err := mustModel(t, open(t, answers{"a": say(body)}, "a"), "gpt").Reply(t.Context(), ask(user("hi")))
	mustNot(t, err)
	if !reply.Message.ProviderData.IsValid() {
		t.Fatalf("%s", reply.Message.ProviderData)
	}
}

type sealBreaker struct {
	recorder
	isBroken bool
	sealed   []int
}

func (s *sealBreaker) answer(w http.ResponseWriter, r *http.Request) {
	s.record(responsesToolCall)(w, r)
	s.sealed = append(s.sealed, strings.Count(s.bodies[len(s.bodies)-1], "sealed"))
}

func (s *sealBreaker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !s.isBroken {
		s.answer(w, r)
		return
	}
	s.isBroken = false
	s.answer(httptest.NewRecorder(), r)
	refuse(400, "server_error", "Upstream request failed: [invalid_encrypted_content] could not be verified")(w, r)
}

func TestUnreadableReasoningIsLeftOutForGood(t *testing.T) {
	server := &sealBreaker{}
	model := mustModel(t, open(t, answers{"a": server.ServeHTTP}, "a"), "gpt")
	request := ask(user("hi"))
	for range 3 {
		reply, err := model.Reply(t.Context(), request)
		mustNot(t, err)
		request.Context.Messages = append(request.Context.Messages, reply.Message, session.ToolResult{CallID: "call_1"})
		server.isBroken = len(server.sealed) == 1
	}
	mustEqual(t, fmt.Sprint(server.sealed), "[0 1 0 1]")
}

func TestUnfinishedItemsAreNotSentBack(t *testing.T) {
	body := `data: {"type":"response.output_item.done","item":` + reasoningItem + "}\n\n" + responsesCutShort + "\n\n"
	reply, err := mustModel(t, open(t, answers{"a": say(body)}, "a"), "gpt").Reply(t.Context(), ask(user("hi")))
	mustNot(t, err)
	mustEqual(t, string(reply.Message.ProviderData), "")
}

func TestCutShortResponsesDoesNotRunPartialToolCalls(t *testing.T) {
	for _, reason := range []string{"max_output_tokens", "content_filter"} {
		body := `data: {"type":"response.output_text.delta","delta":"half"}

data: {"type":"response.output_item.done","item":` + callItem + `}

data: {"type":"response.incomplete","response":{"status":"incomplete","incomplete_details":{"reason":"` + reason + `"}}}

`
		reply, err := mustModel(t, open(t, answers{"a": say(body)}, "a"), "gpt").Reply(t.Context(), ask(user("hi")))
		mustNot(t, err)
		if !reply.CutShort || reply.Message.Text != "half" || reply.Message.ToolCalls != nil || len(reply.Message.ProviderData) != 0 {
			t.Fatalf("%s: %+v", reason, reply)
		}
	}
}

func TestResponsesOutputItemAddedSeparatesMessages(t *testing.T) {
	body := `data: {"type":"response.output_text.delta","delta":"one"}

data: {"type":"response.output_item.added","item":{"type":"message"}}

data: {"type":"response.output_text.delta","delta":"two"}

data: {"type":"response.completed","response":{"status":"completed"}}

`
	reply, err := mustModel(t, open(t, answers{"a": say(body)}, "a"), "gpt").Reply(t.Context(), ask(user("hi")))
	mustNot(t, err)
	mustEqual(t, reply.Message.Text, "one\n\ntwo")
}
