package openai

import (
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type answer struct {
	screen    *screen
	text      strings.Builder
	reasoning strings.Builder
	items     []openai_responses.OutputItem
	response  openai_responses.Response
	failure   *openai_responses.Error
}

func (a *answer) add(event openai_responses.Event) {
	switch event := event.(type) {
	case openai_responses.TextDelta:
		a.addText(event.Text)
	case openai_responses.RefusalDelta:
		a.addText(event.Text)
	case openai_responses.ReasoningDelta:
		a.reasoning.WriteString(event.Text)
		a.screen.add({Reasoning: event.Text})
	case openai_responses.OutputItemAdded:
		a.separate(event.Item.Type)
	case openai_responses.OutputItemDone:
		a.items = append(a.items, event.Item)
	case openai_responses.ResponseDone:
		a.response = event.Response
	}
}

func (a *answer) addText(text string) {
	a.text.WriteString(text)
	a.screen.add({Text: text})
}

func (a *answer) separate(next openai_responses.OutputItemType) {
	if next == openai_responses.OutputItemMessage && a.text.Len() > 0 {
		a.addText("\n\n")
	}
}

func (a *answer) partial(model session.ModelID) session.AssistantMessage {
	return {Model: model, Text: a.text.String(), Reasoning: a.reasoning.String()}
}

func (a *answer) isComplete() bool {
	return a.response.Status != openai_responses.ResponseIncomplete
}

func (a *answer) isCutShort() bool {
	return a.response.IncompleteDetails.Reason == openai_responses.IncompleteMaxOutputTokens
}

func (a *answer) usage() loop.Usage {
	reported := a.response.Usage
	return {
		InputTokens:  reported.InputTokens,
		CachedTokens: reported.InputTokensDetails.CachedTokens,
		OutputTokens: reported.OutputTokens,
	}
}

func (a *answer) toolCalls() []session.ToolCall {
	var calls []session.ToolCall
	for _, item := range a.items {
		calls = append(calls, readCall(item)...)
	}
	return calls
}

func readCall(item openai_responses.OutputItem) []session.ToolCall {
	if item.Type != openai_responses.OutputItemFunctionCall {
		return nil
	}
	return {{
		ID:        session.ToolCallID(item.CallID),
		Name:      session.ToolName(item.Name),
		Arguments: session.EncodedJSON(item.Arguments),
	}}
}
