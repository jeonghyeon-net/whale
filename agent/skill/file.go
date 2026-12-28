package skill

import (
	"errors"
	"io"
	"os"
	"strings"
	"syscall"
)

const fileName = "SKILL.md"

func readText(path string, maxBytes int) (text string, isCut bool, err error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", false, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", false, err
	}
	if !info.Mode().IsRegular() {
		return "", false, errors.New("not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(maxBytes)+1))
	if err != nil {
		return "", false, err
	}
	isCut = len(data) > maxBytes
	text = strings.ToValidUTF8(string(data[:min(len(data), maxBytes)]), "\uFFFD")
	if strings.Contains(text, "\x00") {
		return "", false, errors.New("not a text file")
	}
	return strings.ReplaceAll(text, "\r\n", "\n"), isCut, nil
}
