package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/hooks"
)

func TestHookCommandsDoNotRunHooks(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	t.Setenv("WHALE_HOOK_ACTIVE", "")
	t.Setenv("HOME", home)
	t.Chdir(project)
	if err := os.Mkdir(".whale", 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(".whale", "hooks.json")
	if err := os.WriteFile(file, []byte(`[{"event":"SessionStart","command":"touch ran"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	check := func(trusted bool, args ...string) {
		t.Helper()
		if err := run(t.Context(), append([]string{"hooks"}, args...)); err != nil {
			t.Fatal(err)
		}
		status, err := hooks.Inspect(home, project)
		if err != nil || status.Trusted != trusted || !status.ProjectPresent || (len(status.Events) > 0) != trusted {
			t.Fatalf("%q: %+v, %v", args, status, err)
		}
	}
	check(false)
	check(false, "status")
	check(true, "trust")
	check(true, "status")
	check(false, "revoke")
	if err := run(t.Context(), []string{"hooks", "trust", "other"}); err == nil {
		t.Fatal("accepted an unexpected path")
	}
	if _, err := os.Stat("ran"); !os.IsNotExist(err) {
		t.Fatal("hook executed while inspecting configuration")
	}
}
