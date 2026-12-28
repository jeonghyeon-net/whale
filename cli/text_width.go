package main

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var wide = &unicode.RangeTable{
	R16: {
		{0x1100, 0x115f, 1}, {0x231a, 0x231b, 1}, {0x23e9, 0x23ec, 1}, {0x25fd, 0x25fe, 1}, {0x2614, 0x2615, 1},
		{0x2648, 0x2653, 1}, {0x26a1, 0x26a1, 1}, {0x26bd, 0x26be, 1}, {0x2705, 0x2705, 1}, {0x2728, 0x2728, 1},
		{0x274c, 0x274c, 1}, {0x274e, 0x274e, 1}, {0x2753, 0x2755, 1}, {0x2757, 0x2757, 1}, {0x2795, 0x2797, 1},
		{0x2b1b, 0x2b1c, 1}, {0x2b50, 0x2b50, 1}, {0x2b55, 0x2b55, 1}, {0x2e80, 0x303e, 1}, {0x3041, 0x4dbf, 1},
		{0x4e00, 0xa4cf, 1}, {0xa960, 0xa97f, 1}, {0xac00, 0xd7a3, 1}, {0xf900, 0xfaff, 1}, {0xfe30, 0xfe6f, 1},
		{0xff00, 0xff60, 1}, {0xffe0, 0xffe6, 1},
	},
	R32: {{0x1f300, 0x1f64f, 1}, {0x1f680, 0x1f6ff, 1}, {0x1f7e0, 0x1f7eb, 1}, {0x1f900, 0x1f9ff, 1}, {0x1fa70, 0x1faff, 1}, {0x20000, 0x3fffd, 1}},
}

var hangulTail = &unicode.RangeTable{R16: {{0x1160, 0x11ff, 1}}}

func runeWidth(character rune) int {
	switch {
	case character < 0x300:
		return 1
	case unicode.In(character, unicode.Mn, unicode.Me, unicode.Cf, hangulTail):
		return 0
	case unicode.Is(wide, character):
		return 2
	}
	return 1
}

var styleSequence = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func textWidth(text string) int {
	width := 0
	for _, character := range styleSequence.ReplaceAllString(text, "") {
		width += runeWidth(character)
	}
	return width
}

func wrap(text string, columns int) []string {
	var lines []string
	for size := fittingBytes(text, columns); size < len(text); size = fittingBytes(text, columns) {
		lines = append(lines, text[:size])
		text = text[size:]
	}
	return append(lines, text)
}

func fittingBytes(text string, columns int) int {
	width := 0
	isTooWide := func(character rune) bool {
		width += runeWidth(character)
		return width > columns
	}
	size := strings.IndexFunc(text, isTooWide)
	if size < 0 {
		return len(text)
	}
	_, first := utf8.DecodeRuneInString(text)
	return max(size, first)
}

func wrapWords(text string, columns int) string {
	lines := []string{""}
	for word := range strings.SplitAfterSeq(text, " ") {
		lines = addWord(lines, word, columns)
	}
	return strings.Join(lines, "\n")
}

func addWord(lines []string, word string, columns int) []string {
	last := len(lines) - 1
	if lines[last] != "" && textWidth(lines[last])+textWidth(strings.TrimSuffix(word, " ")) > columns {
		return append(lines, word)
	}
	lines[last] += word
	return lines
}

func cut(line string, columns int) string {
	if textWidth(line) <= columns {
		return line
	}
	return wrap(line, max(columns-1, 1))[0] + "…"
}

func shorten(text string, columns int) string {
	return cut(strings.Join(strings.Fields(text), " "), columns)
}

func clean(text string) string {
	text = strings.ReplaceAll(text, "\t", "    ")
	return strings.Map(withoutControl, text)
}

func withoutControl(character rune) rune {
	if character != '\n' && unicode.IsControl(character) {
		return -1
	}
	return character
}
