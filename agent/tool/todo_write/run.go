package todo_write

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

type Status string

const (
	Pending    Status = "pending"
	InProgress Status = "in_progress"
	Completed  Status = "completed"
)

type Todo struct {
	Content string `json:"content"`
	Status  Status `json:"status"`
}

func (Tool) Run(_ context.Context, arguments jsontext.Value) (string, error) {
	todos, err := Parse(arguments)
	if err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	counts := map[Status]int{}
	for _, todo := range todos {
		counts[todo.Status]++
	}
	return fmt.Sprintf("Updated todo list: %d pending, %d in progress, %d completed.", counts[Pending], counts[InProgress], counts[Completed]), nil
}

func Parse(arguments jsontext.Value) ([]Todo, error) {
	var parsed struct {
		Todos []Todo `json:"todos"`
	}
	err := json.Unmarshal(arguments, &parsed)
	if err == nil && parsed.Todos == nil {
		err = errors.New("todos is required")
	}
	seen := map[string]bool{}
	for index, todo := range parsed.Todos {
		err = errors.Join(err, todo.problem(index, seen[todo.Content]))
		seen[todo.Content] = true
	}
	return parsed.Todos, err
}

func (t Todo) problem(index int, isRepeated bool) error {
	switch {
	case strings.TrimSpace(t.Content) == "":
		return fmt.Errorf("todos[%d].content must be a non-empty string", index)
	case isRepeated:
		return fmt.Errorf("todos[%d].content duplicates %q", index, t.Content)
	case t.Status != Pending && t.Status != InProgress && t.Status != Completed:
		return fmt.Errorf("todos[%d].status must be pending, in_progress or completed", index)
	}
	return nil
}
