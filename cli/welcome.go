package main

import (
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
)

func (f *feed) welcome(route agent.Route, directory string) {
	face := accent.paint("ʚ") + pink.paint("(｡•ᴗ•｡)") + accent.paint("ɞ")
	f.add(welcomeEntry, func(shown frame) []string {
		columns := max(shown.columns, 20)
		if columns < 46 {
			indent := strings.Repeat(" ", textWidth(face)+3)
			return []string{
				"  " + face + "   " + bold.paint("Whale-chan"),
				indent + accent.paint(route.String()),
				indent + dim.paint(directory),
				indent + dim.paint("? shortcuts"),
			}
		}
		inner := columns - 4
		body := func(line string) string {
			return rule.paint("│ ") + padded(line, inner) + rule.paint(" │")
		}
		card := []string{cardTop(columns, "whale · Whale-chan")}
		card = append(card, body(""))
		card = append(card, body("  "+face+"   "+dim.paint("a little whale-girl in your terminal")))
		card = append(card, body(""))
		card = append(card, body("  "+accent.paint(route.String())))
		card = append(card, body("  "+dim.paint(directory)))
		card = append(card, body("  "+dim.paint("? shortcuts")))
		card = append(card, body(""))
		card = append(card, cardBottom(columns, ""))
		return card
	})
}
