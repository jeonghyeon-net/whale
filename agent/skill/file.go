package skill

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"syscall"
)

const fileName = "SKILL.md"

var (
	errNoFrontmatter = errors.New("the file has no complete frontmatter")
	errNotText       = errors.New("not a text file")
)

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

func readSummaryHeader(path string, maxBytes int) (string, error) {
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
		return "", errors.New("not a regular file")
	}
	if maxBytes < 0 {
		maxBytes = 0
	}
	limited := io.LimitReader(file, int64(maxBytes))
	buffer := make([]byte, 4<<10)
	raw := make([]byte, 0, min(maxBytes, len(buffer)))
	processed, scanned, headerStart := 0, 0, -1
	for {
		n, readErr := limited.Read(buffer)
		if n > 0 {
			raw = append(raw, buffer[:n]...)
		}
		final := readErr != nil
		for {
			if headerStart < 0 {
				nl := bytes.IndexByte(raw[scanned:], '\n')
				if nl < 0 {
					if final {
						if bytes.IndexByte(raw[processed:], 0) >= 0 {
							return "", errNotText
						}
						return "", errNoFrontmatter
					}
					scanned = len(raw)
					break
				}
				lineEnd := scanned + nl + 1
				line := raw[processed:lineEnd]
				if bytes.IndexByte(line, 0) >= 0 {
					return "", errNotText
				}
				if !openingLine(line) {
					return "", errNoFrontmatter
				}
				headerStart, processed, scanned = lineEnd, lineEnd, lineEnd
				continue
			}
			nl := bytes.IndexByte(raw[scanned:], '\n')
			if nl < 0 && !final {
				scanned = len(raw)
				break
			}
			lineEnd := len(raw)
			if nl >= 0 {
				lineEnd = scanned + nl + 1
			}
			if lineEnd == processed {
				return "", errNoFrontmatter
			}
			line := raw[processed:lineEnd]
			if bytes.IndexByte(line, 0) >= 0 {
				return "", errNotText
			}
			if processed > headerStart && closingLine(line) {
				header := string(raw[headerStart:processed])
				header = strings.ReplaceAll(header, "\r\n", "\n")
				header = strings.TrimSuffix(header, "\n")
				return strings.ToValidUTF8(header, "\uFFFD"), nil
			}
			processed, scanned = lineEnd, lineEnd
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return "", errNoFrontmatter
			}
			return "", readErr
		}
		if n == 0 {
			continue
		}
	}
}

func openingLine(line []byte) bool {
	if len(line) == 0 || line[len(line)-1] != '\n' {
		return false
	}
	line = line[:len(line)-1]
	if len(line) > 0 && line[len(line)-1] == '\r' {
		line = line[:len(line)-1]
	}
	line = bytes.TrimPrefix(line, []byte("\xef\xbb\xbf"))
	if !bytes.HasPrefix(line, []byte("---")) {
		return false
	}
	return onlySpaces(line[3:])
}

func closingLine(line []byte) bool {
	if len(line) > 0 && line[len(line)-1] == '\n' {
		line = line[:len(line)-1]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
	}
	if !bytes.HasPrefix(line, []byte("---")) {
		return false
	}
	return onlySpaces(line[3:])
}

func onlySpaces(line []byte) bool {
	for _, letter := range line {
		if letter != ' ' && letter != '\t' {
			return false
		}
	}
	return true
}
