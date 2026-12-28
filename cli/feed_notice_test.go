package main

import (
	"strings"
	"testing"
)

func TestNoticesAreShort(t *testing.T) {
	for text, wanted := range map[string]string{
		"Background subagent one finished and will do no further work unless you send it more.\nIts closing message:\nx": "Agent one finished",
		"Background subagent one failed before it finished.\nboom":                                                       "Agent one failed",
		"background job bash-1 (bash: sleep 3 (x)) finished [status: completed, exit code: 0]. No new output.":           `Background command "sleep 3 (x)" completed (exit code: 0)`,
		"<goal_round>\nObjective: x": "Objective: x",
	} {
		_, line := shortNotice(text)
		want(t, line, wanted)
	}
}

func TestFailedCommandsAreMarked(t *testing.T) {
	report := toolReport{mark: green}
	report.describeOutput("ls: no\n[exit code: 2]")
	want(t, report.mark, red)
	wantLines(t, report.summary, "Error: Exit code 2", "ls: no")
}

func TestKilledJobNoticeIsLocalized(t *testing.T) {
	preserveLocale(t)
	if err := configureLocale("ko", "UTC"); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{
		`background job bash-1 (bash: sleep 9) finished [status: killed, signal: killed]. No new output.`,
		`background job bash-2 (bash: sleep 9) finished [status: killed, killed before exit]. No new output.`,
	} {
		_, line := shortNotice(text)
		if !strings.Contains(line, "강제 종료됐어요") || strings.Contains(line, " killed ") {
			t.Fatalf("notice not localized: %q", line)
		}
	}
}
