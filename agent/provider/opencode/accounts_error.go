package opencode

import (
	"cmp"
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

func (f accountFailure) willPass() bool {
	return f.cause.Retryable() || f.cause.RetryDelay() > 0
}

func (e accountsError) Error() string {
	var lines []string
	for _, failure := range e {
		lines = append(lines, string(failure.account)+": "+failure.cause.Error())
	}
	return strings.Join(lines, "\n")
}

func (e accountsError) Retryable() bool {
	return slices.ContainsFunc(e, accountFailure.willPass)
}

func (e accountsError) RetryDelay() time.Duration {
	isFinal := func(failure accountFailure) bool { return !failure.willPass() }
	passing := slices.DeleteFunc(slices.Clone(e), isFinal)
	if len(passing) == 0 {
		return 0
	}
	byDelay := func(a, b accountFailure) int { return cmp.Compare(a.cause.RetryDelay(), b.cause.RetryDelay()) }
	return slices.MinFunc(passing, byDelay).cause.RetryDelay()
}

func (accountsError) ContextTooLong() bool { return false }

func (e accountsError) Unwrap() []error {
	var causes []error
	for _, failure := range e {
		causes = append(causes, failure.cause)
	}
	return causes
}
