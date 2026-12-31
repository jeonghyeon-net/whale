package mcp

import (
	"errors"
	"sync"
)

const (
	maxMessageBytesCap = 64 << 20
	maxErrorBodyBytes  = 64 << 10
)

var errTooLarge = errors.New("the server sent a message larger than the allowed size limit")

var maxMessageBytes = sync.OnceValue(func() int {
	size := totalMemory() / 16
	if size <= 0 {
		return maxMessageBytesCap
	}
	return min(size, maxMessageBytesCap)
})
