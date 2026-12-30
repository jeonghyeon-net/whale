package main

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"time"
)

const (
	macNotice = "on run argv\ndisplay notification (item 2 of argv) with title (item 1 of argv)\nend run"
	maxNotice = 5 * time.Second
)

func showOnDesktop(terminal terminalKind, notice string) {
	command := desktopCommand(terminal, notice)
	if len(command) == 0 {
		return
	}
	ctx, stop := context.WithTimeout(context.Background(), maxNotice)
	defer stop()
	exec.CommandContext(ctx, command[0], command[1:]...).Run()
}

func desktopCommand(terminal terminalKind, notice string) []string {
	hasDesktop := os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
	switch {
	case runtime.GOOS == "darwin" && (terminal == appleTerminal || terminal == otherTerminal):
		return {"osascript", "-e", macNotice, mascotLabel(), notice}
	case runtime.GOOS == "linux" && hasDesktop && (terminal == otherTerminal || terminal == mintty):
		return {"notify-send", "-a", mascotLabel(), mascotLabel(), notice}
	}
	return nil
}
