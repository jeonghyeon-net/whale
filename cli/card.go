package main

import "strings"

const (
	cardMargin      = 4
	narrowestCard   = 12
	cardTextColumn  = 2
	cardFrameColumn = 6
)

func card(columns int, lines []string, footer string) []string {
	drawn := []string{cardEdge("╭", "╮", accent, mascotLabel(), columns)}
	for _, line := range lines {
		drawn = append(drawn, rule.paint("│")+" "+padded(line, columns-cardMargin)+" "+rule.paint("│"))
	}
	return append(drawn, cardEdge("╰", "╯", dim, footer, columns))
}

func cardEdge(left, right string, painted style, text string, columns int) string {
	if text != "" {
		text = " " + shorten(text, columns-cardFrameColumn) + " "
	}
	return rule.paint(left+"─") + painted.paint(text) + rule.paint(strings.Repeat("─", max(columns-3-textWidth(text), 0))+right)
}
