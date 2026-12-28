package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"os/exec"
	"strings"
)

var errNoImage = errors.New("there is no image in the clipboard")

func readClipboardImage() ([]byte, error) {
	image, err := firstOutput([][]string{
		{"wl-paste", "--no-newline", "--type", "image/png"},
		{"xclip", "-selection", "clipboard", "-target", "image/png", "-out"},
	})
	if err != nil || len(image) == 0 {
		return readMacImage()
	}
	return image, nil
}

func firstOutput(commands [][]string) (output []byte, err error) {
	err = errors.New("the clipboard cannot be read; install wl-clipboard or xclip")
	for at := 0; err != nil && at < len(commands); at++ {
		output, err = exec.Command(commands[at][0], commands[at][1:]...).Output()
	}
	return output, err
}

func readMacImage() ([]byte, error) {
	output, err := exec.Command("osascript", "-e", "get the clipboard as «class PNGf»").Output()
	if err != nil {
		return nil, errNoImage
	}
	digits, isImage := bytes.CutPrefix(bytes.TrimSpace(output), []byte("«data PNGf"))
	if !isImage {
		return nil, errNoImage
	}
	return hex.DecodeString(strings.TrimSuffix(string(digits), "»"))
}

func readClipboardText() (string, error) {
	text, err := firstOutput([][]string{{"wl-paste", "--no-newline"}, {"xclip", "-selection", "clipboard", "-out"}, {"pbpaste"}})
	return string(text), err
}

func writeClipboard(text string) error {
	err := errors.New("no clipboard")
	writers := [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"pbcopy"}}
	for at := 0; err != nil && at < len(writers); at++ {
		command := exec.Command(writers[at][0], writers[at][1:]...)
		command.Stdin = strings.NewReader(text)
		err = command.Run()
	}
	if err != nil {
		return errors.New("the clipboard cannot be written; install wl-clipboard or xclip")
	}
	return nil
}
