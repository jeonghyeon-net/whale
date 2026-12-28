package main

import (
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
)

func (f *feed) welcome(route agent.Route, directory string) {
	face := "  " + accent.paint("ʚ") + pink.paint("(｡•ᴗ•｡)") + accent.paint("ɞ")
	indent := strings.Repeat(" ", textWidth(face)+3)
	lines := []string{
		face + "   " + bold.paint("whale") + dim.paint(" · Whale-chan"),
		indent + accent.paint(route.String()),
		indent + dim.paint(directory),
		indent + dim.paint("? shortcuts"),
	}
	f.add(welcomeEntry, func(shown frame) []string {
		out := make([]string, len(lines))
		for i, line := range lines {
			out[i] = cut(line, shown.columns)
		}
		return out
	})
}
