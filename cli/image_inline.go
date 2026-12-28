package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"math"
	"os"
	"strings"
)

const kittyChunk = 4096

func imageProtocol() string {
	term := strings.ToLower(os.Getenv("TERM"))
	program := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	lc := strings.ToLower(os.Getenv("LC_TERMINAL"))
	switch {
	case os.Getenv("KITTY_WINDOW_ID") != "" || strings.Contains(term, "kitty") ||
		program == "ghostty" || os.Getenv("GHOSTTY_RESOURCES_DIR") != "":
		return "kitty"
	case program == "iterm.app" || strings.Contains(lc, "iterm") || program == "wezterm" ||
		os.Getenv("WEZTERM_EXECUTABLE") != "" || program == "mintty":
		return "iterm"
	default:
		return ""
	}
}

func imageCells(width, height, maxColumns, maxRows int) (columns, rows int) {
	if width <= 0 || height <= 0 {
		return 1, 1
	}
	maxColumns, maxRows = max(maxColumns, 8), max(maxRows, 4)
	columns = maxColumns
	// Terminal character cells are about twice as tall as they are wide.
	rows = int(math.Round(float64(height) / float64(width) * float64(columns) / 2))
	rows = max(rows, 1)
	if rows > maxRows {
		rows = maxRows
		columns = int(math.Round(float64(width) / float64(height) * float64(rows) * 2))
		columns = max(8, min(columns, maxColumns))
	}
	return columns, rows
}

// inlineImageLines returns terminal-protocol lines that display the original
// image in supported terminals. Unsupported terminals receive no output.
func inlineImageLines(data []byte, maxColumns, maxRows int) []string {
	protocol := imageProtocol()
	if protocol == "" || len(data) == 0 {
		return nil
	}
	decoded := decodePreview(data)
	if decoded == nil {
		return nil
	}
	bounds := decoded.Bounds()
	columns, rows := imageCells(bounds.Dx(), bounds.Dy(), maxColumns, maxRows)
	switch protocol {
	case "iterm":
		if len(data)*4/3 > 1_000_000 {
			var encoded bytes.Buffer
			if err := png.Encode(&encoded, decoded); err != nil {
				return nil
			}
			data = encoded.Bytes()
		}
		return []string{itermImage(data, columns, rows)}
	case "kitty":
		encoded := data
		if !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
			var pngBytes bytes.Buffer
			if err := png.Encode(&pngBytes, decoded); err != nil {
				return nil
			}
			encoded = pngBytes.Bytes()
		}
		return []string{kittyImage(encoded, columns, rows) + "\r"}
	}
	return nil
}

func itermImage(data []byte, columns, rows int) string {
	encoded := base64.StdEncoding.EncodeToString(data)
	return fmt.Sprintf("\x1b]1337;File=inline=1;size=%d;width=%d;height=%d;preserveAspectRatio=1:%s\a", len(data), columns, rows, encoded)
}

func kittyImage(data []byte, columns, rows int) string {
	encoded := base64.StdEncoding.EncodeToString(data)
	var out strings.Builder
	for start := 0; start < len(encoded); start += kittyChunk {
		end := min(start+kittyChunk, len(encoded))
		more := 0
		if end < len(encoded) {
			more = 1
		}
		if start == 0 {
			fmt.Fprintf(&out, "\x1b_Ga=T,f=100,t=d,c=%d,r=%d,q=2,m=%d;%s\x1b\\", columns, rows, more, encoded[start:end])
		} else {
			fmt.Fprintf(&out, "\x1b_Gm=%d;%s\x1b\\", more, encoded[start:end])
		}
	}
	return out.String()
}
