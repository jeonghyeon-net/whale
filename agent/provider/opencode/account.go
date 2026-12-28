package opencode

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type account struct {
	Name   loop.AccountName `json:"name"`
	APIKey apiKey           `json:"api_key,omitzero"`
	Plan   plan             `json:"plan,omitzero"`
	URL    string           `json:"url,omitzero"`
}

type (
	apiKey    string
	accountID string
)

type plan string

const (
	planGo      plan = "go"
	planBalance plan = "balance"
)

func (a account) check() error {
	if a.Name == "" {
		return errors.New(`an account has no "name"`)
	}
	if a.APIKey == "" {
		return fmt.Errorf(`account %q has no "api_key"`, a.Name)
	}
	if plan := a.service().plan; plan != planGo && plan != planBalance {
		return fmt.Errorf(`account %q has the "plan" %q: use %q or %q`, a.Name, plan, planGo, planBalance)
	}
	return nil
}

func (a account) checkNameIsNew(others []account) error {
	if slices.ContainsFunc(others, func(other account) bool { return other.Name == a.Name }) {
		return fmt.Errorf("two accounts are named %q: give each its own name", a.Name)
	}
	return nil
}

func (a account) id() accountID {
	sum := sha256.Sum256([]byte(a.service().url + " " + string(a.APIKey)))
	return accountID(hex.EncodeToString(sum[:8]))
}

func (a account) header() http.Header {
	header := anonymousHeader()
	header.Set("Authorization", "Bearer "+string(a.APIKey))
	return header
}

func (a account) sessionHeader(id loop.SessionID) http.Header {
	header := a.header()
	header.Set("X-Opencode-Session", string(id))
	return header
}

func anonymousHeader() http.Header {
	return {"User-Agent": {"whale"}}
}

type service struct {
	plan plan
	url  string
}

func (a account) service() service {
	plan := cmp.Or(a.Plan, planGo)
	url := "https://opencode.ai/inference/go"
	if plan == planBalance {
		url = "https://opencode.ai/inference"
	}
	return {plan: plan, url: strings.TrimRight(cmp.Or(a.URL, url), "/")}
}
