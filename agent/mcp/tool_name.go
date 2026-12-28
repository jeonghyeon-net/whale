package mcp

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

const (
	maxNameLength  = 64
	nameHashLength = 12
)

var invalidNameCharacter = regexp.MustCompile(`[^A-Za-z0-9_-]`)

func publicToolName(server serverName, tool string) string {
	joined := "mcp__" + string(server) + "__" + tool
	cleaned := invalidNameCharacter.ReplaceAllString(joined, "_")
	isAmbiguous := strings.Contains(string(server)+"_", "__")
	if cleaned == joined && len(cleaned) <= maxNameLength && !isAmbiguous {
		return cleaned
	}
	hash := sha256.Sum256([]byte(string(server) + "\x00" + tool))
	beginning := cleaned[:min(len(cleaned), maxNameLength-nameHashLength-1)]
	return beginning + "_" + hex.EncodeToString(hash[:])[:nameHashLength]
}
