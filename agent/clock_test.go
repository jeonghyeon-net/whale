package agent

import (
	"strings"
	"testing"
	"time"
)

func TestClockUsesTheChosenTimezone(t *testing.T) {
	clock := clock{location: time.FixedZone("KST", 9*60*60)}
	if reminder := clock.remind(); !strings.Contains(reminder, "+09:00 (KST)") {
		t.Fatalf("got %q", reminder)
	}
}
