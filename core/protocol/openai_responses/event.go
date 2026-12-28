package openai_responses

type Event interface{ isEvent() }

type TextDelta struct {
	Text string `json:"delta"`
}

type RefusalDelta struct {
	Text string `json:"delta"`
}

type ReasoningDelta struct {
	Text string `json:"delta"`
}

type OutputItemDone struct {
	Item OutputItem `json:"item"`
}

type ResponseDone struct {
	Response Response `json:"response"`
}

func (TextDelta) isEvent()      {}
func (RefusalDelta) isEvent()   {}
func (ReasoningDelta) isEvent() {}
func (OutputItemDone) isEvent() {}
func (ResponseDone) isEvent()   {}
