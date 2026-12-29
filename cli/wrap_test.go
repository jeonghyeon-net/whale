package main

import (
	"strings"
	"testing"
)

func BenchmarkWrap(b *testing.B) {
	text := strings.Repeat("A short line of text with \x1b[1m한글 and emoji 🐳\x1b[0m. ", 24)
	b.Run("Characters", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			wrap(text, 80)
		}
	})
	b.Run("Words", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			wrapWords(text, 80)
		}
	})
}

func wantFits(t *testing.T, columns int, lines ...string) {
	t.Helper()
	for _, line := range lines {
		want(t, textWidth(line) <= columns, true)
	}
}

func TestStylesSurviveCuttingAndWrapping(t *testing.T) {
	inColor(t)
	long := accent.paint(strings.Repeat("x", 55))
	want(t, cut(long, 20), string(accent)+strings.Repeat("x", 19)+"…"+resetStyle)
	want(t, cut("ab\ncd", 3), "ab…")
	wantFits(t, 20, wrap(long, 20)...)
	wantLines(t, wrap(bold.paint("aaaa bb"), 4), bold.paint("aaaa"), bold.paint(" bb"))
	wantFits(t, 24, working("Whale-chan is pretending not to be sleepy…", " (12s · esc to interrupt)", 24))
}

func TestEmojiStayWhole(t *testing.T) {
	family := "👨‍👩‍👧‍👦"
	for text, width := range map[string]int{"👍🏽": 2, family: 2, "1️⃣": 2, "🇰🇷": 2, "🇰🇷🇯🇵": 4, "a": 1, "é": 1, "🫩": 2, "🟰": 2, "☰": 2, "한": 2} {
		want(t, textWidth(text), width)
	}
	wantLines(t, wrap("👍🏽👍🏽", 2), "👍🏽", "👍🏽")
	wantLines(t, wrapWords(family+family+family, 4), family+family, family)
	want(t, cut("👍🏽👍🏽👍🏽", 5), "👍🏽👍🏽…")
}

func TestTablesFit(t *testing.T) {
	wide := []string{strings.Repeat("|a", 10) + "|", strings.Repeat("|-", 10) + "|", strings.Repeat("|1", 10) + "|"}
	wantFits(t, 40, readTable(wide).lines(40)...)
	wantFits(t, 10, readTable(wide).lines(10)...)
	rows := readTable([]string{"| a | b |", "|---|---|", "| - | - |"})
	want(t, len(rows), 2)
	wantLines(t, rows[1], "-", "-")
}
