package memory

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var arguments struct {
		Action      string `json:"action"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Type        string `json:"type"`
		Content     string `json:"content"`
		Query       string `json:"query"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if err := t.prepare(); err != nil {
		return "", err
	}
	switch arguments.Action {
	case "list":
		entries, err := t.entries()
		if err != nil {
			return "", err
		}
		if len(entries) == 0 {
			return "No memories saved yet.", nil
		}
		var lines []string
		for _, found := range entries {
			lines = append(lines, fmt.Sprintf("- %s [%s]: %s", found.name, found.kind, found.description))
		}
		return strings.Join(lines, "\n"), nil
	case "read":
		found, err := t.readEntry(arguments.Name)
		if err != nil {
			return "", err
		}
		return formatEntry(found), nil
	case "save":
		err := t.saveEntry(entry{name: arguments.Name, description: arguments.Description, kind: arguments.Type, content: arguments.Content})
		if err != nil {
			return "", err
		}
		name, _ := memoryName(arguments.Name)
		return "Saved memory " + name + ".", nil
	case "delete":
		if _, _, err := t.memoryPath(arguments.Name); err != nil {
			return "", err
		}
		if err := t.deleteEntry(arguments.Name); err != nil {
			return "", err
		}
		name, _ := memoryName(arguments.Name)
		return "Deleted memory " + name + ".", nil
	case "search":
		query := strings.ToLower(strings.TrimSpace(arguments.Query))
		if query == "" {
			return "", errors.New("query is required for search")
		}
		entries, err := t.entries()
		if err != nil {
			return "", err
		}
		var matches []string
		for _, found := range entries {
			haystack := strings.ToLower(found.name + "\n" + found.description + "\n" + found.kind + "\n" + found.content)
			if strings.Contains(haystack, query) {
				matches = append(matches, fmt.Sprintf("- %s [%s]: %s", found.name, found.kind, found.description))
			}
		}
		if len(matches) == 0 {
			return "No memories match " + strings.TrimSpace(arguments.Query) + ".", nil
		}
		return strings.Join(matches, "\n"), nil
	default:
		return "", errors.New("action must be list, read, save, delete, or search")
	}
}
