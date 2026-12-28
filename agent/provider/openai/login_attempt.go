package openai

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"slices"
	"strings"
)

const (
	registration     clientID = "dynamic_agent_client"
	agentName                 = "whale"
	planScope                 = "chatgpt.tokens.use.direct"
	requestedScopes           = "openid profile email offline_access resource.invoke " + planScope
	challengeMethod           = "S256"
	missingPlanScope          = "ChatGPT did not allow whale to use the plan; allow it, or remove the account from the settings file and sign in again"
)

type loginAttempt struct {
	host     hostID
	known    chatGPT
	state    string
	nonce    string
	verifier string
}

func newLoginAttempt(host hostID, known chatGPT) loginAttempt {
	return {host: host, known: known, state: rand.Text(), nonce: rand.Text(), verifier: rand.Text() + rand.Text()}
}

type errCodeRejected struct{ issued clientID }

func (errCodeRejected) Error() string {
	return "ChatGPT let you in but refused to hand over the sign-in (invalid_grant). Other apps can only use a Plus or Pro plan; check that this account has one, then try again"
}

func (l loginAttempt) run(ctx context.Context, auth authServer, show func(address string), pasted <-chan string) (chatGPT, error) {
	server, err := startCallbackServer(l.state)
	if err != nil {
		return {}, err
	}
	defer server.stop()
	show(l.address(auth, server.redirectURL))
	answer, err := l.wait(ctx, server.callbacks, pasted)
	if err != nil {
		return {}, err
	}
	return l.finish(ctx, auth, server.redirectURL, answer)
}

func (l loginAttempt) address(server authServer, redirectURL string) string {
	challenge := sha256.Sum256([]byte(l.verifier))
	query := url.Values{
		"ext_agent_host_id":     {string(l.host)},
		"response_type":         {"code"},
		"redirect_uri":          {redirectURL},
		"scope":                 {requestedScopes},
		"resource":              {planResource},
		"state":                 {l.state},
		"nonce":                 {l.nonce},
		"code_challenge_method": {challengeMethod},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
	}
	l.identifyClient(query)
	return server.url + "/api/accounts/authorize?" + query.Encode()
}

func (l loginAttempt) identifyClient(query url.Values) {
	if l.known.ClientID == "" {
		query.Set("client_id", string(registration))
		query.Set("agent_name_hint", agentName)
		return
	}
	query.Set("client_id", string(l.known.ClientID))
	if l.known.IDToken != "" {
		query.Set("id_token_hint", string(l.known.IDToken))
	}
}

func (l loginAttempt) wait(ctx context.Context, callbacks <-chan callback, pasted <-chan string) (callback, error) {
	select {
	case answer := <-callbacks:
		return answer, answer.err
	case address := <-pasted:
		answer, err := readPastedCallback(address, l.state)
		return answer, cmp.Or(err, answer.err)
	case <-ctx.Done():
		return {}, ctx.Err()
	}
}

func (l loginAttempt) finish(ctx context.Context, server authServer, redirectURL string, answer callback) (chatGPT, error) {
	client, err := l.issuedClient(answer)
	if err != nil {
		return {}, err
	}
	tokens, failure := server.requestTokens(ctx, {
		"grant_type":    {"authorization_code"},
		"client_id":     {string(client)},
		"code":          {answer.code},
		"code_verifier": {l.verifier},
		"redirect_uri":  {redirectURL},
	})
	if failure != nil && strings.Contains(failure.Message, "invalid_grant") {
		return {}, errCodeRejected{client}
	}
	if failure != nil {
		return {}, failure
	}
	return l.accept(server, chatGPT{ClientID: client}.with(tokens))
}

func (l loginAttempt) issuedClient(answer callback) (clientID, error) {
	known := l.known.ClientID
	switch {
	case known == "" && (answer.clientID == "" || answer.clientID == registration):
		return "", errors.New("ChatGPT sent no client id for the new sign-in; try again")
	case known == "":
		return answer.clientID, nil
	case answer.clientID != "" && answer.clientID != known:
		return "", errors.New("ChatGPT answered for another registration; use another account name for it")
	}
	return known, nil
}

func (l loginAttempt) accept(server authServer, signedIn chatGPT) (chatGPT, error) {
	owner, err := signedIn.IDToken.identity()
	if err == nil {
		err = owner.check(server.url, signedIn.ClientID, l.nonce)
	}
	switch {
	case err != nil:
		return {}, err
	case l.known.Subject != "" && l.known.Subject != owner.Subject:
		return {}, errors.New("this is another ChatGPT account; use another account name for it")
	case !slices.Contains(signedIn.Scopes, planScope):
		return {}, errors.New(missingPlanScope)
	case signedIn.RefreshToken == "":
		return {}, errors.New("ChatGPT sent no refresh token; try again")
	}
	signedIn.Subject = owner.Subject
	signedIn.Email = owner.Email
	return signedIn, nil
}
