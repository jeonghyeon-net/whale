package openai

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type settings struct {
	HostID            hostID                          `json:"host_id,omitzero"`
	BaseURL           string                          `json:"base_url,omitzero"`
	AuthURL           string                          `json:"auth_url,omitzero"`
	MaxSilenceSeconds seconds                         `json:"max_silence_seconds,omitzero"`
	Models            map[session.ModelID]modelLimits `json:"models,omitempty"`
	Accounts          []accountSettings               `json:"accounts"`
}

type seconds float64

func (s seconds) duration() time.Duration { return time.Duration(float64(s) * float64(time.Second)) }

func (s seconds) validate() error {
	v := float64(s)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return errors.New("max_silence_seconds must be a finite number")
	}
	if v < 0 {
		return errors.New("max_silence_seconds must not be negative")
	}
	if v == 0 {
		return nil
	}
	if v > float64(math.MaxInt64)/float64(time.Second) || s.duration() <= 0 {
		return errors.New("max_silence_seconds is out of range")
	}
	return nil
}

type accountSettings struct {
	Name    loop.AccountName `json:"name"`
	APIKey  bearerToken      `json:"api_key,omitzero"`
	ChatGPT *chatGPT         `json:"chatgpt,omitzero"`
}

type chatGPT struct {
	ClientID     clientID     `json:"client_id"`
	Subject      subject      `json:"subject"`
	Email        string       `json:"email,omitzero"`
	IDToken      idToken      `json:"id_token,omitzero"`
	AccessToken  bearerToken  `json:"access_token,omitzero"`
	RefreshToken refreshToken `json:"refresh_token,omitzero"`
	RefreshAt    time.Time    `json:"refresh_at,omitzero"`
	ExpiresAt    time.Time    `json:"expires_at,omitzero"`
	Scopes       []string     `json:"scopes,omitempty"`
}

type (
	hostID       string
	clientID     string
	subject      string
	idToken      string
	bearerToken  string
	refreshToken string
)

func (s settings) validate() error {
	err := s.MaxSilenceSeconds.validate()
	for index, account := range s.Accounts {
		err = errors.Join(err, account.validate(s.Accounts[:index]))
	}
	return err
}

func (a accountSettings) validate(earlier []accountSettings) error {
	switch {
	case a.Name == "":
		return errors.New("every account needs a name")
	case (settings{Accounts: earlier}).index(a.Name) >= 0:
		return fmt.Errorf("two accounts are named %q; rename one", a.Name)
	case (a.APIKey == "") == (a.ChatGPT == nil):
		return fmt.Errorf("account %q needs either api_key or chatgpt", a.Name)
	}
	return nil
}

func (s settings) index(name loop.AccountName) int {
	return slices.IndexFunc(s.Accounts, func(account accountSettings) bool { return account.Name == name })
}

func (s settings) account(name loop.AccountName) (accountSettings, error) {
	index := s.index(name)
	if index < 0 {
		return {}, fmt.Errorf("account %q is not in the settings file", name)
	}
	return s.Accounts[index], nil
}

func (s *settings) put(account accountSettings) {
	index := s.index(account.Name)
	if index < 0 {
		s.Accounts = append(s.Accounts, account)
		return
	}
	s.Accounts[index] = account
}
