package main

import (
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

func TestZeroExitCodeIsNotAnError(t *testing.T) {
	for result, output := range map[string]string{
		"done\n[exit code: 0]": "done",
		"[exit code: 0]":       say.resultNoOutput,
	} {
		report := toolReport{mark: accent}
		report.describeOutput(result)
		want(t, report.mark, accent)
		want(t, report.painted, plain)
		wantLines(t, report.summary, output)
	}
}

func TestFailedCommandsAreMarked(t *testing.T) {
	report := toolReport{mark: green}
	report.describeOutput("ls: no\n[exit code: 2]")
	want(t, report.mark, red)
	wantLines(t, report.summary, "Error: Exit code 2", "ls: no")
}

func TestJobNoticesAreTranslated(t *testing.T) {
	speak(t, "ko")
	for text, wanted := range map[string]string{
		"killed, signal: killed":     "강제 종료됐어요: \"sleep 9\" (시그널: killed)",
		"killed, killed before exit": "강제 종료됐어요: \"sleep 9\" (스스로 끝나기 전에 멈췄어요)",
		"completed, exit code: 0; a process it left behind is still running, and its later output is not shown": "끝났어요: \"sleep 9\" (" + say.jobDetailLeftProcess + ")",
	} {
		_, line := shortNotice("background job bash-1 (bash: sleep 9) finished [status: " + text + "]. No new output.")
		want(t, line, "백그라운드 명령이 "+wanted)
	}
}
