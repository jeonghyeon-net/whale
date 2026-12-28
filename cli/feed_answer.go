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
		f.note("the answer starts again")
	}
	f.think(clean(delta.Reasoning))
	if delta.Text == "" {
		return
	}
	f.reasoning = ""
	f.answer += clean(delta.Text)
	if end := strings.LastIndexByte(f.answer, '\n'); end >= 0 {
		f.printAnswer(f.answer[:end])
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

func (f *feed) printAnswer(text string) {
	for line := range strings.SplitSeq(text, "\n") {
		f.printAnswerLine(line)
	}
}

func (f *feed) printAnswerLine(line string) {
	if line != "" || f.last == answerBlock {
		f.print(answerBlock, f.markdown.render(line, columnsOfText()))
	}
}

func (f *feed) finishAnswer() {
	if f.answer != "" {
		f.printAnswer(f.answer)
	}
	f.answer, f.reasoning, f.markdown = "", "", markdown{}
}
