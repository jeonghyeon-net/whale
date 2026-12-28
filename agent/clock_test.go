package agent

import (
	"strings"
	"testing"
	"time"
)

func TestClockUsesConfiguredTimezone(t *testing.T) {
	location, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		t.Fatal(err)
	}
	clock := clock{location: location}
	reminder := clock.remind()
	if !strings.Contains(reminder, "+09:00") || !strings.Contains(reminder, "KST") {
		t.Fatalf("reminder did not use Seoul timezone: %q", reminder)
	}
}
