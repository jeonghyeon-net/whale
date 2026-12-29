package main

import (
	"strings"
	"testing"
)

func TestKoreanMascotEmojiIsOnlyForTerminalRendering(t *testing.T) {
	speak(t, "ko")
	want(t, korean.mascot, "고래")
	want(t, strings.Contains(korean.active, whaleMark), false)
	want(t, strings.Contains(korean.finish, whaleMark), false)
	want(t, strings.Contains(korean.feedInterrupted, whaleMark), false)
	want(t, markMascot("고래가 일하는 중"), "🐳 고래가 일하는 중")
	want(t, markMascot("🐳 고래가 일하는 중"), "🐳 고래가 일하는 중")
	want(t, mascotLabel(), "🐳 고래")
	want(t, strings.Contains(card(40, nil, "")[0], "🐳 고래"), true)

	speak(t, "en")
	want(t, markMascot("Whale-chan is working"), "Whale-chan is working")
	want(t, mascotLabel(), "Whale-chan")
}
