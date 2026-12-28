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
	case character >= 0x1F3FB && character <= 0x1F3FF,
		character == 0xFE0E, character == 0xFE0F, character == 0x20E3:
		return 0
	case character >= 0x1F1E6 && character <= 0x1F1FF:
		return 2
	case character < 0x300:
		return 1
	case unicode.In(character, unicode.Mn, unicode.Me, unicode.Cf, hangulTail):
		return 0
	case unicode.Is(wide, character):
		return 2
	}
	return 1
}

func isEmojiExtender(character rune) bool {
	return character == 0xFE0E || character == 0xFE0F || character == 0x20E3 ||
		(character >= 0x1F3FB && character <= 0x1F3FF) ||
		unicode.In(character, unicode.Mn, unicode.Me, unicode.Cf)
}

func isRegionalIndicator(character rune) bool {
	return character >= 0x1F1E6 && character <= 0x1F1FF
}

func clusterEnd(text string) int {
	if text == "" {
		return 0
	}
	first, size := utf8.DecodeRuneInString(text)
	end := size
	lastJoin := first == '\u200d'
	firstRI := isRegionalIndicator(first)
	pairedRI := false
	for end < len(text) {
		next, nextSize := utf8.DecodeRuneInString(text[end:])
		if lastJoin || isEmojiExtender(next) {
			lastJoin = next == '\u200d'
			end += nextSize
			continue
		}
		if firstRI && !pairedRI && isRegionalIndicator(next) {
			pairedRI = true
			end += nextSize
			continue
		}
		break
	}
	return end
}

func clusterWidth(cluster string) int {
	width := 0
	extended := false
	for _, character := range cluster {
		if character == '\u200d' || character == 0xFE0F || character == 0x20E3 || (character >= 0x1F3FB && character <= 0x1F3FF) || isRegionalIndicator(character) {
			extended = true
		}
		if w := runeWidth(character); w > width {
			width = w
		}
	}
	if extended && width < 2 {
		return 2
	}
	return width
}

var styleSequence = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func textWidth(text string) int {
	plain := styleSequence.ReplaceAllString(text, "")
	width := 0
	for len(plain) > 0 {
		end := clusterEnd(plain)
		width += clusterWidth(plain[:end])
		plain = plain[end:]
	}
	return width
}

func nextWidthToken(text string) (token string, width int, style, newline bool) {
	if text[0] == '\x1b' {
		if location := styleSequence.FindStringIndex(text); location != nil && location[0] == 0 {
			return text[:location[1]], 0, true, false
		}
	}
	if text[0] == '\n' {
		return "\n", 0, false, true
	}
	end := clusterEnd(text)
	return text[:end], clusterWidth(text[:end]), false, false
}

func wrap(text string, columns int) []string {
	columns = max(columns, 1)
	var lines []string
	var current strings.Builder
	width := 0
	activeStyle := ""
	nextLine := func() {
		line := current.String()
		if activeStyle != "" {
			line += resetStyle
		}
		lines = append(lines, line)
		current.Reset()
		if activeStyle != "" {
			current.WriteString(activeStyle)
		}
		width = 0
	}
	for len(text) > 0 {
		token, tokenWidth, isStyle, newline := nextWidthToken(text)
		text = text[len(token):]
		if newline {
			nextLine()
			continue
		}
		if isStyle {
			if token == resetStyle {
				activeStyle = ""
			} else {
				activeStyle += token
			}
			current.WriteString(token)
			continue
		}
		if tokenWidth == 0 {
			current.WriteString(token)
			continue
		}
		if width > 0 && width+tokenWidth > columns {
			nextLine()
		}
		current.WriteString(token)
		width += tokenWidth
	}
	return append(lines, current.String())
}

func cut(line string, columns int) string {
	if textWidth(line) <= columns {
		return line
	}
	limit := max(columns-1, 0)
	var out strings.Builder
	width := 0
	styled := false
	for len(line) > 0 {
		token, tokenWidth, isStyle, newline := nextWidthToken(line)
		line = line[len(token):]
		if newline {
			break
		}
		if isStyle {
			out.WriteString(token)
			styled = true
			continue
		}
		if width+tokenWidth > limit {
			break
		}
		out.WriteString(token)
		width += tokenWidth
	}
	out.WriteString("…")
	if styled {
		out.WriteString(resetStyle)
	}
	return out.String()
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
