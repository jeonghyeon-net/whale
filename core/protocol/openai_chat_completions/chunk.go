package openai_chat_completions

import "slices"

type Chunk struct {
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type Choice struct {
	Delta        Delta        `json:"delta"`
	FinishReason FinishReason `json:"finish_reason"`
}

func (c Chunk) hasFinishReason() bool {
	return slices.ContainsFunc(c.Choices, func(choice Choice) bool { return choice.FinishReason != "" })
}

func (c Chunk) interruption() *Error {
	i := slices.IndexFunc(c.Choices, func(choice Choice) bool { return choice.FinishReason.isInterruption() })
	if i < 0 {
		return nil
	}
	return &Error{Message: "provider stopped with: " + string(c.Choices[i].FinishReason)}
}
