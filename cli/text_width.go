package main

import (
	"iter"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type piece struct {
	text    string
	width   int
	isStyle bool
}

var (
	styleSequence = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	styleAtStart  = regexp.MustCompile(`^\x1b\[[0-9;]*m`)
)

func pieces(text string) iter.Seq[piece] {
	return func(yield func(piece) bool) { splitPieces(text, yield) }
}

func splitPieces(text string, yield func(piece) bool) {
	for wantsMore := true; wantsMore && text != ""; {
		next := nextPiece(text)
		text = text[len(next.text):]
		wantsMore = yield(next)
	}
}

func nextPiece(text string) piece {
	if text[0] == '\n' {
		return {text: "\n"}
	}
	if text[0] == '\x1b' && styleAtStart.MatchString(text) {
		return {text: styleAtStart.FindString(text), isStyle: true}
	}
	cluster := text[:clusterEnd(text)]
	return {text: cluster, width: clusterWidth(cluster)}
}

func textWidth(text string) int {
	width := 0
	for one := range pieces(text) {
		width += one.width
	}
	return width
}

func cut(line string, columns int) string {
	if textWidth(line) <= columns {
		return line
	}
	end, width, hasStyle := 0, 1, false
	pieces(line)(func(one piece) bool {
		width += one.width
		fits := width <= columns && one.text != "\n"
		end += len(one.text) * amount(fits)
		hasStyle = hasStyle || one.isStyle
		return fits
	})
	if hasStyle {
		return line[:end] + "…" + resetStyle
	}
	return line[:end] + "…"
}

func shorten(text string, columns int) string {
	return cut(strings.Join(strings.Fields(text), " "), columns)
}

func clean(text string) string {
	if !strings.ContainsRune(text, '\t') && utf8.ValidString(text) {
		hasControl := false
		for _, character := range text {
			if character != '\n' && unicode.IsControl(character) {
				hasControl = true
				break
			}
		}
		if !hasControl {
			return text
		}
	}
	return strings.Map(withoutControl, strings.ReplaceAll(text, "\t", "    "))
}

func withoutControl(character rune) rune {
	if character != '\n' && unicode.IsControl(character) {
		return -1
	}
	return character
}
