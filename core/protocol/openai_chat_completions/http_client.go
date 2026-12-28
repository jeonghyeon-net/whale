package openai_chat_completions

import (
	"math"
	"net/http"
	"time"
)

var defaultHTTPClient = &http.Client{Transport: transportForManyStreams()}

func transportForManyStreams() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = 0
	transport.MaxIdleConnsPerHost = math.MaxInt
	transport.HTTP2 = &http.HTTP2Config{SendPingTimeout: 15 * time.Second, PingTimeout: 15 * time.Second}
	return transport
}
