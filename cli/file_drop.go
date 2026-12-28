package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type pathEntry struct {
	path string
	info os.FileInfo
}

func localFilePath(home, directory, text string) (string, os.FileInfo, bool) {
	raw := strings.TrimSpace(text)
	if raw == "" || strings.ContainsAny(raw, "\n\r") {
		return "", nil, false
	}
	raw = strings.Trim(raw, `"'`)
	if address, err := url.Parse(raw); err == nil && address.Scheme == "file" {
		if decoded, err := url.PathUnescape(address.Path); err == nil {
			raw = decoded
		} else {
			raw = address.Path
		}
	}
	raw = unescapePath(raw)
	path := resolve(home, directory, raw)
	info, err := os.Stat(path)
	if err != nil {
		return "", nil, false
	}
	return filepath.Clean(path), info, true
}

func unescapePath(raw string) string {
	var text strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\\' && i+1 < len(raw) {
			i++
		}
		text.WriteByte(raw[i])
	}
	return text.String()
}

func splitPathText(text string) []string {
	var tokens []string
	var current strings.Builder
	flush := func() {
		if current.Len() > 0 {
			tokens = append(tokens, current.String())
			current.Reset()
		}
	}
	var quote rune
	escaped := false
	for _, letter := range strings.TrimSpace(text) {
		switch {
		case escaped:
			current.WriteRune(letter)
			escaped = false
		case letter == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if letter == quote {
				quote = 0
			} else {
				current.WriteRune(letter)
			}
		case letter == '"' || letter == '\'':
			quote = letter
		case unicode.IsSpace(letter):
			flush()
		default:
			current.WriteRune(letter)
		}
	}
	flush()
	return tokens
}

func (c *chat) fileEntries(text string) []pathEntry {
	home, directory := c.launch.options.Home, c.launch.options.Directory
	if path, info, ok := localFilePath(home, directory, text); ok {
		return []pathEntry{{path, info}}
	}
	tokens := splitPathText(text)
	if len(tokens) < 2 {
		return nil
	}
	entries := make([]pathEntry, 0, len(tokens))
	for _, token := range tokens {
		path, info, ok := localFilePath(home, directory, token)
		if !ok {
			return nil
		}
		entries = append(entries, pathEntry{path, info})
	}
	return entries
}

func pathLike(text string) bool {
	trimmed := strings.TrimSpace(text)
	return strings.Contains(trimmed, "/") || strings.HasPrefix(trimmed, "~") || isImageFile(trimmed)
}

func isImageFile(path string) bool {
	for _, ending := range imageEndings {
		if strings.EqualFold(filepath.Ext(path), ending) {
			return true
		}
	}
	return false
}

func (c *chat) handlePaths(text string) bool {
	return c.handleEntries(c.fileEntries(text))
}

func (c *chat) handleEntries(entries []pathEntry) bool {
	if len(entries) == 0 {
		return false
	}
	var references []string
	changed := false
	for _, entry := range entries {
		if entry.info.Mode().IsRegular() && isImageFile(entry.path) {
			path := entry.path
			c.attachImageNamed(filepath.Base(path), func() ([]byte, error) { return os.ReadFile(path) }, nil)
			changed = true
			continue
		}
		references = append(references, reference(shortPath(c.launch.options.Home, entry.path), entry.info.IsDir()))
		changed = true
	}
	if len(references) > 0 {
		c.edit({name: keyText, text: strings.Join(references, " ") + " "})
	}
	return changed
}

func (c *chat) takePathInput() bool {
	text := c.editor.String()
	if !strings.HasSuffix(text, " ") && !strings.HasSuffix(text, "\t") {
		return false
	}
	trimmed := strings.TrimSpace(text)
	if !pathLike(trimmed) {
		return false
	}
	if entries := c.fileEntries(trimmed); len(entries) > 0 {
		c.editor.set("")
		return c.handleEntries(entries)
	}
	token, start, ok := trailingPathToken(text)
	if !ok || !pathLike(token) {
		return false
	}
	entries := c.fileEntries(token)
	if len(entries) == 0 {
		return false
	}
	c.editor.set(text[:start])
	return c.handleEntries(entries)
}

func trailingPathToken(text string) (token string, start int, ok bool) {
	trimmed := strings.TrimRightFunc(text, unicode.IsSpace)
	if trimmed == "" {
		return "", 0, false
	}
	var quote rune
	escaped := false
	start = 0
	for i, letter := range trimmed {
		switch {
		case escaped:
			escaped = false
		case letter == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if letter == quote {
				quote = 0
			}
		case letter == '"' || letter == '\'':
			quote = letter
		case unicode.IsSpace(letter):
			start = i + len(string(letter))
		}
	}
	if start >= len(trimmed) {
		return "", 0, false
	}
	return strings.TrimSpace(trimmed[start:]), start, true
}

func (c *chat) consumeSubmittedPath(text string) bool {
	if !pathLike(text) {
		return false
	}
	entries := c.fileEntries(text)
	if len(entries) == 0 {
		return false
	}
	c.editor.set("")
	return c.handleEntries(entries)
}

func (a *attachments) previewImage(name, label string, file session.File) {
	title := strings.Trim(name, "[]")
	if label != "" {
		title = label + " · " + title
	}
	lines := renderImagePreview(file.Data, title, 10)
	if len(lines) == 0 {
		return
	}
	if a.preview == nil {
		a.preview = map[string][]string{}
	}
	a.preview[name] = lines
}

func renderImagePreview(data []byte, title string, columns int) []string {
	decoded := decodePreview(data)
	if decoded == nil {
		return nil
	}
	bounds := decoded.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil
	}
	columns = max(columns, 1)
	rows := int(math.Round(float64(height) / float64(width) * float64(columns) / 2))
	rows = max(1, min(rows, max(8, min(columns, 16))))
	lines := []string{dim.paint(fmt.Sprintf("  %s  %d×%d", title, width, height))}
	for row := 0; row < rows; row++ {
		var painted strings.Builder
		painted.WriteString("  ")
		for column := 0; column < columns; column++ {
			top := sampledColor(decoded, bounds, column, row*2, columns, rows*2)
			bottom := sampledColor(decoded, bounds, column, row*2+1, columns, rows*2)
			fmt.Fprintf(&painted, "\x1b[38;5;%dm\x1b[48;5;%dm▀", color256(top), color256(bottom))
		}
		painted.WriteString("\x1b[0m")
		lines = append(lines, painted.String())
	}
	return lines
}

func decodePreview(data []byte) image.Image {
	if decoded, _, err := image.Decode(bytes.NewReader(data)); err == nil {
		return decoded
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, ffmpeg, "-v", "error", "-i", "pipe:0", "-frames:v", "1", "-f", "image2pipe", "-vcodec", "png", "pipe:1")
	command.Stdin = bytes.NewReader(data)
	converted, err := command.Output()
	if err != nil {
		return nil
	}
	decoded, _, err := image.Decode(bytes.NewReader(converted))
	if err != nil {
		return nil
	}
	return decoded
}

func sampledColor(picture image.Image, bounds image.Rectangle, column, row, columns, rows int) color.RGBA {
	x := bounds.Min.X + min(column*bounds.Dx()/columns+bounds.Dx()/(2*columns), bounds.Dx()-1)
	y := bounds.Min.Y + min(row*bounds.Dy()/rows+bounds.Dy()/(2*rows), bounds.Dy()-1)
	return color.RGBAModel.Convert(picture.At(x, y)).(color.RGBA)
}

func color256(value color.RGBA) int {
	red, green, blue := int(value.R)*5/255, int(value.G)*5/255, int(value.B)*5/255
	return 16 + 36*red + 6*green + blue
}

func (a *attachments) previewLines(text string, _ int) []string {
	if len(a.preview) == 0 {
		return nil
	}
	shown := map[string]bool{}
	for _, name := range placeholder.FindAllString(text, -1) {
		shown[name] = true
	}
	var lines []string
	for _, name := range a.order {
		if shown[name] {
			lines = append(lines, a.preview[name]...)
		}
	}
	return lines
}

func (f *feed) readImagePreview(call session.ToolCall) []string {
	path := argumentsOf(call)["file_path"]
	if path == "" {
		return nil
	}
	home, _ := os.UserHomeDir()
	resolved, info, ok := localFilePath(home, f.directory, path)
	if !ok || !info.Mode().IsRegular() {
		return nil
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return nil
	}
	return renderImagePreview(data, filepath.Base(resolved), 32)
}
