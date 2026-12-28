package main

import (
	"bytes"
	"regexp"
	"strconv"
	"unicode/utf8"
)

type keyName string

const (
	keyText          keyName = "text"
	keyEnter         keyName = "enter"
	keyNewline       keyName = "newline"
	keyTab           keyName = "tab"
	keyEscape        keyName = "escape"
	keyInterrupt     keyName = "interrupt"
	keyEndOfInput    keyName = "end of input"
	keyUp            keyName = "up"
	keyDown          keyName = "down"
	keyLeft          keyName = "left"
	keyRight         keyName = "right"
	keyWordLeft      keyName = "word left"
	keyWordRight     keyName = "word right"
	keyHome          keyName = "home"
	keyEnd           keyName = "end"
	keyBackspace     keyName = "backspace"
	keyDelete        keyName = "delete"
	keyDeleteWord    keyName = "delete word"
	keyDeleteToStart keyName = "delete to start"
	keyDeleteToEnd   keyName = "delete to end"
	keyPaste         keyName = "paste"
	keyPasteImage    keyName = "paste image"
	keyExpand        keyName = "expand"
	keySearch        keyName = "search"
	keyRedraw        keyName = "redraw"
	keyTodos         keyName = "todos"
	keySendNow       keyName = "send queued now"
	keyControlX      keyName = "control x"
	keyControlS      keyName = "control s"
)

type key struct {
	name keyName
	text string
}

var controlKeys = map[byte]keyName{
	'a' & 31: keyHome, 'b' & 31: keyLeft, 'c' & 31: keyInterrupt, 'd' & 31: keyEndOfInput, 'e' & 31: keyEnd,
	'f' & 31: keyRight, 'h' & 31: keyBackspace, 'i' & 31: keyTab, 'j' & 31: keyNewline, 'k' & 31: keyDeleteToEnd,
	'l' & 31: keyRedraw, 'o' & 31: keyExpand, 'r' & 31: keySearch, 't' & 31: keyTodos, 'v' & 31: keyPasteImage,
	'm' & 31: keyEnter, 'n' & 31: keyDown, 'p' & 31: keyUp, 'u' & 31: keyDeleteToStart, 'w' & 31: keyDeleteWord,
	's' & 31: keyControlS, 'x' & 31: keyControlX,
	127: keyBackspace,
}

var escapedKeys = map[string]keyName{
	"[A": keyUp, "[B": keyDown, "[C": keyRight, "[D": keyLeft, "OA": keyUp, "OB": keyDown, "OC": keyRight, "OD": keyLeft,
	"[H": keyHome, "OH": keyHome, "[1~": keyHome, "[7~": keyHome, "[F": keyEnd, "OF": keyEnd, "[4~": keyEnd, "[8~": keyEnd,
	"[3~": keyDelete, "[27u": keyEscape, "\x1b": keyEscape, "\r": keyNewline, "\x7f": keyDeleteWord, "b": keyWordLeft, "f": keyWordRight,
	"[1;3D": keyWordLeft, "[1;5D": keyWordLeft, "[1;3C": keyWordRight, "[1;5C": keyWordRight, "[127;3u": keyDeleteWord, "[127;5u": keyDeleteWord,
	"[13;2u": keyNewline, "[13;3u": keyNewline, "[13;5u": keySendNow, "[13;6u": keySendNow,
	"[27;2;13~": keyNewline, "[27;5;13~": keySendNow, "[27;6;13~": keySendNow,
}

var (
	pasteStart     = []byte("\x1b[200~")
	pasteEnd       = []byte("\x1b[201~")
	escapeSequence = regexp.MustCompile(`^\x1b(\[[0-?]*[ -/]*[@-~]|O.|[^\[O])`)
	modifiedKey    = regexp.MustCompile(`^\[(\d+);(\d+)([A-Za-z~])$`)
)

func decodeKey(input []byte) (decoded key, size int) {
	if len(input) == 0 {
		return {}, 0
	}
	if bytes.HasPrefix(input, pasteStart) {
		return decodePaste(input)
	}
	if input[0] == '\x1b' {
		found := escapeSequence.Find(input)
		return {name: escapedKey(string(bytes.TrimPrefix(found, []byte("\x1b"))))}, len(found)
	}
	if input[0] < ' ' || input[0] == 127 {
		return {name: controlKeys[input[0]]}, 1
	}
	return decodeText(input)
}

func decodePaste(input []byte) (key, int) {
	end := bytes.Index(input, pasteEnd)
	if end < 0 {
		return {}, 0
	}
	text := bytes.ReplaceAll(input[len(pasteStart):end], []byte("\r\n"), []byte("\n"))
	text = bytes.ReplaceAll(text, []byte("\r"), []byte("\n"))
	if len(text) == 0 {
		return {name: keyPasteImage}, end + len(pasteEnd)
	}
	return {name: keyPaste, text: string(text)}, end + len(pasteEnd)
}

func decodeText(input []byte) (key, int) {
	size := 0
	for size < len(input) && input[size] >= ' ' && input[size] != 127 && utf8.FullRune(input[size:]) {
		_, length := utf8.DecodeRune(input[size:])
		size += length
	}
	return {name: keyText, text: string(input[:size])}, size
}

const lockKeys = 64 | 128

func escapedKey(sequence string) keyName {
	parts := modifiedKey.FindStringSubmatch(sequence)
	if parts == nil {
		return escapedKeys[sequence]
	}
	code, _ := strconv.Atoi(parts[1])
	pressed, _ := strconv.Atoi(parts[2])
	modifiers := (pressed - 1) &^ lockKeys
	if parts[3] == "u" && modifiers == 4 && code >= 'a' && code <= 'z' {
		return controlKeys[byte(code)&31]
	}
	if modifiers > 0 {
		return escapedKeys["["+parts[1]+";"+strconv.Itoa(modifiers+1)+parts[3]]
	}
	if parts[3] == "u" || parts[3] == "~" {
		return escapedKeys["["+parts[1]+parts[3]]
	}
	return escapedKeys["["+parts[3]]
}
