package main

import (
	"io"
	"testing"
	"testing/synctest"
)

func TestKeysAreDecoded(t *testing.T) {
	cases := map[string]key{
		"안녕":                       {name: keyText, text: "안녕"},
		"\r":                       {name: keyEnter},
		"\x1b\r":                   {name: keyNewline},
		"\x1b[13;2u":               {name: keyNewline},
		"\x1b[13;5u":               {name: keySteer},
		"\x1b[27;5;13~":            {name: keySteer},
		"\x1b[13;6u":               {},
		"\x03":                     {name: keyInterrupt},
		"\x1b[99;5u":               {name: keyInterrupt},
		"\x1b[99;133u":             {name: keyInterrupt},
		"\x1b[27u":                 {name: keyEscape},
		"\x1b[27;129u":             {name: keyEscape},
		"\x1b[A":                   {name: keyUp},
		"\x1b[1;129A":              {name: keyUp},
		"\x1b[1;5D":                {name: keyWordLeft},
		"\x1b[3;129~":              {name: keyDelete},
		"\x1b[98;3u":               {name: keyWordLeft},
		"\x1b[200~a\r\nb\x1b[201~": {name: keyPaste, text: "a\nb"},
		"\x1b[5~":                  {},
	}
	for input, expected := range cases {
		got, size := decodeKey([]byte(input))
		want(t, got, expected)
		want(t, size, len(input))
	}
	for _, unfinished := range []string{"", "\x1b", "\x1b[", "\x1b[1;5", "\x1b[200~abc", "\xec\x95"} {
		_, size := decodeKey([]byte(unfinished))
		want(t, size, 0)
	}
}

func TestRemovedShortcutsAreIgnored(t *testing.T) {
	for _, input := range []string{"\x18", "\x13", "\x0a"} {
		got, size := decodeKey([]byte(input))
		want(t, size, 1)
		want(t, got.name, keyName(""))
	}
	synctest.Test(t, func(t *testing.T) {
		input, typing := io.Pipe()
		keys := readKeys(input)
		go typing.Write([]byte("\x18\x13\x0aa"))
		want(t, (<-keys).text, "a")
		typing.Close()
		_, isOpen := <-keys
		want(t, isOpen, false)
	})
}

func TestSteerKeySendsEditorText(t *testing.T) {
	c := &chat{feed: newFeed(".")}
	c.launch.options.Home, c.launch.options.Directory = t.TempDir(), t.TempDir()
	c.editor.set("change course")
	c.press(key{name: keySteer})
	if c.editor.String() != "" {
		t.Fatalf("editor still has %q", c.editor.String())
	}
	if len(c.feed.entries) == 0 {
		t.Fatal("steering did not submit the editor text")
	}
}

func TestSplitKeysAreJoinedAndLoneEscapeIsAKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		input, typing := io.Pipe()
		keys := readKeys(input)
		go typing.Write([]byte("\x1b"))
		want(t, (<-keys).name, keyEscape)
		go writeInParts(typing, "\xec\x95", "\x88\x1b[1", ";5C")
		want(t, (<-keys).text, "안")
		want(t, (<-keys).name, keyWordRight)
		_, isOpen := <-keys
		want(t, isOpen, false)
	})
}

func writeInParts(typing *io.PipeWriter, parts ...string) {
	for _, part := range parts {
		typing.Write([]byte(part))
	}
	typing.Close()
}

func TestEmptyPasteIsIgnoredAndQuestionPasteIsText(t *testing.T) {
	if got, size := decodeKey([]byte("\x1b[200~\x1b[201~")); got.name != "" || size != len("\x1b[200~\x1b[201~") {
		t.Fatalf("empty paste decoded to %+v size=%d", got, size)
	}
	if got, _ := decodeKey([]byte("\x1b[200~?\x1b[201~")); got.name != keyPaste || got.text != "?" {
		t.Fatalf("question paste = %+v", got)
	}
}
