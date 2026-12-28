package openai_chat_completions

import (
	"cmp"
	"encoding/json/v2"
	"io"
	"net/http"
	"strconv"
	"time"
)

const maxErrorBytes = 64 << 10

func readError(response *http.Response) *Error {
	defer response.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBytes))
	var payload struct {
		Error Error `json:"error"`
	}
	if json.Unmarshal(body, &payload, acceptSloppyJSON) != nil {
		payload.Error = {}
	}
	failure := payload.Error
	failure.StatusCode = response.StatusCode
	failure.RetryAfter = retryAfter(response.Header.Get("Retry-After"))
	failure.Message = cmp.Or(failure.Message, string(body), response.Status)
	failure.Kind = failure.classify()
	return &failure
}

func retryAfter(value string) time.Duration {
	if seconds, err := strconv.ParseFloat(value, 64); err == nil {
		return time.Duration(seconds * float64(time.Second))
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(0, time.Until(at))
	}
	return 0
}
