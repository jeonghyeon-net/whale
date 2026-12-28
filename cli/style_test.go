package main

import "testing"

func TestNoColorDisablesStyles(t *testing.T) {
	previous := colorEnabled
	colorEnabled = false
	defer func() { colorEnabled = previous }()
	if got := accent.paint("whale"); got != "whale" {
		t.Fatalf("got %q", got)
	}
}
