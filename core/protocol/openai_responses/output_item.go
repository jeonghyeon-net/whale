package openai_responses

import "encoding/json/jsontext"

type OutputItem struct {
	Type OutputItemType `json:"type"`
	FunctionCall
	OtherFields jsontext.Value `json:",embed"`
}

type OutputItemType string

const (
	OutputItemMessage      OutputItemType = "message"
	OutputItemReasoning    OutputItemType = "reasoning"
	OutputItemFunctionCall OutputItemType = "function_call"
)
