package mcp

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

var (
	errSessionExpired = errors.New("MCP server session expired; this call was not run. A new call may succeed after the client reconnects. State the server kept for the expired session may be lost.")
	errUnauthorized   = errors.New(`the server asks for authorization (HTTP 401); whale has no OAuth sign-in, so set an "Authorization" header in the settings of this server`)
)

var sessionRejection = regexp.MustCompile(`(?i)session|not initialized`)

type statusError struct {
	code int
	body string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("HTTP %d %s: %s", e.code, http.StatusText(e.code), cmp.Or(e.body, "no explanation"))
}

func (e *endpoint) check(response *http.Response) error {
	if response.StatusCode < http.StatusMultipleChoices {
		return nil
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(response.Body, int64(maxMessageBytes())))
	if e.session != "" && rejectsSession(response.StatusCode, body) {
		e.end(errSessionExpired)
		return errSessionExpired
	}
	if response.StatusCode == http.StatusUnauthorized {
		return errUnauthorized
	}
	if answer, err := decodeMessage(body); err == nil && answer.Error != nil {
		return answer.Error
	}
	if strings.Contains(response.Header.Get("Content-Type"), "html") {
		body = nil
	}
	return &statusError{code: response.StatusCode, body: string(body)}
}

func rejectsSession(status int, body []byte) bool {
	return status == http.StatusNotFound || status == http.StatusBadRequest && sessionRejection.Match(body)
}
