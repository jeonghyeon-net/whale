package ollama

import (
	"net/http"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	protocol "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
)

const (
	cloudURL = "https://ollama.com"
	localURL = "http://localhost:11434"
)

type account struct {
	Name              loop.AccountName `json:"name"`
	APIKey            apiKey           `json:"api_key"`
	URL               string           `json:"url"`
	MaxSilenceSeconds int              `json:"max_silence_seconds"`
}

type apiKey string

func (a account) header() http.Header {
	header := http.Header{"User-Agent": {"whale"}}
	if a.APIKey != "" {
		header.Set("Authorization", "Bearer "+string(a.APIKey))
	}
	return header
}

func (a account) chatEndpoint() protocol.Endpoint {
	return {URL: a.URL + "/v1/chat/completions", Header: a.header(), MaxSilence: time.Duration(a.MaxSilenceSeconds) * time.Second}
}
