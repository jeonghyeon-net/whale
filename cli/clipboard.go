package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"os/exec"
	"slices"
	"strings"
	"time"
)

const clipboardTimeout = 2 * time.Second

func readClipboardImage() ([]byte, error) {
	return readClipboardImageContext(context.Background())
}

func readClipboardImageContext(ctx context.Context) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	image, err := firstOutputContext(ctx, [][]string{
		{"wl-paste", "--no-newline", "--type", "image/png"},
		{"xclip", "-selection", "clipboard", "-target", "image/png", "-out"},
	})
	if err != nil || len(image) == 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return readMacImageContext(ctx)
	}
	return image, nil
}

func firstOutput(commands [][]string) (output []byte, err error) {
	return firstOutputContext(context.Background(), commands)
}

func firstOutputContext(ctx context.Context, commands [][]string) (output []byte, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var problems []error
	err = exec.ErrNotFound
	for at := 0; err != nil && at < len(commands); at++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		attempt, cancel := context.WithTimeout(ctx, clipboardTimeout)
		output, err = exec.CommandContext(attempt, commands[at][0], commands[at][1:]...).Output()
		cancel()
		problems = append(problems, err)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	if !slices.ContainsFunc(problems, isNotMissing) {
		return nil, errNoClipboard
	}
	return output, err
}

var errNoClipboard = errors.New("no clipboard program")

func isNotMissing(err error) bool { return !errors.Is(err, exec.ErrNotFound) }

func readMacImage() ([]byte, error) {
	return readMacImageContext(context.Background())
}

func readMacImageContext(ctx context.Context) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	attempt, cancel := context.WithTimeout(ctx, clipboardTimeout)
	defer cancel()
	output, err := exec.CommandContext(attempt, "osascript", "-e", "get the clipboard as «class PNGf»").Output()
	if err != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, errors.New(say.clipboardNoImage)
	}
	digits, isImage := bytes.CutPrefix(bytes.TrimSpace(output), []byte("«data PNGf"))
	if !isImage {
		return nil, errors.New(say.clipboardNoImage)
	}
	return hex.DecodeString(strings.TrimSuffix(string(digits), "»"))
}

func readClipboardText() (string, error) {
	return readClipboardTextContext(context.Background())
}

func readClipboardTextContext(ctx context.Context) (string, error) {
	text, err := firstOutputContext(ctx, [][]string{{"wl-paste", "--no-newline"}, {"xclip", "-selection", "clipboard", "-out"}, {"pbpaste"}})
	return string(text), err
}

func writeClipboard(text string) error {
	return writeClipboardContext(context.Background(), text)
}

func writeClipboardContext(ctx context.Context, text string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	err := errors.New(say.clipboardMissing)
	writers := [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"pbcopy"}}
	for at := 0; err != nil && at < len(writers); at++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		attempt, cancel := context.WithTimeout(ctx, clipboardTimeout)
		command := exec.CommandContext(attempt, writers[at][0], writers[at][1:]...)
		command.Stdin = strings.NewReader(text)
		err = command.Run()
		cancel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	if err != nil {
		return errors.New(say.clipboardWriteFailed)
	}
	return nil
}
