package main

import (
	_ "embed"

	"github.com/jeonghyeon-net/whale/agent"
)

//go:embed assets/whale-chan.png
var whaleChanImage []byte

func (f *feed) welcome(route agent.Route, directory string) {
	_ = route
	_ = directory
	f.add(welcomeEntry, func(shown frame) []string {
		return inlineImageLines(whaleChanImage, min(28, max(shown.columns-8, 12)), 20)
	})
}
