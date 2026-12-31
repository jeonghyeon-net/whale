package openai_chat_completions

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

type blockedBody struct {
	closed chan struct{}
	once   sync.Once
}

func newBlockedBody() *blockedBody {
	return &blockedBody{closed: make(chan struct{})}
}

func (b *blockedBody) Read([]byte) (int, error) {
	<-b.closed
	return 0, io.EOF
}

func (b *blockedBody) Close() error {
	b.once.Do(func() { close(b.closed) })
	return nil
}

func TestDrainBodyIsBounded(t *testing.T) {
	start := time.Now()
	drainBody(newBlockedBody())
	if elapsed := time.Since(start); elapsed > drainGrace+time.Second {
		t.Fatalf("drain took %s", elapsed)
	}
}

func TestErrorResponseDrainsTheRestOfTheBody(t *testing.T) {
	body := `{"error":{"message":"slow"}}` + strings.Repeat(" ", 2<<20)
	reader := bytes.NewReader([]byte(body))
	failure := readError(&http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{},
		Body:       io.NopCloser(reader),
	})
	if failure.Kind != ErrorKindRateLimited || failure.Message != "slow" {
		t.Fatalf("%+v", failure)
	}
	if remaining := reader.Len(); remaining > maxDrainBytes+maxErrorBytes {
		t.Fatalf("%d bytes were left behind", remaining)
	}
}
