package openai_chat_completions

type ErrorKind string

const (
	ErrorKindCanceled       ErrorKind = "canceled"
	ErrorKindAuthentication ErrorKind = "authentication"
	ErrorKindPermission     ErrorKind = "permission"
	ErrorKindQuotaExhausted ErrorKind = "quota_exhausted"
	ErrorKindRateLimited    ErrorKind = "rate_limited"
	ErrorKindContextTooLong ErrorKind = "context_too_long"
	ErrorKindNotFound       ErrorKind = "not_found"
	ErrorKindInvalidRequest ErrorKind = "invalid_request"
	ErrorKindServer         ErrorKind = "server"
	ErrorKindConnection     ErrorKind = "connection"
)

func (k ErrorKind) Retryable() bool {
	switch k {
	case ErrorKindRateLimited, ErrorKindServer, ErrorKindConnection:
		return true
	}
	return false
}
