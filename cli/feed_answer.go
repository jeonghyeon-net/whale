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
	if delta.Reasoning != "" {
		f.think(clean(delta.Reasoning))
	}
	if delta.Text == "" {
		return
	}
	f.reasoning = ""
	text := clean(delta.Text)
	for {
		end := strings.IndexByte(text, '\n')
		if end < 0 {
			f.answer.WriteString(text)
			break
		}
		f.answer.WriteString(text[:end])
		f.addAnswer(f.answer.String())
		f.answer.Reset()
		text = text[end+1:]
	}
}

const shownThoughtLines = 3

func (f *feed) think(thought string) {
	if thought == "" {
		return
	}
	f.reasoning += thought
	columns := f.columns
	if columns <= 0 {
		columns = columnsOfText()
	}
	needed := shownThoughtLines * columns * utf8.UTFMax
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
		if trimmed != "" {
			f.tableHasText = true
		}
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
	f.resetTableCache()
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
	if f.answer.Len() > 0 {
		f.addAnswer(f.answer.String())
	}
	f.endTable()
	f.answer.Reset()
	f.resetTableCache()
	f.reasoning, f.markdown, f.isAnswering = "", markdown{}, false
}

func (f *feed) unfinishedAnswer(columns int) []string {
	if len(f.markdown.table) == 0 {
		if f.answer.Len() == 0 || strings.TrimSpace(f.answer.String()) == "" {
			return nil
		}
		return wrapWords(f.answer.String(), columns)
	}
	if f.answer.Len() == 0 && !f.tableHasText {
		return nil
	}
	lines := f.wrappedTable(columns)
	if f.answer.Len() == 0 {
		return append(append([]string{}, lines...), "")
	}
	if !f.tableHasText && strings.TrimSpace(f.answer.String()) == "" {
		return nil
	}
	return append(append([]string{}, lines...), wrapWords(f.answer.String(), columns)...)
}

func (f *feed) wrappedTable(columns int) []string {
	if f.tableColumns != columns || f.tableWrappedLines > len(f.markdown.table) {
		f.tableWrapped = nil
		f.tableColumns, f.tableWrappedLines = columns, 0
	}
	for f.tableWrappedLines < len(f.markdown.table) {
		line := f.markdown.table[f.tableWrappedLines]
		f.tableWrapped = append(f.tableWrapped, wrapWords(line, columns)...)
		f.tableWrappedLines++
	}
	return f.tableWrapped
}

func (f *feed) resetTableCache() {
	f.tableWrapped = nil
	f.tableColumns, f.tableWrappedLines = 0, 0
	f.tableHasText = false
}
