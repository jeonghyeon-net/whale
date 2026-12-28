package openai

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"slices"
	"strings"
	"time"
)

type identity struct {
	Issuer   string   `json:"iss"`
	Audience audience `json:"aud"`
	Expiry   float64  `json:"exp"`
	Nonce    string   `json:"nonce"`
	Subject  subject  `json:"sub"`
	Email    string   `json:"email"`
}

type audience []clientID

func (a *audience) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	if decoder.PeekKind() == '[' {
		return json.UnmarshalDecode(decoder, (*[]clientID)(a))
	}
	*a = make(audience, 1)
	return json.UnmarshalDecode(decoder, &(*a)[0])
}

func (t idToken) identity() (identity, error) {
	parts := strings.Split(string(t), ".")
	if len(parts) != 3 {
		return {}, errors.New("the ID token is not a JWT")
	}
	claims, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return {}, err
	}
	var found identity
	return found, json.Unmarshal(claims, &found, acceptSloppyJSON)
}

func (i identity) check(issuer string, client clientID, nonce string) error {
	switch {
	case i.Issuer != issuer:
		return errors.New("the ID token is from another issuer")
	case !slices.Contains(i.Audience, client):
		return errors.New("the ID token is for another client")
	case i.Nonce != nonce:
		return errors.New("the ID token is from another sign-in")
	case float64(time.Now().Unix()) >= i.Expiry:
		return errors.New("the ID token has expired; check the clock of this machine")
	case i.Subject == "":
		return errors.New("the ID token names no account")
	}
	return nil
}
