package openai

import (
	"cmp"
	"errors"
	"net/url"
	"strings"
)

var errOtherAttempt = errors.New("this address belongs to another sign-in attempt; use the newest link")

type callback struct {
	code     string
	clientID clientID
	err      error
}

func readCallback(query url.Values, state string) (callback, error) {
	if query.Get("state") != state {
		return {}, errOtherAttempt
	}
	answer := callback{code: query.Get("code"), clientID: clientID(query.Get("client_id"))}
	if answer.code == "" {
		reason := cmp.Or(query.Get("error_description"), query.Get("error"), "no code was sent")
		answer.err = errors.New("ChatGPT did not allow the sign-in: " + reason)
	}
	return answer, nil
}

func readPastedCallback(address, state string) (callback, error) {
	parsed, err := url.Parse(strings.TrimSpace(address))
	if err != nil {
		return {}, errors.New("paste the whole address the browser ended at")
	}
	return readCallback(parsed.Query(), state)
}
