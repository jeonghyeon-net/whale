package openai_responses

import "encoding/json/v2"

func (r *eventReader) decode(data []byte) (Event, error) {
	name, err := r.takeName(data)
	if err != nil {
		return nil, err
	}
	switch string(name) {
	case "response.output_text.delta":
		return decodeAs[TextDelta](data)
	case "response.refusal.delta":
		return decodeAs[RefusalDelta](data)
	case "response.reasoning_summary_text.delta", "response.reasoning_text.delta":
		return decodeAs[ReasoningDelta](data)
	case "response.reasoning_summary_part.done":
		return ReasoningDelta{Text: "\n\n"}, nil
	case "response.output_item.done":
		return decodeAs[OutputItemDone](data)
	case "response.completed", "response.incomplete":
		r.finished = true
		return decodeAs[ResponseDone](data)
	case "response.failed", "error":
		return nil, decodeFailure(data)
	}
	return nil, nil
}

func (r *eventReader) takeName(data []byte) ([]byte, error) {
	name := r.name
	r.name = r.name[:0]
	if len(name) > 0 || string(data) == "[DONE]" {
		return name, nil
	}
	var payload struct {
		Type string `json:"type"`
	}
	err := json.Unmarshal(data, &payload)
	return []byte(payload.Type), err
}

func decodeAs[E Event](data []byte) (Event, error) {
	var event E
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, err
	}
	return event, nil
}
