package loop

import (
	"slices"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestRepeatedCallsAreWarnedAbout(t *testing.T) {
	if warned := warnedAt("bash"); !slices.Equal(warned, []int{3, 5, 8}) {
		t.Errorf("warned at %v", warned)
	}
	if warned := warnedAt("job_output"); warned != nil {
		t.Errorf("waiting was warned about at %v", warned)
	}
}

func warnedAt(name session.ToolName) []int {
	var seen repeats
	var warnings []string
	for time := range 10 {
		id := session.ToolCallID(rune('a' + time))
		warnings = append(warnings, seen.count({ID: id, Name: name, Arguments: `{"command":"ls"}`}))
	}
	return positions(warnings)
}

func positions(warnings []string) []int {
	var found []int
	for next := slices.IndexFunc(warnings, isWarning); next >= 0; next = slices.IndexFunc(warnings, isWarning) {
		found = append(found, next+1)
		warnings[next] = ""
	}
	return found
}

func isWarning(text string) bool { return text != "" }
