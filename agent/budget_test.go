package agent

import (
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type sizedModel struct {
	fakeModel
	contextTokens int
	outputTokens  int
}

func (m sizedModel) ContextTokens() int { return m.contextTokens }
func (m sizedModel) OutputTokens() int  { return m.outputTokens }

func TestBudgetsStayWithinTheModel(t *testing.T) {
	for _, one := range []struct {
		options                     Options
		model                       sizedModel
		contextTokens, outputTokens int
	}{
		{model: {contextTokens: 1_048_576, outputTokens: 262_144}, contextTokens: DefaultContextTokens, outputTokens: DefaultOutputTokens},
		{model: {}, contextTokens: DefaultContextTokens, outputTokens: DefaultOutputTokens},
		{model: {contextTokens: 16_000, outputTokens: 4_000}, contextTokens: 16_000, outputTokens: 4_000},
		{model: {contextTokens: 16_000}, contextTokens: 16_000, outputTokens: 4_000},
		{options: {ContextTokens: 100_000, OutputTokens: 8192}, model: {contextTokens: 1_048_576}, contextTokens: 100_000, outputTokens: 8192},
	} {
		wantBudgets(t, one.options, one.model, one.contextTokens, one.outputTokens)
	}
}

func wantBudgets(t *testing.T, options Options, model sizedModel, wantedContext, wantedOutput int) {
	t.Helper()
	contextTokens, outputTokens := options.budgets(model)
	if contextTokens != wantedContext || outputTokens != wantedOutput {
		t.Errorf("%+v %+v got %d and %d", options, model, contextTokens, outputTokens)
	}
}

func TestRequestsCarryTheOutputBudget(t *testing.T) {
	asked := 0
	options, _ := testOptions(t, {{"", sayAbout(func(request loop.Request) string {
		asked = request.MaxTokens
		return "ok"
	})}})
	options.OutputTokens = 8192
	lead := mustStart(t, options)
	send(t, lead, "hello")
	if asked != 8192 {
		t.Fatalf("asked for %d tokens", asked)
	}
}
