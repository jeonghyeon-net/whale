package openai_chat_completions

import (
	"io"
	"time"
)

const (
	maxDrainBytes = 1 << 20
	drainGrace    = 250 * time.Millisecond
)

// drainBody consumes a bounded amount of an unused response body so the
// underlying connection can be reused. A slow server is cut off instead of
// keeping the caller waiting forever.
func drainBody(body io.ReadCloser) {
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(body, maxDrainBytes))
		close(done)
	}()
	timer := time.NewTimer(drainGrace)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		body.Close()
		grace := time.NewTimer(drainGrace)
		defer grace.Stop()
		select {
		case <-done:
		case <-grace.C:
		}
	}
}
