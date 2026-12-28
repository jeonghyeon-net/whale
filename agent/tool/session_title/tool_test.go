package session_title

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
)

type fakeSetter struct {
	title string
	err   error
}

func (f *fakeSetter) SetTitle(title string) error {
	f.title = title
	return f.err
}

func runTool(t *testing.T, tool Tool, title string) (string, error) {
	t.Helper()
	data, err := json.Marshal(map[string]any{"title": title})
	if err != nil {
		t.Fatal(err)
	}
	return tool.Run(context.Background(), jsontext.Value(data))
}

func TestSessionTitleToolNormalizesAndSaves(t *testing.T) {
	setter := &fakeSetter{}
	text, err := runTool(t, Tool{Sessions: setter}, "  Whale-chan   세션 제목\n")
	if err != nil {
		t.Fatal(err)
	}
	if setter.title != "Whale-chan 세션 제목" || !strings.Contains(text, setter.title) {
		t.Fatalf("saved %q, returned %q", setter.title, text)
	}
}

func TestSessionTitleToolRejectsBadTitles(t *testing.T) {
	setter := &fakeSetter{}
	for _, title := range []string{"   ", "\n\t", strings.Repeat("x", 81)} {
		if _, err := runTool(t, Tool{Sessions: setter}, title); err == nil {
			t.Fatalf("title %q was accepted", title)
		}
	}
	setter.err = errors.New("disk full")
	if _, err := runTool(t, Tool{Sessions: setter}, "valid title"); err == nil {
		t.Fatal("setter error was ignored")
	}
}
