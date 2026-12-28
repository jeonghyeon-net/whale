package main

import (
	"strings"
	"testing"
)

func TestDrawReplacesOnlyTheLivePart(t *testing.T) {
	var output strings.Builder
	screen := display{output: &output}
	screen.draw(nil, {lines: {"status", "❯ hi", "footer"}, row: 1, column: 4}, false)
	output.Reset()
	screen.draw([]string{"answer"}, {lines: {"❯ ", "footer"}, column: 2}, false)
	want(t, output.String(), "\x1b[?2026h\r\x1b[1A\x1b[Janswer\n❯ \nfooter\r\x1b[1A\x1b[2C\x1b[?2026l")
	output.Reset()
	screen.draw(nil, {lines: {"❯ ", "footer"}, column: 2}, false)
	want(t, output.String(), "")
	screen.draw([]string{"all"}, {lines: {"❯ "}, column: 2}, true)
	want(t, output.String(), "\x1b[?2026h"+clearEverything+"all\n❯ \r\x1b[2C\x1b[?2026l")
}

func TestTallViewKeepsTheInput(t *testing.T) {
	view := block{lines: {"1", "2", "3", "input", "footer"}, row: 3}
	view.keepLast(3)
	wantLines(t, view.lines, "3", "input", "footer")
	want(t, view.row, 1)
}

func TestWidths(t *testing.T) {
	want(t, textWidth(accent.paint("한a👍e\u0301")), 6)
	wantLines(t, wrap("한글a", 3), "한", "글a")
	wantLines(t, wrap("한", 1), "한")
	want(t, shorten("one\n  two three", 8), "one two…")
}

func TestWordsWrapWithTheirStyle(t *testing.T) {
	wantLines(t, wrapWords("one "+bold.paint("two three")+" four", 8), "one "+bold.paint("two "), bold.paint("three")+" ", "four")
	wantLines(t, wrapWords("ab cdefghij k", 4), "ab ", "cdef", "ghij", "k")
	wantLines(t, wrapWords("가나다라", 5), "가나", "다라")
	wantLines(t, wrapWords("a\n\nb", 5), "a", "", "b")
}
