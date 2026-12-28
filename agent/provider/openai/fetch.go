package openai

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"net/http"
	"strings"
	"time"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

const (
	userAgent       = "whale"
	maxProblemBytes = 64 << 10
)

var freshConnections = &http.Client{
	Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, DisableKeepAlives: true},
}

var acceptSloppyJSON = json.JoinOptions(jsontext.AllowInvalidUTF8(true), jsontext.AllowDuplicateNames(true))

func fetch[T modelList | tokenAnswer](request *http.Request, maxSilence time.Duration) (T, *responses.Error) {
	var answer T
	ctx, silence := limitSilence(request.Context(), maxSilence)
	defer silence.end()
	response, err := freshConnections.Do(request.WithContext(ctx))
	if err != nil {
		return answer, unreachable(request.Context(), ctx, err)
	}
	defer response.Body.Close()
	body := silence.watch(response.Body)
	if response.StatusCode != http.StatusOK {
		return answer, refusal(response, body)
	}
	if err := json.UnmarshalRead(body, &answer, acceptSloppyJSON); err != nil {
		return answer, unreachable(request.Context(), ctx, err)
	}
	return answer, nil
}

func unreachable(caller, limited context.Context, cause error) *responses.Error {
	if caller.Err() != nil {
		return canceled(caller)
	}
	cause = cmp.Or(context.Cause(limited), cause)
	return {Kind: responses.ErrorKindConnection, Message: cause.Error(), Cause: cause}
}

func refusal(response *http.Response, content io.Reader) *responses.Error {
	body, _ := io.ReadAll(io.LimitReader(content, maxProblemBytes))
	message := response.Status + ": " + strings.Join(strings.Fields(string(body)), " ")
	return {Kind: refusalKind(response.StatusCode), StatusCode: response.StatusCode, Message: message}
}

func refusalKind(status int) responses.ErrorKind {
	switch {
	case status == http.StatusUnauthorized:
		return responses.ErrorKindAuthentication
	case status == http.StatusForbidden:
		return responses.ErrorKindPermission
	case status == http.StatusTooManyRequests:
		return responses.ErrorKindRateLimited
	case status == http.StatusRequestTimeout || status >= http.StatusInternalServerError:
		return responses.ErrorKindServer
	}
	return responses.ErrorKindInvalidRequest
}
