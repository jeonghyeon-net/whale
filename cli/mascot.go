package main

import "strings"

const (
	whaleMark   = "🐳"
	mascotGuard = "\uE000"
)

func mascotLabel() string {
	if say != &korean {
		return say.mascot
	}
	return whaleMark + " " + say.mascot
}

func markMascot(text string) string {
	if say != &korean {
		return text
	}
	label := mascotLabel()
	text = strings.ReplaceAll(text, label, mascotGuard)
	text = strings.ReplaceAll(text, say.mascot, label)
	return strings.ReplaceAll(text, mascotGuard, label)
}
