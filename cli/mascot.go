package main

import "strings"

const (
	whaleMark   = "🐳"
	mascotGuard = "\uE000"
)

// mascotLabel is the mascot's name as shown in the terminal.
func mascotLabel() string {
	if say != &korean {
		return say.mascot
	}
	return whaleMark + " " + say.mascot
}

// markMascot adds the whale emoji before the mascot's name in text rendered in
// the terminal. Stored text, prompts, and copied answers keep the plain name.
func markMascot(text string) string {
	if say != &korean {
		return text
	}
	label := mascotLabel()
	text = strings.ReplaceAll(text, label, mascotGuard)
	text = strings.ReplaceAll(text, say.mascot, label)
	return strings.ReplaceAll(text, mascotGuard, label)
}
