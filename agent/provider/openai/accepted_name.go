package openai

import (
	"crypto/sha256"
	"fmt"
	"regexp"
)

var acceptedPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func acceptedName(name string) string {
	if name == "" || acceptedPattern.MatchString(name) {
		return name
	}
	hash := sha256.Sum256([]byte(name))
	return fmt.Sprintf("renamed_%x", hash[:16])
}
