package opencode

import (
	"fmt"
	"strings"
	"testing"
)

func TestModelsListsOnlyWhatThePlanCanUse(t *testing.T) {
	provider := open(t, answers{}, "a")
	requireModels(t, provider, "[claude free glm gpt]")
	provider.accounts[0].Plan = planBalance
	requireModels(t, provider, "[claude glm gpt]")
}

func requireModels(t *testing.T, provider *Provider, want string) {
	t.Helper()
	models, err := provider.Models(t.Context())
	mustNot(t, err)
	mustEqual(t, fmt.Sprint(models), want)
}

func TestUnknownModelIsRefused(t *testing.T) {
	_, err := open(t, answers{}, "a").Model(t.Context(), {ID: "talk"})
	if err == nil || !strings.Contains(err.Error(), `"talk"`) {
		t.Fatal(err)
	}
}

func TestLimitsAlwaysLeaveRoomForInput(t *testing.T) {
	cases := map[tokenLimit]tokenLimit{
		{Context: 1_050_000, Input: 922_000, Output: 128_000}: {Context: 1_050_000, Input: 922_000, Output: 128_000},
		{Context: 400_000, Input: 272_000, Output: 128_000}:   {Context: 372_000, Input: 272_000, Output: 100_000},
		{Context: 1_048_576, Output: 1_048_576}:               {Context: 1_048_576, Input: 1_048_576, Output: 262_144},
		{Context: 1_000_000, Output: 131_072}:                 {Context: 1_000_000, Input: 1_000_000, Output: 131_072},
	}
	for given, want := range cases {
		mustEqual(t, given.withRoomForInput(), want)
	}
}

func TestBrokenCatalogIsAnError(t *testing.T) {
	provider := open(t, answers{}, "a")
	provider.accounts[0].URL += "/missing"
	if _, err := provider.Models(t.Context()); err == nil {
		t.Fatal("want an error")
	}
}

func TestModelUsesOnlyAccountsThatOfferIt(t *testing.T) {
	provider := open(t, answers{"b": say(chatText("b"))}, "a", "b")
	provider.accounts[0].Plan = planBalance
	reply, err := mustModel(t, provider, "free").Reply(t.Context(), ask(user("hi")))
	mustNot(t, err)
	mustEqual(t, reply.Message.Text, "b")
}

func TestTranslatedMessagesModelsGetMaxTokens(t *testing.T) {
	var seen recorder
	provider := open(t, answers{"a": seen.record(chatText("ok"))}, "a")
	_, err := mustModel(t, provider, "claude").Reply(t.Context(), ask(user("hi")))
	mustNot(t, err)
	if !strings.Contains(seen.bodies[0], `"max_completion_tokens":100`) {
		t.Fatal(seen.bodies[0])
	}
	mustEqual(t, seen.header.Get("x-opencode-session"), "s1")
	mustEqual(t, seen.header.Get("User-Agent"), "whale")
}
