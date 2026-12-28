package mcp

import (
	"encoding/json/jsontext"
	"os"
	"regexp"
	"slices"
)

type expandedText string

var variablePattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(:-([^}]*))?\}`)

func (t *expandedText) UnmarshalText(text []byte) error {
	*t = expandedText(variablePattern.ReplaceAllStringFunc(string(text), expandVariable))
	return nil
}

func expandVariable(reference string) string {
	parts := variablePattern.FindStringSubmatch(reference)
	name, fallback := parts[1], parts[2]
	if value, isSet := os.LookupEnv(name); isSet {
		return value
	}
	if fallback != "" {
		return parts[3]
	}
	return reference
}

func unsetVariables(settings jsontext.Value) []string {
	references := variablePattern.FindAllString(string(settings), -1)
	return slices.DeleteFunc(references, func(reference string) bool { return expandVariable(reference) != reference })
}
