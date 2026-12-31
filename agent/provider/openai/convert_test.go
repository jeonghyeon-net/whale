package openai

import (
	"strings"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const (
	userItem      = `{"role":"user","content":[{"type":"input_text","text":"hi"}]}`
	resultItem    = `{"type":"function_call_output","call_id":"call_1","output":[{"type":"input_text","text":"done"}]}`
	reasoningItem = `{"type":"reasoning","id":"rs_1","summary":[],"encrypted_content":"secret"}`
	callItem      = `{"type":"function_call","call_id":"call_1","name":"bash","arguments":"{\"command\":\"ls\"}","id":"fc_1","namespace":"functions","status":"completed"}`
	rebuiltCall   = `{"type":"function_call","call_id":"call_1","name":"bash","arguments":"{\"command\":\"ls\"}"}`
	unreadable    = `400 {"error":{"code":"invalid_encrypted_content","message":"could not be verified"}}`
)

var bashTool = session.ToolDefinition{Name: "bash", Description: "run", Parameters: []byte(`{"type":"object"}`)}

func TestPlanAndKeyRequestsDiffer(t *testing.T) {
	fake := startFake(t)
	request := ask(userSays("hi"))
	request.MaxTokens = 5
	request.Context.Setup = {System: "be brief", Tools: {bashTool}}
	const tool = `{"type":"function","name":"bash","description":"run","parameters":{"type":"object"},"strict":false}`

	mustReply(t, fake.openModel(t, planAccount("plus", time.Hour)), request)
	wantLines(t, []string{fake.lastBody()}, `{"model":"gpt-6","instructions":"be brief","input":[`+
		`{"type":"additional_tools","role":"developer","tools":[`+tool+`]},`+userItem+
		`],"prompt_cache_key":"s1","store":false,"stream":true}`)

	mustReply(t, fake.openModel(t, keyAccount("a")), request)
	wantLines(t, []string{fake.lastBody()}, `{"model":"gpt-6","instructions":"be brief","input":[`+userItem+
		`],"tools":[`+tool+`],"max_output_tokens":16,"prompt_cache_key":"s1","store":false,"stream":true}`)
}

func TestEffortAsksForReasoning(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, planAccount("plus", time.Hour))
	model.choice.Effort = "high"
	mustReply(t, model, ask(userSays("hi")))
	want := `"reasoning":{"effort":"high","summary":"auto"},"include":["reasoning.encrypted_content"]`
	if !strings.Contains(fake.lastBody(), want) {
		t.Fatal(fake.lastBody())
	}
}

func startToolCall(t *testing.T, fake *fakeOpenAI, model *Model, token bearerToken) loop.Request {
	t.Helper()
	fake.answers[token] = []string{callAnswer}
	reply := mustReply(t, model, ask(userSays("hi")))
	if calls := reply.Message.ToolCalls; len(calls) != 1 || calls[0].Name != "bash" || calls[0].ID != "call_1" {
		t.Fatalf("%+v", reply)
	}
	return ask(userSays("hi"), reply.Message, session.ToolResult{CallID: "call_1", Content: {{Text: "done"}}})
}

func TestReasoningGoesBackOnlyToItsAccountAndModel(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, keyAccount("a"), keyAccount("b"))
	request := startToolCall(t, fake, model, "sk-a")
	mustReply(t, model, request)
	wantLines(t, inputOf(t, fake.lastBody()), userItem, reasoningItem, callItem, resultItem)

	model.choice.ID = "other"
	mustReply(t, model, request)
	wantLines(t, inputOf(t, fake.lastBody()), userItem, rebuiltCall, resultItem)

	model.choice.ID = "gpt-6"
	fake.answers["sk-a"] = []string{limitFailure}
	mustReply(t, model, request)
	wantLines(t, inputOf(t, fake.lastBody()), userItem, rebuiltCall, resultItem)
}

func TestUnreadableReasoningIsDroppedForGood(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, keyAccount("a"))
	request := startToolCall(t, fake, model, "sk-a")
	fake.answers["sk-a"] = []string{unreadable, callAnswer, helloAnswer}
	reply := mustReply(t, model, request)
	wantLines(t, inputOf(t, fake.lastBody()), userItem, rebuiltCall, resultItem)

	next := append(request.Context.Messages, reply.Message, session.ToolResult{CallID: "call_1", Content: {{Text: "done"}}})
	mustReply(t, model, ask(next...))
	wantLines(t, inputOf(t, fake.lastBody()), userItem, rebuiltCall, resultItem, reasoningItem, callItem, resultItem)
	fake.wantTokens(t, "sk-a", "sk-a", "sk-a", "sk-a")
}

func TestMessagesOfOtherProvidersAreRebuilt(t *testing.T) {
	fake := startFake(t)
	foreign := session.AssistantMessage{
		Model:        "gpt-6",
		Text:         "look",
		ToolCalls:    {{ID: "functions.bash:0", Name: "bash", Arguments: "{}"}},
		ProviderData: []byte(`{"origin":7,"items":"nothing"}`),
	}
	result := session.ToolResult{CallID: "functions.bash:0"}
	mustReply(t, fake.openModel(t, keyAccount("a")), ask(foreign, result))
	const id = "renamed_8497fe9cce69aff0aa7025efd9339081"
	wantLines(t, inputOf(t, fake.lastBody()),
		`{"type":"message","role":"assistant","content":[{"type":"output_text","text":"look"}]}`,
		`{"type":"function_call","call_id":"`+id+`","name":"bash","arguments":"{}"}`,
		`{"type":"function_call_output","call_id":"`+id+`","output":[{"type":"input_text","text":"(empty)"}]}`)
}

func TestEmptyProviderDataItemsAreRebuilt(t *testing.T) {
	fake := startFake(t)
	message := session.AssistantMessage{
		Model:        "gpt-6",
		Text:         "look",
		ProviderData: providerData{Origin: keyAccount("a").origin()}.encode(),
	}
	mustReply(t, fake.openModel(t, keyAccount("a")), ask(message))
	wantLines(t, inputOf(t, fake.lastBody()),
		`{"type":"message","role":"assistant","content":[{"type":"output_text","text":"look"}]}`)
}

func TestFilesOfToolResults(t *testing.T) {
	fake := startFake(t)
	result := session.ToolResult{CallID: "c", Content: {
		{Text: "see", File: {MediaType: "image/png", Data: []byte("png")}},
		{File: {MediaType: "application/pdf", Data: []byte("pdf")}},
		{File: {MediaType: "video/mp4", Data: []byte("mp4")}},
		{File: {MediaType: "image/png"}},
	}}
	mustReply(t, fake.openModel(t, keyAccount("a")), ask(result))
	wantLines(t, inputOf(t, fake.lastBody()), `{"type":"function_call_output","call_id":"c","output":[`+
		`{"type":"input_text","text":"see"},{"type":"input_image","image_url":"data:image/png;base64,cG5n"},`+
		`{"type":"input_file","filename":"document.pdf","file_data":"data:application/pdf;base64,cGRm"},`+
		`{"type":"input_text","text":"(a video/mp4 file that this model cannot read)"},`+
		`{"type":"input_text","text":"(an empty image/png file)"}]}`)
}
