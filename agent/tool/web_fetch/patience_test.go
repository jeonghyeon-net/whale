package web_fetch

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type slowServer struct {
	pieces []string
	pause  time.Duration
	ctx    <-chan struct{}
}

func (s slowServer) RoundTrip(request *http.Request) (*http.Response, error) {
	s.ctx = request.Context().Done()
	return {StatusCode: 200, Body: io.NopCloser(&s), Request: request, ContentLength: -1}, nil
}

func (s *slowServer) Read(space []byte) (int, error) {
	if len(s.pieces) == 0 {
		<-s.ctx
		return 0, io.ErrClosedPipe
	}
	time.Sleep(s.pause)
	length := copy(space, s.pieces[0])
	s.pieces = s.pieces[1:]
	return length, nil
}

func useServer(t *testing.T, server http.RoundTripper) {
	previous := http.DefaultClient.Transport
	http.DefaultClient.Transport = server
	t.Cleanup(func() { http.DefaultClient.Transport = previous })
}

func TestFetchWaitsWhileDataArrives(t *testing.T) {
	useServer(t, slowServer{pieces: strings.Split(strings.Repeat("word ", 20), ""), pause: 20 * time.Second})
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()
		got := mustRun(t, "http://slow.test")
		wantContains(t, got, "word word \n\n(The answer is incomplete: the server sent nothing for 30s.)")
		wantText(t, time.Since(started).String(), "33m50s")
	})
}

func TestFetchGivesUpOnSilentServer(t *testing.T) {
	useServer(t, slowServer{})
	synctest.Test(t, func(t *testing.T) {
		wantContains(t, mustFail(t, "http://slow.test"), "the server sent nothing for 30s")
	})
}
