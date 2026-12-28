package mcp

import (
	"errors"
	"sync"
)

var errTooLarge = errors.New("the server sent a message larger than a sixteenth of the memory of this machine")

var maxMessageBytes = sync.OnceValue(func() int { return totalMemory() / 16 })
