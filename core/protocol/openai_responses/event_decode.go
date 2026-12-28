package openai_responses

import "encoding/json/v2"

func decodeEvent(name, data []byte) (Event, *Error) {
	switch string(name) {
	case "response.output_text.delta":
		return decodeAs[TextDelta](data)
	case "response.refusal.delta":
		return decodeAs[RefusalDelta](data)
	case "response.reasoning_summary_text.delta", "response.reasoning_text.delta":
		return decodeAs[ReasoningDelta](data)
	case "response.reasoning_summary_part.done":
		return ReasoningDelta{Text: "\n\n"}, nil
	case "response.output_item.added":
		return decodeAs[OutputItemAdded](data)
	case "response.function_call_arguments.delta":
		return decodeAs[ArgumentsDelta](data)
	case "response.output_item.done":
		return decodeAs[OutputItemDone](data)
	case "response.completed", "response.incomplete":
		return decodeAs[ResponseDone](data)
	case "response.failed", "error":
		return nil, decodeFailure(data)
	}
	return nil, nil
}

func typeInData(data []byte) ([]byte, *Error) {
	var payload struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &payload, acceptSloppyJSON); err != nil {
		return nil, newError(ErrorKindServer, err)
	}
	return []byte(payload.Type), nil
}

func decodeAs[E Event](data []byte) (Event, *Error) {
	var event E
	if err := json.Unmarshal(data, &event, acceptSloppyJSON); err != nil {
		return nil, newError(ErrorKindServer, err)
	}
	return event, nil
}
