package main

import (
	"bufio"
	"os"
	"strings"
)

func readLines() <-chan string {
	lines := make(chan string)
	go sendLines(lines)
	return lines
}

func sendLines(lines chan<- string) {
	input := bufio.NewReader(os.Stdin)
	for {
		line, err := input.ReadString('\n')
		if line = strings.TrimSpace(line); line != "" {
			lines <- line
		}
		if err != nil {
			close(lines)
			return
		}
	}
}
