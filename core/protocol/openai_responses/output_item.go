package openai_responses

import "encoding/json/jsontext"

type EncodedJSON string

type OutputItem struct {
	Type        OutputItemType            `json:"type"`
	CallID      string                    `json:"call_id,omitzero"`
	Name        string                    `json:"name,omitzero"`
	Arguments   EncodedJSON               `json:"arguments,omitzero"`
	OtherFields map[string]jsontext.Value `json:",embed"`
}

type OutputItemType string

const (
	OutputItemMessage      OutputItemType = "message"
	OutputItemReasoning    OutputItemType = "reasoning"
	OutputItemFunctionCall OutputItemType = "function_call"
)
