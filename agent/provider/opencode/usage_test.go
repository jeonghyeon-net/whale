package opencode

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func TestOneBrokenAccountDoesNotHideTheOthers(t *testing.T) {
	works := say(`{"usage":{
		"rolling":{"status":"ok","percent":30,"resetsAt":"2026-11-21T15:00:00.000Z"},
		"weekly":{"status":"rate-limited","percent":100,"resetsAt":"2026-11-23T00:00:00.000Z"},
		"monthly":{"status":"ok","percent":50,"resetsAt":"2026-12-01T00:00:00.000Z"}}}`)
	provider := open(t, answers{
		"works usage":   works,
		"revoked usage": refuse(401, "AuthError", "Unauthorized"),
		"lapsed usage":  refuse(403, "EntitlementError", "OpenCode Go subscription required."),
		"html usage":    say("<html>"),
		"nothing usage": say(`{"usage":{}}`),
	}, "revoked", "lapsed", "html", "nothing", "prepaid", "works")
	provider.accounts[4].Plan = planBalance

	usages := provider.Usage(t.Context())
	for i, want := range []string{"401", "subscription required", "invalid character", "lacks", "Billing"} {
		requireUsageProblem(t, usages[i], want)
	}
	last := usages[5]
	mustNot(t, last.Problem)
	mustEqual(t, last.Account, "works")
	want := loop.UsageWindow{Name: "weekly", UsedPercent: 100, ResetsAt: time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)}
	mustEqual(t, last.Windows[1], want)
}

func requireUsageProblem(t *testing.T, usage loop.AccountUsage, want string) {
	t.Helper()
	if usage.Problem == nil || !strings.Contains(usage.Problem.Error(), want) {
		t.Errorf("%s: got %v, want %s", usage.Account, usage.Problem, want)
	}
}

func TestGoAccountRestsUntilItsLimitResets(t *testing.T) {
	inTwoHours := time.Now().Add(2 * time.Hour)
	usage := fmt.Sprintf(`{"usage":{"rolling":{"status":"rate-limited","percent":100,"resetsAt":%q},
		"weekly":{"status":"ok","percent":1,"resetsAt":"2100-01-01T00:00:00Z"},
		"monthly":{"status":"ok","percent":1,"resetsAt":"2100-01-01T00:00:00Z"}}}`, inTwoHours.Format(time.RFC3339Nano))
	limited := refuse(429, "GoUsageLimitError", "Go usage limit exceeded")
	provider := open(t, answers{"a": limited, "a usage": say(usage), "b": say(chatText("b"))}, "a", "b")
	requireText(t, mustModel(t, provider, "glm"), "b")
	if missed := provider.rotation.accounts[0].blockedUntil.Sub(inTwoHours).Abs(); missed > time.Minute {
		t.Fatal(missed)
	}
}

func TestSilentServerIsGivenUp(t *testing.T) {
	provider := open(t, answers{"a usage": hang}, "a")
	provider.maxSilence = 20 * time.Millisecond
	requireUsageProblem(t, provider.Usage(t.Context())[0], "no data received for 20ms")
}

func hang(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, `{"usage":`)
	w.(http.Flusher).Flush()
	<-r.Context().Done()
}

func TestWaitGuessGrowsOnlyAfterItWasWrong(t *testing.T) {
	synctest.Test(t, guessRepeatedly)
}

func guessRepeatedly(t *testing.T) {
	rotation := newRotation(1)
	for _, want := range []time.Duration{time.Second, 2 * time.Second, 4 * time.Second} {
		rotation.block(0, 0)
		rotation.block(0, 0)
		mustEqual(t, rotation.accounts[0].remaining(time.Now()), want)
		time.Sleep(want)
	}
	rotation.clear(0)
	rotation.block(0, 0)
	mustEqual(t, rotation.accounts[0].remaining(time.Now()), time.Second)
}
