package main

import "strings"

func cardTop(columns int, title string) string {
	if columns < 10 {
		return rule.paint(strings.Repeat("─", max(columns, 1)))
	}
	title = " " + shorten(title, max(columns-6, 1)) + " "
	dashes := max(columns-3-textWidth(title), 0)
	return rule.paint("╭─") + accent.paint(title) + rule.paint(strings.Repeat("─", dashes)+"╮")
}

func cardBottom(columns int, text string) string {
	if columns < 10 {
		return rule.paint(strings.Repeat("─", max(columns, 1)))
	}
	if strings.TrimSpace(text) == "" {
		return rule.paint("╰" + strings.Repeat("─", max(columns-2, 0)) + "╯")
	}
	text = " " + shorten(text, max(columns-6, 1)) + " "
	dashes := max(columns-3-textWidth(text), 0)
	return rule.paint("╰─") + dim.paint(text) + rule.paint(strings.Repeat("─", dashes)+"╯")
}
