package mcp

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func settingsOf(mode, extra string) string {
	return fmt.Sprintf(`{"command":%q,"env":{"FAKE_MCP_SERVER":%q}%s}`, os.Args[0], mode, extra)
}

func writeSettings(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "mcp.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func open(t *testing.T, servers string) *Servers {
	t.Helper()
	opened := Open(context.Background(), t.TempDir(), 1000, writeSettings(t, `{"mcpServers":{`+servers+`}}`))
	t.Cleanup(opened.Close)
	return opened
}

func openFake(t *testing.T, extra string) *Servers {
	t.Helper()
	opened := open(t, `"fake":`+settingsOf("sessions", extra))
	wantNoProblem(t, opened)
	return opened
}

func wantNoProblem(t *testing.T, opened *Servers) {
	t.Helper()
	if len(opened.Problems()) != 0 {
		t.Fatal(opened.Problems())
	}
}

func (s *Servers) find(t *testing.T, name string) *Tool {
	t.Helper()
	found := slices.IndexFunc(s.Tools(), func(tool *Tool) bool { return tool.definition.Name == name })
	if found < 0 {
		t.Fatalf("no tool %s", name)
	}
	return s.Tools()[found]
}

func (s *Servers) mustRun(t *testing.T, name, arguments string) string {
	t.Helper()
	text, err := s.find(t, name).Run(t.Context(), jsontext.Value(arguments))
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func (s *Servers) mustFail(t *testing.T, name, arguments, want string) {
	t.Helper()
	text, err := s.find(t, name).Run(t.Context(), jsontext.Value(arguments))
	if err == nil {
		t.Fatalf("got %q, want an error", text)
	}
	wantContains(t, err.Error(), want)
}

func wantContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Fatalf("got %.500q, want it to contain %q", text, want)
	}
}

func wantText(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("got %.500q, want %q", got, want)
	}
}

func eventually(t *testing.T, what string, isTrue func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !isTrue(); time.Sleep(10 * time.Millisecond) {
		wantBefore(t, end, what)
	}
}

func wantBefore(t *testing.T, end time.Time, what string) {
	t.Helper()
	if time.Now().After(end) {
		t.Fatal("never happened: " + what)
	}
}
