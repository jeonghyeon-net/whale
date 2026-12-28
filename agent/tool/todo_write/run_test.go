package todo_write

import (
	"strings"
	"testing"
)

func TestTodosAreCounted(t *testing.T) {
	list := `{"todos":[{"content":"a","status":"completed"},{"content":"b","status":"in_progress"},{"content":"c","status":"pending"}]}`
	text, err := Tool{}.Run(t.Context(), []byte(list))
	if err != nil || text != "Updated todo list: 1 pending, 1 in progress, 1 completed." {
		t.Fatal(text, err)
	}
}

func TestBrokenTodosAreRefused(t *testing.T) {
	list := `{"todos":[{"content":" ","status":"pending"},{"content":"b","status":"done"},{"content":"b","status":"pending"}]}`
	_, err := Tool{}.Run(t.Context(), []byte(list))
	for _, want := range []string{"todos[0].content", "todos[1].status", "todos[2].content duplicates"} {
		requireMention(t, err, want)
	}
}

func requireMention(t *testing.T, err error, want string) {
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want %q", err, want)
	}
}

func TestParametersAreValid(t *testing.T) {
	if !(Tool{}).Parameters().IsValid() {
		t.Fatal(Tool{}.Parameters())
	}
}
