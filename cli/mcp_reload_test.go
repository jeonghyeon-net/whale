package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMCPConfigStampChangesWhenFilesChange(t *testing.T) {
	home, directory := t.TempDir(), t.TempDir()
	before := mcpConfigStamp(home, directory)
	global := filepath.Join(home, ".whale", "mcp.json")
	if err := os.MkdirAll(filepath.Dir(global), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(global, []byte(`{"mcpServers":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	after := mcpConfigStamp(home, directory)
	if before == after {
		t.Fatal("stamp did not change after creating mcp.json")
	}
	project := filepath.Join(directory, ".mcp.json")
	if err := os.WriteFile(project, []byte(`{"mcpServers":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if after == mcpConfigStamp(home, directory) {
		t.Fatal("stamp did not change after creating project .mcp.json")
	}
}
