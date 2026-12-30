package main

import (
	"strings"
	"unicode/utf8"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func (f *feed) showDelta(delta loop.Delta) {
	f.problem = ""
	if delta.Restarted {
		f.finishAnswer()
		f.note(say.feedAnswerRestarts)
	}
	f.think(clean(delta.Reasoning))
	if delta.Text == "" {
		return
	}
	f.reasoning = ""
	f.answer += clean(delta.Text)
	if end := strings.LastIndexByte(f.answer, '\n'); end >= 0 {
		f.addAnswer(f.answer[:end])
		f.answer = f.answer[end+1:]
	}
}

const shownThoughtLines = 3

func (f *feed) think(thought string) {
	f.reasoning += thought
	needed := shownThoughtLines * columnsOfText() * utf8.UTFMax
	if len(f.reasoning) > 2*needed {
		f.reasoning = strings.ToValidUTF8(f.reasoning[len(f.reasoning)-needed:], "")
	}
}

func (f *feed) addAnswer(text string) {
	for line := range strings.SplitSeq(text, "\n") {
		f.addAnswerLine(line)
	}
}

func (f *feed) addAnswerLine(line string) {
	trimmed := strings.TrimSpace(line)
	if !f.markdown.isCode() && strings.HasPrefix(trimmed, "|") {
		f.markdown.table = append(f.markdown.table, line)
		return
	}
	f.endTable()
	switch {
	case f.markdown.passFence(trimmed):
	case trimmed == "":
		f.markdown.blanks++
	default:
		f.addParagraph(f.markdown.read(line).lines)
	}
}

func (f *feed) endTable() {
	lines := f.markdown.table
	f.markdown.table = nil
	if isTable(lines) {
		f.addParagraph(readTable(lines).lines)
		return
	}
	for _, line := range lines {
		f.addParagraph(f.markdown.read(line).lines)
	}
}

func (f *feed) addParagraph(lines func(columns int) []string) {
	blanks := f.markdown.blanks
	f.markdown.blanks = 0
	f.add(answerEntry, func(shown frame) []string {
		return append(make([]string, blanks), lines(shown.columns)...)
	})
}

func (f *feed) finishAnswer() {
	if f.answer != "" {
		f.addAnswer(f.answer)
	}
	f.endTable()
	f.answer, f.reasoning, f.markdown, f.isAnswering = "", "", markdown{}, false
}

func (f *feed) unfinishedAnswer(columns int) []string {
	text := strings.Join(append(f.markdown.table[:len(f.markdown.table):len(f.markdown.table)], f.answer), "\n")
	if strings.TrimSpace(text) == "" {
		return nil
	}
	return wrapWords(text, columns)
}
