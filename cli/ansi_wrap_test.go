package main

import (
	"strings"
	"testing"
)

func TestCutAndWrapKeepANSIAndWidth(t *testing.T) {
	previous := colorEnabled
	colorEnabled = true
	defer func() { colorEnabled = previous }()
	colored := accent.paint(strings.Repeat("x", 100))
	got := cut(colored, 20)
	if w := textWidth(got); w > 20 || !strings.HasSuffix(got, resetStyle) || !strings.Contains(got, "…") {
		t.Fatalf("cut width=%d value=%q", w, got)
	}
	if !strings.Contains(got, string(accent)) {
		t.Fatalf("cut lost color sequence: %q", got)
	}
	for _, line := range wrap(accent.paint(strings.Repeat("x", 55)), 20) {
		if textWidth(line) > 20 {
			t.Fatalf("wrap line too wide: %d %q", textWidth(line), line)
		}
	}
}

func TestKeyHelpLinesFitColumns(t *testing.T) {
	previous := colorEnabled
	colorEnabled = true
	defer func() { colorEnabled = previous }()
	for _, columns := range []int{20, 40, 80} {
		for _, line := range keyHelpLines(columns) {
			if textWidth(line) > columns {
				t.Fatalf("columns=%d width=%d line=%q", columns, textWidth(line), line)
			}
		}
	}
}

func TestPreviewLinesRespectColumns(t *testing.T) {
	var a attachments
	a.order = []string{"[Image #1]"}
	a.preview = map[string][]string{"[Image #1]": {dim.paint("  " + strings.Repeat("a", 120))}}
	lines := a.previewLines("see [Image #1]", 40)
	if len(lines) != 1 || textWidth(lines[0]) > 40 {
		t.Fatalf("preview width=%d %q", textWidth(lines[0]), lines)
	}
}

func TestWideTableFallsBackWithinColumns(t *testing.T) {
	lines := strings.Split("| a | b | c | d | e | f | g | h | i | j |\n|---|---|---|---|---|---|---|---|---|---|\n| 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |", "\n")
	for _, line := range readTable(lines).lines(40) {
		if textWidth(line) > 40 {
			t.Fatalf("table overflow: %d %q", textWidth(line), line)
		}
	}
}

func TestTableKeepsDashDataRow(t *testing.T) {
	rows := readTable([]string{"| a | b |", "|---|---|", "| - | - |"})
	if len(rows) != 2 || rows[1][0] != "-" || rows[1][1] != "-" {
		t.Fatalf("rows = %d: %#v", len(rows), rows)
	}
}

func TestEmojiClusterWidths(t *testing.T) {
	cases := map[string]int{"👍🏽": 2, "👨‍👩‍👧‍👦": 2, "1️⃣": 2, "🇰🇷": 2, "a": 1}
	for input, want := range cases {
		if got := textWidth(input); got != want {
			t.Errorf("textWidth(%q) = %d, want %d", input, got, want)
		}
	}
	if got := cut("👍🏽👍🏽👍🏽", 5); textWidth(got) > 5 {
		t.Fatalf("emoji cut width %d: %q", textWidth(got), got)
	}
	for _, line := range wrap("👍🏽👍🏽", 2) {
		if textWidth(line) > 2 {
			t.Fatalf("emoji wrap width %d: %q", textWidth(line), line)
		}
	}
}

func TestWrapWordsKeepsEmojiClustersTogether(t *testing.T) {
	for _, input := range []string{"👍🏽👍🏽", "👨‍👩‍👧‍👦👨‍👩‍👧‍👦", "1️⃣1️⃣"} {
		lines := wrapWords(input, 4)
		if len(lines) != 1 || lines[0] != input {
			t.Fatalf("wrapWords(%q, 4) = %q", input, lines)
		}
	}
	lines := wrapWords("👨‍👩‍👧‍👦👨‍👩‍👧‍👦👨‍👩‍👧‍👦", 4)
	for _, line := range lines {
		if textWidth(line) > 4 || strings.Contains(line, "\u200d\n") {
			t.Fatalf("bad wrapped line %q width=%d", line, textWidth(line))
		}
	}
}

func TestWrapCarriesStyleAcrossLines(t *testing.T) {
	previous := colorEnabled
	colorEnabled = true
	defer func() { colorEnabled = previous }()
	lines := wrap(bold.paint("aaaa bbbb"), 4)
	if len(lines) < 2 {
		t.Fatalf("expected wrapped lines, got %q", lines)
	}
	for _, line := range lines {
		if textWidth(line) > 4 {
			t.Fatalf("line too wide: %q", line)
		}
	}
	if !strings.HasPrefix(lines[1], string(bold)) {
		t.Fatalf("style was not carried: %q", lines)
	}
}
