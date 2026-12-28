package ollama

import (
	"reflect"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func TestModelLimits(t *testing.T) {
	model := openModel(t, nil, nil)
	if model.ContextTokens() != 40000 || model.OutputTokens() != 10000 || !model.seesImages {
		t.Fatalf("%+v", model)
	}
}

func TestModelWithoutContextLengthIsRefused(t *testing.T) {
	provider := openWithTwoAccounts(t, answers{"Bearer 1 /api/show": respond(200, `{"model_info":{}}`)})
	if _, err := provider.Model(t.Context(), {ID: "deep"}); err == nil {
		t.Fatal("a model without a context length was accepted")
	}
}

func TestModelsAsksTheNextAccount(t *testing.T) {
	provider := openWithTwoAccounts(t, answers{
		"Bearer 1 /v1/models": respond(401, `{"error":{"message":"Unauthorized"}}`),
		"Bearer 2 /v1/models": respond(200, `{"data":[{"id":"a"},{"id":"b:cloud"}]}`),
	})
	models, err := provider.Models(t.Context())
	if err != nil || len(models) != 2 || models[1] != "b:cloud" {
		t.Fatal(models, err)
	}
}

func TestUsageOfNewAndOldPlans(t *testing.T) {
	provider := openWithTwoAccounts(t, answers{
		"Bearer 1 /api/balance": respond(200, `{"included":{"balance_usd":45,"allowance_usd":60,"period":{"until":"2027-01-02T00:00:00Z"}},"purchased":{"balance_usd":5}}`),
		"Bearer 2 /api/balance": respond(200, `{"included":{"session":{"remaining_percent":90,"resets_at":"2027-01-02T00:00:00Z"},"weekly":{"remaining_percent":30,"resets_at":"2027-01-02T00:00:00Z"}}}`),
	})
	at := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	want := [][]loop.UsageWindow{
		{{Name: "included", UsedPercent: 25, RemainingUSD: 45, ResetsAt: at}, {Name: "purchased", RemainingUSD: 5}},
		{{Name: "session", UsedPercent: 10, ResetsAt: at}, {Name: "weekly", UsedPercent: 70, ResetsAt: at}},
	}
	for i, usage := range provider.Usage(t.Context()) {
		requireWindows(t, usage, want[i])
	}
}

func requireWindows(t *testing.T, usage loop.AccountUsage, want []loop.UsageWindow) {
	if usage.Problem != nil || !reflect.DeepEqual(usage.Windows, want) {
		t.Errorf("\n got %+v\nwant %+v", usage, want)
	}
}

func TestUsageKeepsProblemsApart(t *testing.T) {
	provider := openWithTwoAccounts(t, answers{
		"Bearer 1 /api/balance": respond(200, `<html>login</html>`),
		"Bearer 2 /api/balance": respond(429, `{"error":"too many requests"}`),
	})
	usages := provider.Usage(t.Context())
	requireMentions(t, usages[0].Problem, "/api/balance: unexpected answer")
	requireMentions(t, usages[1].Problem, `429 Too Many Requests: "too many requests"`)
}
