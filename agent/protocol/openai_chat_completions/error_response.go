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
	drainBody(response.Body)
	failure := errorInBody(body)
	failure.StatusCode = response.StatusCode
	failure.RetryAfter = requestedWait(response.Header)
	failure.Message = cmp.Or(failure.Message, string(body), response.Status)
	failure.Kind = failure.classify()
	return &failure
}

func errorInBody(body []byte) Error {
	var detailed struct {
		Error Error `json:"error"`
	}
	if json.Unmarshal(body, &detailed, acceptSloppyJSON) == nil {
		return detailed.Error
	}
	var plain struct {
		Error string `json:"error"`
	}
	json.Unmarshal(body, &plain, acceptSloppyJSON)
	return {Message: plain.Error}
}

func errorInBrokenData(data []byte, cause error) *Error {
	failure := errorInBody(data)
	if failure.Message == "" {
		return newError(ErrorKindServer, cause)
	}
	failure.Kind = failure.classify()
	return &failure
}

func requestedWait(header http.Header) time.Duration {
	if milliseconds, err := strconv.ParseFloat(header.Get("Retry-After-Ms"), 64); err == nil {
		return time.Duration(milliseconds * float64(time.Millisecond))
	}
	return retryAfter(header.Get("Retry-After"))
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
