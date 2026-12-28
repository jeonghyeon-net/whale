package opencode

import (
	"slices"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type AccountName string

type accountFailure struct {
	account AccountName
	cause   loop.Failure
}

type accountsError []accountFailure

func (e accountsError) Error() string {
	var lines []string
	for _, failure := range e {
		lines = append(lines, string(failure.account)+": "+failure.cause.Error())
	}
	return strings.Join(lines, "\n")
}

func (e accountsError) Retryable() bool {
	return slices.ContainsFunc(e, func(failure accountFailure) bool { return failure.cause.Retryable() })
}

func (e accountsError) RetryDelay() time.Duration {
	var delays []time.Duration
	for _, failure := range e {
		if failure.cause.Retryable() {
			delays = append(delays, failure.cause.RetryDelay())
		}
	}
	if len(delays) == 0 {
		return 0
	}
	return slices.Min(delays)
}

func (accountsError) ContextTooLong() bool { return false }

func (e accountsError) Unwrap() []error {
	var causes []error
	for _, failure := range e {
		causes = append(causes, failure.cause)
	}
	return causes
}
