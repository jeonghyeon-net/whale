package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/tool/ask_user_question"
)

func TestPickerFiltersAndChooses(t *testing.T) {
	chosen := ""
	models := choosing("Model", []string{"a/small", "b/large", "b/huge"}, func(label string) { chosen = label })
	pressAll(models, []key{{name: keyDown}, {name: keyDown}, {name: keyDown}})
	models.press({name: keyText, text: "B/"})
	want(t, models.current, 0)
	want(t, models.press({name: keyEnter}), true)
	want(t, chosen, "b/large")
	models.press({name: keyText, text: "nothing"})
	want(t, models.press({name: keyEnter}), false)
}

func TestQuestionAnswers(t *testing.T) {
	options := []ask_user_question.Option{{Label: "a"}, {Label: "b"}, {Label: "c"}}
	enter, space := key{name: keyEnter}, key{name: keyText, text: " "}
	cases := []struct {
		isMulti bool
		keys    []key
		want    string
	}{
		{false, []key{{name: keyDown}, enter}, "[b] "},
		{false, []key{{name: keyText, text: "my own"}, enter}, "[] my own"},
		{true, []key{{name: keyDown}, space, {name: keyUp}, space, space, {name: keyDown}, {name: keyDown}, space, enter}, "[b c] "},
		{true, []key{space, {name: keyText, text: "and d"}, enter}, "[a] and d"},
		{false, []key{{name: keyEscape}}, "[] "},
	}
	got := ""
	record := func(answer picked) { got = fmt.Sprint(labelsOf(options, answer.indexes), " ", answer.text) }
	for _, one := range cases {
		asked := askingFor({ID: "q", Text: "which?", Options: options, MultiSelect: one.isMulti})
		asked.done = record
		pressAll(asked, one.keys)
		want(t, got, one.want)
	}
}

func pressAll(asked *picker, keys []key) {
	for _, one := range keys {
		asked.press(one)
	}
}

func TestPickerFilterResetsSelectionToFirstMatch(t *testing.T) {
	models := choosing("Model", []string{"a/small", "b/large", "b/huge"}, func(string) {})
	pressAll(models, []key{{name: keyDown}, {name: keyDown}})
	if models.current != 2 {
		t.Fatalf("current = %d", models.current)
	}
	models.press({name: keyText, text: "b/"})
	if models.current != 0 {
		t.Fatalf("after filter current = %d, want 0", models.current)
	}
}

func TestPickerHintsAreLocalized(t *testing.T) {
	speak(t, "ko")
	p := choosing("세션", []string{"a"}, func(string) {})
	if got := p.hint(); got != "입력해서 검색 · enter 선택 · esc 취소" {
		t.Fatalf("hint = %q", got)
	}
}

func TestChoicesFitNarrowTerminals(t *testing.T) {
	option := ask_user_question.Option{Label: strings.Repeat("긴 이름 ", 20), Description: strings.Repeat("긴 설명 ", 20)}
	asked := askingFor({ID: "q", Text: "which?", Options: {option, option}, MultiSelect: true})
	for _, columns := range []int{20, 40, 80} {
		wantFits(t, columns, asked.view(columns, 30).lines...)
	}
}
