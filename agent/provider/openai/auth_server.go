package openai

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

const (
	defaultAuthURL = "https://auth.openai.com"
	planResource   = "https://api.openai.com/v1"
)

type authServer struct {
	url        string
	maxSilence time.Duration
}

type tokenAnswer struct {
	AccessToken       bearerToken  `json:"access_token"`
	RefreshToken      refreshToken `json:"refresh_token"`
	IDToken           idToken      `json:"id_token"`
	ExpiresIn         seconds      `json:"expires_in"`
	EarliestRefreshAt moment       `json:"earliest_refresh_at"`
	Scope             string       `json:"scope"`
}

func (s authServer) refresh(old chatGPT) (tokenAnswer, *openai_responses.Error) {
	tokens, failure := s.requestTokens(context.Background(), {
		"grant_type":    {"refresh_token"},
		"client_id":     {string(old.ClientID)},
		"refresh_token": {string(old.RefreshToken)},
	})
	if failure == nil {
		return tokens, nil
	}
	switch failure.Kind {
	case openai_responses.ErrorKindInvalidRequest,
		openai_responses.ErrorKindAuthentication,
		openai_responses.ErrorKindPermission:
		return {}, signInAgain(failure.Message)
	}
	return {}, failure
}

func (s authServer) requestTokens(ctx context.Context, form url.Values) (tokenAnswer, *openai_responses.Error) {
	form.Set("resource", planResource)
	endpoint := s.url + "/api/accounts/oauth/token"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return {}, unusable(err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("User-Agent", userAgent)
	tokens, failure := fetch[tokenAnswer](request, s.maxSilence)
	if failure == nil && (tokens.AccessToken == "" || tokens.ExpiresIn <= 0) {
		return {}, {Kind: openai_responses.ErrorKindServer, Message: "the sign-in server sent no access token"}
	}
	return tokens, failure
}

func (c chatGPT) with(tokens tokenAnswer) chatGPT {
	now := time.Now().UTC().Truncate(time.Second)
	c.AccessToken = tokens.AccessToken
	c.RefreshAt = tokens.refreshTime(now)
	c.ExpiresAt = now.Add(tokens.ExpiresIn.duration())
	c.RefreshToken = cmp.Or(tokens.RefreshToken, c.RefreshToken)
	c.IDToken = cmp.Or(tokens.IDToken, c.IDToken)
	if tokens.Scope != "" {
		c.Scopes = strings.Fields(tokens.Scope)
	}
	return c
}
