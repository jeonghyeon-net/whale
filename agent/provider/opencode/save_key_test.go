package opencode

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func TestSaveKeyKeepsConcurrentSaves(t *testing.T) {
	path := filepath.Join(t.TempDir(), "opencode.json")
	names := []loop.AccountName{"a", "b", "c", "d", "e", "f", "g", "h"}
	var group sync.WaitGroup
	for _, name := range names {
		group.Go(func() {
			if err := SaveKey(path, name, "key-"+string(name)); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	provider, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[loop.AccountName]bool{}
	for _, account := range provider.accounts {
		seen[account.Name] = true
	}
	for _, name := range names {
		if !seen[name] {
			t.Fatalf("%s is missing: %v", name, seen)
		}
	}
}
