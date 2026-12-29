package main

import (
	"unicode"
	"unicode/utf8"
)

var wide = &unicode.RangeTable{
	R16: {
		{0x1100, 0x115f, 1}, {0x231a, 0x231b, 1}, {0x2329, 0x232a, 1}, {0x23e9, 0x23ec, 1}, {0x23f0, 0x23f0, 1},
		{0x23f3, 0x23f3, 1}, {0x25fd, 0x25fe, 1}, {0x2614, 0x2615, 1}, {0x2630, 0x2637, 1}, {0x2648, 0x2653, 1},
		{0x267f, 0x267f, 1}, {0x268a, 0x268f, 1}, {0x2693, 0x2693, 1}, {0x26a1, 0x26a1, 1}, {0x26aa, 0x26ab, 1},
		{0x26bd, 0x26be, 1}, {0x26c4, 0x26c5, 1}, {0x26ce, 0x26ce, 1}, {0x26d4, 0x26d4, 1}, {0x26ea, 0x26ea, 1},
		{0x26f2, 0x26f3, 1}, {0x26f5, 0x26f5, 1}, {0x26fa, 0x26fa, 1}, {0x26fd, 0x26fd, 1}, {0x2705, 0x2705, 1},
		{0x270a, 0x270b, 1}, {0x2728, 0x2728, 1}, {0x274c, 0x274c, 1}, {0x274e, 0x274e, 1}, {0x2753, 0x2755, 1},
		{0x2757, 0x2757, 1}, {0x2795, 0x2797, 1}, {0x27b0, 0x27b0, 1}, {0x27bf, 0x27bf, 1}, {0x2b1b, 0x2b1c, 1},
		{0x2b50, 0x2b50, 1}, {0x2b55, 0x2b55, 1}, {0x2e80, 0x303e, 1}, {0x3041, 0xa4cf, 1}, {0xa960, 0xa97f, 1},
		{0xac00, 0xd7a3, 1}, {0xf900, 0xfaff, 1}, {0xfe10, 0xfe19, 1}, {0xfe30, 0xfe6f, 1}, {0xff00, 0xff60, 1},
		{0xffe0, 0xffe6, 1},
	},
	R32: {
		{0x16fe0, 0x16fe4, 1}, {0x16ff0, 0x16ff1, 1}, {0x17000, 0x187f7, 1}, {0x18800, 0x18cd5, 1}, {0x18cff, 0x18d08, 1},
		{0x1aff0, 0x1aff3, 1}, {0x1aff5, 0x1affb, 1}, {0x1affd, 0x1affe, 1}, {0x1b000, 0x1b122, 1}, {0x1b132, 0x1b132, 1},
		{0x1b150, 0x1b152, 1}, {0x1b155, 0x1b155, 1}, {0x1b164, 0x1b167, 1}, {0x1b170, 0x1b2fb, 1}, {0x1d300, 0x1d356, 1},
		{0x1d360, 0x1d376, 1}, {0x1f004, 0x1f004, 1}, {0x1f0cf, 0x1f0cf, 1}, {0x1f18e, 0x1f18e, 1}, {0x1f191, 0x1f19a, 1},
		{0x1f1e6, 0x1f202, 1}, {0x1f210, 0x1f23b, 1}, {0x1f240, 0x1f248, 1}, {0x1f250, 0x1f251, 1}, {0x1f260, 0x1f265, 1},
		{0x1f300, 0x1f64f, 1}, {0x1f680, 0x1f6ff, 1}, {0x1f7e0, 0x1f7eb, 1}, {0x1f7f0, 0x1f7f0, 1}, {0x1f900, 0x1f9ff, 1},
		{0x1fa70, 0x1faff, 1}, {0x20000, 0x3fffd, 1},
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
