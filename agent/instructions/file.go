package instructions

import (
	"errors"
	"io"
	"os"
	"strings"
	"syscall"
)

func readText(path string, maxBytes int) (string, int, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", 0, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", 0, err
	}
	if !info.Mode().IsRegular() {
		return "", 0, errors.New("not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(maxBytes)))
	if err != nil {
		return "", 0, err
	}
	text := strings.ToValidUTF8(string(data), "\uFFFD")
	if strings.Contains(text, "\x00") {
		return "", 0, errors.New("not a text file")
	}
	if info.Size() > int64(maxBytes) {
		return text, int(info.Size()), nil
	}
	return text, len(text), nil
}
