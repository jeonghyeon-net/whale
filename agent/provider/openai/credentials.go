package openai

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"net/http"
	"time"
)

type origin string

func (s accountSettings) token() bearerToken {
	if s.ChatGPT != nil {
		return s.ChatGPT.AccessToken
	}
	return s.APIKey
}

func (s accountSettings) isFresh() bool {
	return s.ChatGPT == nil || time.Now().Before(s.ChatGPT.RefreshAt)
}

func (s accountSettings) isUsable() bool {
	return s.ChatGPT == nil || time.Now().Before(s.ChatGPT.ExpiresAt)
}

func (s accountSettings) origin() origin {
	secret := string(s.APIKey)
	if s.ChatGPT != nil {
		secret = cmp.Or(string(s.ChatGPT.ClientID), string(s.Name))
	}
	hash := sha256.Sum256([]byte(secret))
	return origin(fmt.Sprintf("openai:%x", hash[:8]))
}

func (s accountSettings) header() http.Header {
	return {"Authorization": {"Bearer " + string(s.token())}, "User-Agent": {userAgent}}
}
