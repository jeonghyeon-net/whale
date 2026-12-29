package main

import (
	"errors"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func TestUsageIsOneReadableLine(t *testing.T) {
	resetsAt := time.Date(2026, 12, 28, 15, 4, 0, 0, time.Local)
	usage := loop.AccountUsage{
		Windows: {{Name: "weekly", UsedPercent: 41.6, ResetsAt: resetsAt}, {Name: "balance", RemainingUSD: 3.5}},
		Problem: errors.New("the key was refused"),
	}
	want := "weekly 42% used (resets 12-28 15:04), balance 0% used ($3.50 left), the key was refused"
	if got := describeUsage(usage); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
