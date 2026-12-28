package session

import (
	"fmt"
	"strings"
)

const (
	summaryPurpose = `Write a summary that lets another engineer continue this work without seeing the conversation. Do not call any tools. Reply with the summary only.`

	summarySections = `Use these sections, and leave out a section that has nothing to say:
- Goal: what the user wants, including limits and preferences they stated.
- Decisions: what was decided and why, including options that were rejected.
- Done: what was finished and how it was checked. Keep exact file paths, names, commands, and error messages.
- Facts: what was learned about the code or the environment that is still true.
- Open: what is unfinished, broken, or waiting for the user, and the next step.
Say what is known and what was only assumed.`

	segmentScope = `The conversation starts with one or more earlier_conversation blocks when older parts were already summarized. They stay in place. Do not repeat them. Cover only what came after them, and say so when something in them is no longer true.`

	mergeScope = `The conversation starts with earlier_conversation blocks. Your summary replaces all of them and everything after them. Keep every fact that is still true and drop what was replaced later.`

	blockIntroduction = `This block stands for an older part of this conversation. It is background, not a new request. Later messages win when they disagree with it.`
)

func summaryInstruction(isMerge bool) string {
	scope := segmentScope
	if isMerge {
		scope = mergeScope
	}
	return strings.Join([]string{summaryPurpose, scope, summarySections}, "\n\n")
}

func (s summary) render(logPath string) string {
	var text strings.Builder
	fmt.Fprintf(&text, "<earlier_conversation>\n%s\nThe complete log is %s, one JSON record per line. Search it when an exact detail is missing here.\n", blockIntroduction, logPath)
	fmt.Fprintf(&text, "\n<user_messages>\n%s\n</user_messages>\n", strings.Join(s.UserMessages, "\n---\n"))
	fmt.Fprintf(&text, "\n<summary>\n%s\n</summary>\n</earlier_conversation>", s.Text)
	return text.String()
}
