package main

import (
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
	R32: {
		{0x1f1e6, 0x1f1ff, 1}, {0x1f300, 0x1f64f, 1}, {0x1f680, 0x1f6ff, 1}, {0x1f7e0, 0x1f7eb, 1},
		{0x1f900, 0x1f9ff, 1}, {0x1fa70, 0x1faff, 1}, {0x20000, 0x3fffd, 1},
	},
}

var (
	hangulTail = &unicode.RangeTable{R16: {{0x1160, 0x11ff, 1}}}
	skinTone   = &unicode.RangeTable{R32: {{0x1f3fb, 0x1f3ff, 1}}}
	flagLetter = &unicode.RangeTable{R32: {{0x1f1e6, 0x1f1ff, 1}}}
)

const (
	joiner       = '\u200d'
	emojiStyle   = '\ufe0f'
	keycap       = '\u20e3'
	firstSpecial = 0x300
)

func runeWidth(character rune) int {
	switch {
	case character < firstSpecial:
		return 1
	case isExtender(character), unicode.Is(hangulTail, character):
		return 0
	case unicode.Is(wide, character):
		return 2
	}
	return 1
}

func isExtender(character rune) bool {
	return character >= firstSpecial && unicode.In(character, unicode.Mn, unicode.Me, unicode.Cf, skinTone)
}

func clusterEnd(text string) int {
	first, end := utf8.DecodeRuneInString(text)
	isJoined, flagLetters := first == joiner, amount(unicode.Is(flagLetter, first))
	for size, isInside := 0, true; isInside && end < len(text); end += size {
		var next rune
		next, size = utf8.DecodeRuneInString(text[end:])
		isFlag := flagLetters == 1 && unicode.Is(flagLetter, next)
		isInside = isJoined || isFlag || isExtender(next)
		size *= amount(isInside)
		isJoined, flagLetters = next == joiner, flagLetters+amount(isFlag)
	}
	return end
}

func clusterWidth(cluster string) int {
	width := 0
	for _, character := range cluster {
		isEmoji := character == joiner || character == emojiStyle || character == keycap || unicode.Is(skinTone, character)
		width = max(width, runeWidth(character), 2*amount(isEmoji))
	}
	return width
}
