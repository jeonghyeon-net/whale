package main

import (
	"fmt"
	"strings"
	"unicode"
)

func titleSequence(title string) string { return "\x1b]2;" + withoutSequences(title) + "\x07" }

func withoutSequences(text string) string {
	isHidden := func(letter rune) bool {
		return unicode.IsSpace(letter) || unicode.IsControl(letter) || unicode.Is(unicode.Cf, letter)
	}
	return strings.Join(strings.FieldsFunc(text, isHidden), " ")
}

func (c *chat) writeTerminalTitle(title string) {
	if title != "" {
		fmt.Fprint(c.display.output, titleSequence(title))
	}
}
