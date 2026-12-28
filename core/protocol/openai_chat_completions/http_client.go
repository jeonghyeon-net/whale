package openai_chat_completions

import (
	"math"
	"net/http"
)

var defaultHTTPClient = &http.Client{Transport: transportReusingEveryConnection()}

func transportReusingEveryConnection() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = 0
	transport.MaxIdleConnsPerHost = math.MaxInt
	return transport
}
