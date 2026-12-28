package main

import "github.com/jeonghyeon-net/whale/agent"

var logo = []string{
	"   ▄▄▄▄▄▖  ▗▖▗▖",
	" ▟███████▙▄ ▜▛ ",
	" ▜█▘█████████▘ ",
	"  ▀▀▀▀▀▀▀▀▀▘   ",
}

func (f *feed) welcome(route agent.Route, directory string) {
	details := []string{"", bold.paint("whale"), dim.paint(route.String()), dim.paint(directory)}
	f.add(welcomeEntry, func(shown frame) []string { return beside(logo, details, shown.columns) })
}

func beside(picture, details []string, columns int) []string {
	lines := make([]string, len(picture))
	for index, part := range picture {
		lines[index] = accent.paint(part) + "  " + cut(details[index], max(columns-textWidth(part)-2, 1))
	}
	return lines
}
