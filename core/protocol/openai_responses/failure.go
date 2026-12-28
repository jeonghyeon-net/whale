package openai_responses

import (
	"cmp"
	"encoding/json/v2"
)

type failurePayload struct {
	Error
	Nested   Error          `json:"error"`
	Response failedResponse `json:"response"`
}

type failedResponse struct {
	Error Error `json:"error"`
}

func decodeFailure(data []byte) *Error {
	var payload failurePayload
	if err := json.Unmarshal(data, &payload, acceptSloppyJSON); err != nil {
		return newError(ErrorKindServer, err)
	}
	failure := cmp.Or(payload.Response.Error, payload.Nested, payload.Error)
	failure.Message = cmp.Or(failure.Message, string(data))
	failure.Kind = failure.classify()
	return &failure
}
