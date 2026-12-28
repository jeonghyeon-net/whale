package main

import (
	"fmt"
	"os"
	"strings"
)

func defaultTerminalTitle() string {
	if name := cleanTerminalTitle(tr("app_name")); name != "" {
		return name
	}
	return "whale"
}

func terminalWindowTitle(sessionTitle string) string {
	return cleanTerminalTitle(sessionTitle)
}

func cleanTerminalTitle(text string) string {
	cleaned := strings.Map(func(letter rune) rune {
		if letter < 0x20 || letter == 0x7f {
			return ' '
		}
		return letter
	}, text)
	return strings.Join(strings.Fields(cleaned), " ")
}

func terminalTitleSequence(title string) string {
	return "\x1b]2;" + cleanTerminalTitle(title) + "\x07"
}

func (c *chat) writeTerminalTitle(title string) {
	if !isTerminal(os.Stdout) {
		return
	}
	output := c.display.output
	if output == nil {
		output = os.Stdout
	}
	fmt.Fprint(output, terminalTitleSequence(title))
}
