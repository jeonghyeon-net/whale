package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/jeonghyeon-net/whale/agent"
)

func chat(ctx context.Context, home string, arguments []string) error {
	options, err := readChatOptions(home, arguments)
	if err != nil {
		return err
	}
	screen := newScreen()
	lead, err := options.start(ctx, home, screen)
	if err != nil {
		return err
	}
	for _, problem := range lead.Problems() {
		screen.note(problem.Error())
	}
	if options.firstMessage != "" {
		lead.Send({Text: options.firstMessage})
	}
	talk(ctx, lead, screen)
	return lead.Close()
}

func talk(ctx context.Context, lead *agent.Agent, screen *screen) {
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	lines := readLines()
	for lines != nil || lead.IsAnyoneBusy() {
		select {
		case line, isOpen := <-lines:
			lines = sendLine(lead, lines, line, isOpen)
		case <-screen.turnEnded:
			lead.Wait(ctx)
		case <-interrupts:
			if !lead.IsRunning() {
				return
			}
			lead.Interrupt()
		}
	}
}

func sendLine(lead *agent.Agent, lines <-chan string, line string, isOpen bool) <-chan string {
	if !isOpen {
		return nil
	}
	lead.Send({Text: line})
	return lines
}
