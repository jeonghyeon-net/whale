package memory

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"syscall"
)

const cutNotice = "\n(The index is cut here. Read MEMORY.md for the rest, and shorten it.)"

func readIndex(path string, maxBytes int) string {
	text, err := readStart(path, maxBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return "MEMORY.md does not exist yet."
	}
	if err != nil {
		return fmt.Sprintf("MEMORY.md cannot be read: %v", err)
	}
	if text == "" {
		return "MEMORY.md is empty."
	}
	return "<memory_index>\n" + text + "\n</memory_index>"
}

func readStart(path string, maxBytes int) (string, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("it is not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(maxBytes)+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxBytes {
		return clean(data[:maxBytes]) + cutNotice, nil
	}
	return clean(data), nil
}

func clean(data []byte) string {
	text := strings.ToValidUTF8(strings.ReplaceAll(string(data), "\x00", ""), "\uFFFD")
	return strings.TrimSpace(strings.ReplaceAll(text, "</memory_index>", `<\/memory_index>`))
}
