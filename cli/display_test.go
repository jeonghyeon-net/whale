package main

import (
	"strings"
	"testing"
)

func TestDrawReplacesOnlyTheLivePart(t *testing.T) {
	var output strings.Builder
	screen := display{output: &output}
	screen.draw("", {lines: {"status", "› hi", "footer"}, row: 1, column: 4}, 80)
	output.Reset()
	screen.draw("answer\n", {lines: {"› ", "footer"}, column: 2}, 80)
	want(t, output.String(), "\x1b[?2026h\r\x1b[1A\x1b[Janswer\n› \nfooter\r\x1b[1A\x1b[2C\x1b[?2026l")
	output.Reset()
	screen.draw("", {lines: {"› ", "footer"}, column: 2}, 80)
	want(t, output.String(), "")
}

func TestNarrowedWindowErasesWrappedRows(t *testing.T) {
	shown := block{lines: {strings.Repeat("가", 20), "", "input"}, row: 2}
	want(t, shown.rowsAboveCursor(80), 2)
	want(t, shown.rowsAboveCursor(20), 3)
}

func TestTallViewKeepsTheInput(t *testing.T) {
	view := block{lines: {"1", "2", "3", "input", "footer"}, row: 3}
	view.keepLast(3)
	wantLines(t, view.lines, "3", "input", "footer")
	want(t, view.row, 1)
}

func TestWidths(t *testing.T) {
	want(t, textWidth(cyan.paint("한a👍e\u0301")), 6)
	wantLines(t, wrap("한글a", 3), "한", "글a")
	wantLines(t, wrap("한", 1), "한")
	want(t, shorten("one\n  two three", 8), "one two…")
}

func TestMarkdown(t *testing.T) {
	var written markdown
	want(t, written.render("## Title", 80), bold.paint("Title"))
	want(t, written.render("- run `a**b**` and **c**", 80), "• run "+cyan.paint("a**b**")+" and "+bold.paint("c"))
	written.render("```go", 80)
	want(t, written.render("# not a title", 80), cyan.paint("# not a title"))
	written.render("```", 80)
	want(t, written.render("2 * 3 * 4", 80), "2 * 3 * 4")
	want(t, written.render("one **two three** four", 10), "one "+bold.paint("two \nthree")+" \nfour")
}
