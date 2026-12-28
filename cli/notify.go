package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func (c *chat) queueTurnNotification(started time.Time, err error) {
	if c.isClosed || !c.launch.notifications {
		return
	}
	worked := time.Duration(0)
	if !started.IsZero() {
		worked = time.Since(started)
	}
	c.notifies = append(c.notifies, turnNotificationMessage(worked, err))
}

func turnNotificationMessage(worked time.Duration, err error) string {
	if err != nil {
		return trf("notif_help_fmt", shorten(clean(err.Error()), 80))
	}
	rounded := worked.Round(time.Second)
	body := tr("notif_finished_quick")
	if rounded >= time.Second {
		body = trf("notif_finished_fmt", humanDuration(worked))
	}
	if flavor := pickOne(trLines("notif_flavors")); flavor != "" {
		body += " · " + flavor
	}
	return body
}

func cleanNotificationText(text string) string {
	cleaned := strings.Map(func(letter rune) rune {
		if letter < 0x20 || letter == 0x7f {
			return ' '
		}
		return letter
	}, text)
	return strings.Join(strings.Fields(cleaned), " ")
}

func (c *chat) sendNotifications(messages []string) {
	for _, message := range messages {
		message = cleanNotificationText(message)
		if message == "" {
			continue
		}
		if sequence := terminalNotificationSequence(message); sequence != "" && isTerminal(os.Stdout) {
			output := c.display.output
			if output == nil {
				output = os.Stdout
			}
			fmt.Fprint(output, sequence)
		}
		if command, args, ok := desktopNotificationCommand(message); ok {
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = exec.CommandContext(ctx, command, args...).Run()
			}()
		}
	}
}

func terminalNotificationSequence(message string) string {
	message = cleanNotificationText(message)
	switch {
	case isAppleTerminal():
		return ""
	case isGhostty() || isWezTerm():
		return "\x1b]777;notify;" + mascot() + ";" + message + "\x07"
	case isKitty():
		return "\x1b]99;i=whale:d=0;" + mascot() + "\x1b\\" +
			"\x1b]99;i=whale:d=1:p=body;" + message + "\x1b\\"
	default:
		return "\x1b]9;" + message + "\x07"
	}
}

func isAppleTerminal() bool {
	return strings.EqualFold(os.Getenv("TERM_PROGRAM"), "Apple_Terminal")
}

func isWezTerm() bool {
	return os.Getenv("WEZTERM_EXECUTABLE") != "" || strings.EqualFold(os.Getenv("TERM_PROGRAM"), "WezTerm")
}

func isGhostty() bool {
	return os.Getenv("GHOSTTY_RESOURCES_DIR") != "" || strings.EqualFold(os.Getenv("TERM_PROGRAM"), "ghostty")
}

func isKitty() bool {
	return os.Getenv("KITTY_WINDOW_ID") != "" || strings.EqualFold(os.Getenv("TERM"), "xterm-kitty")
}

func desktopNotificationCommand(message string) (string, []string, bool) {
	message = cleanNotificationText(message)
	switch runtime.GOOS {
	case "darwin":
		if !isAppleTerminal() && os.Getenv("TERM_PROGRAM") != "" {
			return "", nil, false
		}
		binary, err := exec.LookPath("osascript")
		if err != nil {
			return "", nil, false
		}
		script := "on run argv\ndisplay notification (item 2 of argv) with title (item 1 of argv)\nend run"
		return binary, []string{"-e", script, mascot(), message}, true
	case "linux":
		if isWezTerm() || isGhostty() {
			return "", nil, false
		}
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return "", nil, false
		}
		binary, err := exec.LookPath("notify-send")
		if err != nil {
			return "", nil, false
		}
		return binary, []string{"-a", mascot(), mascot(), message}, true
	default:
		return "", nil, false
	}
}
