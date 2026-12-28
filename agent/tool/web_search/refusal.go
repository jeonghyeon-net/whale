package web_search

import (
	"errors"
	"net/http"
	"strconv"
	"time"
)

type refusal struct {
	reason string
	wait   time.Duration
}

func (r refusal) Error() string { return r.reason }

func waitOf(err error) time.Duration {
	refused, _ := errors.AsType[refusal](err)
	return refused.wait
}

func reasonAfter(err error) string {
	if refused, isRefusal := errors.AsType[refusal](err); isRefusal {
		return ": " + refused.reason
	}
	return ""
}

func retryAfter(header http.Header) time.Duration {
	value := header.Get("Retry-After")
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if moment, err := http.ParseTime(value); err == nil {
		return max(time.Until(moment), 0)
	}
	return 0
}
