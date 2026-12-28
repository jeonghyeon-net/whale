package opencode

import "cmp"

type tokenLimit struct {
	Context int `json:"context"`
	Input   int `json:"input"`
	Output  int `json:"output"`
}

func (l tokenLimit) withRoomForInput() tokenLimit {
	input := cmp.Or(l.Input, l.Context)
	output := min(l.Output, l.Context/4)
	return {Context: min(l.Context, input+output), Input: input, Output: output}
}

func (l tokenLimit) usable() int { return l.Context - l.Output }

func compareUsable(a, b tokenLimit) int { return cmp.Compare(a.usable(), b.usable()) }
