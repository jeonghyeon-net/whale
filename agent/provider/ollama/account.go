package ollama

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

const (
	cloudURL = "https://ollama.com"
	localURL = "http://localhost:11434"
)

type account struct {
	Name   loop.AccountName `json:"name"`
	APIKey apiKey           `json:"api_key,omitzero"`
	URL    string           `json:"url,omitzero"`
}

type apiKey string

func (a account) address() string {
	if a.URL == "" && a.APIKey != "" {
		return cloudURL
	}
	return strings.TrimRight(a.URL, "/")
}

func (a account) check() error {
	if a.Name == "" {
		return errors.New(`an account has no "name"`)
	}
	if a.URL == "" {
		return fmt.Errorf(`account %q needs an "api_key", or "url": %q to use the local Ollama`, a.Name, localURL)
	}
	address, err := url.Parse(a.URL)
	if err != nil || address.Host == "" || (address.Scheme != "http" && address.Scheme != "https") {
		return fmt.Errorf(`the "url" of account %q must look like %q`, a.Name, localURL)
	}
	return nil
}

func (a account) checkNameIsNew(others []account) error {
	if slices.ContainsFunc(others, func(other account) bool { return other.Name == a.Name }) {
		return fmt.Errorf("two accounts are named %q: give each its own name", a.Name)
	}
	return nil
}

func (a account) header() http.Header {
	header := http.Header{"User-Agent": {"whale"}}
	if a.APIKey != "" {
		header.Set("Authorization", "Bearer "+string(a.APIKey))
	}
	return header
}
