package openai

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

func blocksAccount(kind openai_responses.ErrorKind) bool {
	switch kind {
	case openai_responses.ErrorKindAuthentication,
		openai_responses.ErrorKindPermission,
		openai_responses.ErrorKindQuotaExhausted,
		openai_responses.ErrorKindRateLimited:
		return true
	}
	return false
}

func canceled(ctx context.Context) *openai_responses.Error {
	return {Kind: openai_responses.ErrorKindCanceled, Message: ctx.Err().Error(), Cause: ctx.Err()}
}

func unusable(cause error) *openai_responses.Error {
	return {Kind: openai_responses.ErrorKindAuthentication, Message: cause.Error(), Cause: cause}
}

func signInAgain(reason string) *openai_responses.Error {
	return {Kind: openai_responses.ErrorKindAuthentication, Message: "sign in to ChatGPT again: " + reason}
}
