package openai_responses

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"
)

func TestRequestMatchesWireFormat(t *testing.T) {
	input := []InputItem{
		UserMessage{Content: {TextContent{Text: "u"}}},
		OutputItem{Type: OutputItemFunctionCall, FunctionCall: {CallID: "a", Name: "bash", Arguments: "{}"}},
		FunctionCallOutput{CallID: "a", Output: {TextContent{Text: "o"}}},
	}
	tools := []Tool{{Name: "bash", Parameters: JSONSchema(`{}`)}}
	want := `{"model":"m","instructions":"","input":[` +
		`{"role":"user","content":[{"type":"input_text","text":"u"}]},` +
		`{"type":"function_call","call_id":"a","name":"bash","arguments":"{}"},` +
		`{"type":"function_call_output","call_id":"a","output":[{"type":"input_text","text":"o"}]}` +
		`],"tools":[{"type":"function","name":"bash","description":"","parameters":{},"strict":false}],` +
		`"store":false,"stream":true}`

	got, err := json.Marshal(Request{Model: "m", Input: input, Tools: tools})
	if err != nil || string(got) != want {
		t.Fatalf("%v\n got %s\nwant %s", err, got, want)
	}
}

func TestRequestCarriesProviderSpecificFields(t *testing.T) {
	data, err := json.Marshal(Request{OtherFields: jsontext.Value(`{"thinking":{"type":"enabled"}}`)})
	if err != nil || !bytes.Contains(data, []byte(`"thinking":{"type":"enabled"}`)) {
		t.Fatalf("%v %s", err, data)
	}
}
