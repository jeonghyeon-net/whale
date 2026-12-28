package openai_responses

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
)

type CallID string

type EncodedJSON string

type FunctionCall struct {
	CallID    CallID      `json:"call_id,omitzero"`
	Name      ToolName    `json:"name,omitzero"`
	Arguments EncodedJSON `json:"arguments,omitzero"`
}

func (j *EncodedJSON) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	var text string
	err := json.UnmarshalDecode(decoder, &text)
	*j = EncodedJSON(cmp.Or(text, "{}"))
	return err
}
