package mcp

import "strings"

func limitText(text string, maxBytes int) string {
	if len(text) <= maxBytes {
		return text
	}
	beginning := strings.ToValidUTF8(text[:maxBytes], "")
	path, err := saveOutput(text)
	if err != nil {
		return beginning + "\n[output cut; only the beginning is shown. The full output could not be saved: " + err.Error() + "]"
	}
	return beginning + "\n[output cut; only the beginning is shown. Full output: " + path + "]"
}
