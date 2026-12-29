package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLinesRotateThroughAll(t *testing.T) {
	lines := []string{"a", "b", "c", "d"}
	var seen []string
	for turn := range lines {
		seen = append(seen, rotating(lines, 42, time.Duration(turn)*time.Second, time.Second))
	}
	want(t, rotating(lines, 42, 4*time.Second, time.Second), seen[0])
	slices.Sort(seen)
	wantLines(t, seen, lines...)
	want(t, runningToolText(-time.Second), say.runningPhrases[0]+"… ")
	want(t, runningToolText(momentInterval), say.runningPhrases[1]+"… ")
}

func TestPlaceholderFollowsTheHourAndTheQueue(t *testing.T) {
	speak(t, "ko")
	want(t, slices.Contains(placeholdersAt(23), "아직 안 자고 계세요?"), true)
	want(t, slices.Contains(placeholdersAt(7), "좋은 아침이에요!"), true)
	waiting := chatIn(t)
	waiting.feed.waiting = []string{"queued"}
	want(t, waiting.placeholder(), say.placeholderQueued)
}

func TestTheEndOfATurnIsAnnounced(t *testing.T) {
	want(t, strings.HasPrefix(finishLine(12*time.Second), "✻ Whale-chan finished in 12s · "), true)
	want(t, strings.HasPrefix(endNotice(1500*time.Millisecond, nil), "Finished in 2s · "), true)
	want(t, strings.HasPrefix(endNotice(time.Millisecond, nil), "Finished · "), true)
}
