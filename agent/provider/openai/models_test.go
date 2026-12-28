package openai

import (
	"fmt"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestModelsOfAllAccountsDespiteABrokenOne(t *testing.T) {
	fake := startFake(t)
	provider := fake.open(t, keyAccount("bad"), planAccount("plus", time.Hour), keyAccount("api"))
	models, err := provider.Models(t.Context())
	if err != nil || fmt.Sprint(models) != "[gpt-6 gpt-4o]" {
		t.Fatal(models, err)
	}
	_, err = fake.open(t, keyAccount("bad")).Models(t.Context())
	wantError(t, err, "invalid_api_key")
}

func TestModelLimitsFitEveryAccount(t *testing.T) {
	fake := startFake(t)
	wantLimits(t, fake.open(t, planAccount("plus", time.Hour)), "gpt-6", 628_000, 128_000)
	mixed := fake.open(t, planAccount("plus", time.Hour), keyAccount("api"))
	wantLimits(t, mixed, "gpt-6", 400_000, 128_000)
	wantLimits(t, mixed, "gpt-4o", 128_000, 16_384)
	_, err := mixed.Model(t.Context(), {ID: "gpt-1"})
	wantError(t, err, `no OpenAI account offers the model "gpt-1"`)
}

func wantLimits(t *testing.T, provider *Provider, id session.ModelID, contextTokens, outputTokens int) {
	t.Helper()
	model, err := provider.Model(t.Context(), {ID: id})
	mustNot(t, err)
	if model.ContextTokens() != contextTokens || model.OutputTokens() != outputTokens {
		t.Fatal(id, model.ContextTokens(), model.OutputTokens())
	}
}

func TestModelUsesOnlyAccountsThatOfferIt(t *testing.T) {
	fake := startFake(t)
	model, err := fake.open(t, planAccount("plus", time.Hour), keyAccount("api")).Model(t.Context(), {ID: "gpt-4o"})
	mustNot(t, err)
	fake.requests = nil
	mustReply(t, model.(*Model), ask(userSays("hi")))
	fake.wantTokens(t, "sk-api")
}

func TestUsageTellsWhatIsKnown(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	provider := startFake(t).open(t, keyAccount("bad"), planAccount("plus", time.Hour), keyAccount("api"))
	usage := provider.Usage(t.Context())
	wantError(t, usage[0].Problem, "invalid_api_key")
	wantError(t, usage[1].Problem, "https://chatgpt.com/settings/usage")
	wantError(t, usage[2].Problem, "https://platform.openai.com/usage")
	if usage[1].Account != "plus" {
		t.Fatal(usage[1].Account)
	}
}

func TestSettingsCanStateLimits(t *testing.T) {
	provider := startFake(t).open(t, keyAccount("a"))
	settings, err := provider.file.read()
	mustNot(t, err)
	settings.Models = {"gpt-6": {ContextTokens: 1_050_000}}
	mustNot(t, provider.file.write(settings))
	wantLimits(t, mustOpen(t, provider.file.path), "gpt-6", 1_050_000, 128_000)
}
