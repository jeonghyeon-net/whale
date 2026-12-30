package main

import (
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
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

func TestAnswersKeepTheirOwnWords(t *testing.T) {
	speak(t, "ko")
	text := "범고래와 고래밥, `고래`\n| 고래 |\n|---|\n| 고래 |\n고래"
	shown := showAll(&feed{}, loop.TurnStarted{}, loop.Shown{Delta: {Text: text}})
	want(t, strings.Contains(shown, "범고래와 고래밥, 고래"), true)
	want(t, strings.Contains(shown, whaleMark), false)
}

func TestNoticeTitleCarriesTheMascotEmoji(t *testing.T) {
	speak(t, "ko")
	want(t, noticeSequence(ghostty, "완료"), "\x1b]777;notify;🐳 고래;완료\x07")
}
