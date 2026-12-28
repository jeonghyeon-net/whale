package main

import "testing"

func TestEditing(t *testing.T) {
	cases := []struct {
		text string
		keys []keyName
		want string
	}{
		{"안녕 세상", []keyName{keyBackspace}, "안녕 세|"},
		{"안녕 세상", []keyName{keyWordLeft, keyBackspace}, "안녕|세상"},
		{"one two", []keyName{keyDeleteWord}, "one |"},
		{"one two", []keyName{keyHome, keyWordRight, keyDeleteToEnd}, "one |"},
		{"one two", []keyName{keyWordLeft, keyDeleteToStart}, "|two"},
		{"a\nlong", []keyName{keyUp}, "a|\nlong"},
		{"long\na", []keyName{keyHome, keyUp, keyRight, keyRight, keyDown}, "long\na|"},
		{"a", []keyName{keyNewline, keyBackspace, keyDelete, keyRight, keyLeft, keyLeft, keyLeft}, "|a"},
		{"e\u0301x", []keyName{keyLeft, keyLeft}, "|e\u0301x"},
	}
	for _, one := range cases {
		var edited editor
		edited.press({name: keyText, text: one.text})
		typeKeys(edited.press, one.keys...)
		want(t, string(edited.text[:edited.cursor])+"|"+string(edited.text[edited.cursor:]), one.want)
	}
}

func TestHistoryKeepsTheDraft(t *testing.T) {
	var edited editor
	for _, text := range []string{"first", "second"} {
		edited.set(text)
		edited.take()
	}
	edited.set("draft")
	typeKeys(edited.press, keyUp, keyUp, keyUp)
	want(t, edited.String(), "first")
	typeKeys(edited.press, keyDown, keyDown, keyDown)
	want(t, edited.String(), "draft")
}

func TestEditorViewFollowsTheCursor(t *testing.T) {
	var edited editor
	edited.set("한글입력\nb\nc\nd")
	view := edited.view(6, 3)
	wantLines(t, view.lines, "b", "c", "d")
	want(t, view.row, 2)
	want(t, view.column, 1)
	edited.set("한글입")
	view = edited.view(6, 3)
	wantLines(t, view.lines, "한글입", "")
	want(t, view.row, 1)
	want(t, view.column, 0)
}

func TestPastedControlCharactersAreDropped(t *testing.T) {
	var edited editor
	edited.press({name: keyText, text: "a\x1b[31m\tb\nc"})
	want(t, edited.String(), "a[31m    b\nc")
}
