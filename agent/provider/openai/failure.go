package openai

import (
	"context"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

func isAccountProblem(kind responses.ErrorKind) bool {
	switch kind {
	case responses.ErrorKindAuthentication,
		responses.ErrorKindPermission,
		responses.ErrorKindQuotaExhausted,
		responses.ErrorKindRateLimited:
		return true
	}
	return false
}

func canceled(ctx context.Context) *responses.Error {
	return {Kind: responses.ErrorKindCanceled, Message: ctx.Err().Error(), Cause: ctx.Err()}
}

func unusable(cause error) *responses.Error {
	return {Kind: responses.ErrorKindAuthentication, Message: cause.Error(), Cause: cause}
}

func unavailable(cause error) *responses.Error {
	return {Kind: responses.ErrorKindConnection, Message: cause.Error(), Cause: cause}
}

func signInAgain(reason string) *responses.Error {
	return {Kind: responses.ErrorKindAuthentication, Message: "sign in to ChatGPT again: " + reason}
}
