package hooks

import (
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

func settingsFile(t testing.TB, dir, text string) string {
	t.Helper()
	folder := filepath.Join(dir, ".whale")
	if err := os.MkdirAll(folder, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, "hooks.json")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestProjectTrustAndReload(t *testing.T) {
	t.Setenv("WHALE_HOOK_ACTIVE", "")
	home, project := t.TempDir(), t.TempDir()
	manager, err := Open(home, project)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	r, err := manager.Current()
	if err != nil || r == nil {
		t.Fatalf("empty current: %p %v", r, err)
	}
	settingsFile(t, home, `[{"event":"Stop","command":"echo user >> order"}]`)
	const local = `[{"event":"Stop","command":"echo project >> order"}]`
	settingsFile(t, project, local)
	check := func(want int) {
		t.Helper()
		updated, err := manager.Current()
		if err != nil || updated != r || len(updated.lookup(Stop)) != want {
			t.Fatalf("current %p: %v, want %p with %d hooks", updated, err, r, want)
		}
	}
	check(1)
	if status, err := Inspect(home, project); err != nil || !status.ProjectPresent || status.Trusted {
		t.Fatalf("status: %+v %v", status, err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(project, alias); err != nil {
		t.Fatal(err)
	}
	if err := Trust(home, alias); err != nil {
		t.Fatal(err)
	}
	check(2)
	if err := r.Run(t.Context(), Payload{Event: Stop}); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(project, "order")); err != nil || string(data) != "user\nproject\n" {
		t.Fatalf("order %s %v", data, err)
	}
	other := t.TempDir()
	settingsFile(t, other, local)
	if status, err := Inspect(home, other); err != nil || status.Trusted {
		t.Fatalf("trust crossed projects: %+v %v", status, err)
	}
	settingsFile(t, project, local+" ")
	if updated, err := manager.Current(); err == nil || updated != nil {
		t.Fatalf("modified content trusted: %p %v", updated, err)
	}
	if err := Trust(home, project); err != nil {
		t.Fatal(err)
	}
	check(2)
	settingsFile(t, project, `[invalid`)
	if err := Trust(home, project); err == nil {
		t.Fatal("invalid project trusted")
	}
	if err := Revoke(home, alias); err != nil {
		t.Fatal(err)
	}
	check(1)
}

func TestBadReloadBlocksUntilRepaired(t *testing.T) {
	t.Setenv("WHALE_HOOK_ACTIVE", "")
	home := t.TempDir()
	settingsFile(t, home, `[{"event":"Stop","command":"true"}]`)
	m, err := Open(home, home)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := Trust(home, home); err == nil {
		t.Fatal("home trusted as a project")
	}
	r, err := m.Current()
	if err != nil || len(r.lookup(Stop)) != 1 {
		t.Fatalf("home config: %v", err)
	}
	settingsFile(t, home, "[")
	for range 2 {
		if r, err := m.Current(); err == nil || r != nil {
			t.Fatal("stale settings used")
		}
	}
	settingsFile(t, home, `[{"event":"PreToolUse","command":"true"}]`)
	if next, err := m.Current(); err != nil || next != r || !next.Has(PreToolUse) || next.Has(Stop) {
		t.Fatalf("recovery failed: %v", err)
	}
	settingsFile(t, home, `[]`)
	if _, err := m.Current(); err != nil || r.Has(PreToolUse) {
		t.Fatal("empty update not applied")
	}
}

func TestApprovedWorkingDirectoryIsPinned(t *testing.T) {
	t.Setenv("WHALE_HOOK_ACTIVE", "")
	home, project, other := t.TempDir(), t.TempDir(), t.TempDir()
	settingsFile(t, project, `[{"event":"Stop","command":"touch ran"}]`)
	alias := filepath.Join(t.TempDir(), "project")
	if err := os.Symlink(project, alias); err != nil {
		t.Fatal(err)
	}
	if err := Trust(home, alias); err != nil {
		t.Fatal(err)
	}
	m, err := Open(home, alias)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := os.Symlink(other, alias+".new"); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(alias+".new", alias); err != nil {
		t.Fatal(err)
	}
	r, err := m.Current()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(t.Context(), Payload{Event: Stop}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, "ran")); err != nil {
		t.Fatal("hook did not run in approved directory")
	}
	if _, err := os.Stat(filepath.Join(other, "ran")); !os.IsNotExist(err) {
		t.Fatal("followed a redirected launch path")
	}
}

func TestUntrustedSpecialFilesNotOpened(t *testing.T) {
	t.Setenv("WHALE_HOOK_ACTIVE", "")
	home, project := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(project, ".whale"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(project, ".whale", "hooks.json")
	if err := syscall.Mkfifo(path, 0600); err != nil {
		t.Fatal(err)
	}
	if r, err := Load(home, project); r != nil || err != nil {
		t.Fatal("untrusted project affected startup")
	}
	if err := Trust(home, project); err == nil {
		t.Fatal("accepted FIFO")
	}
	if _, err := Inspect(home, project); err == nil {
		t.Fatal("accepted FIFO")
	}
}

func TestReadsDoNotRecompileHooks(t *testing.T) {
	t.Setenv("WHALE_HOOK_ACTIVE", "")
	home, project := t.TempDir(), t.TempDir()
	global := settingsFile(t, home, config)
	local := settingsFile(t, project, config)
	if err := Trust(home, project); err != nil {
		t.Fatal(err)
	}
	m, err := Open(home, project)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	initial := m.runner.rules.Load()
	for _, path := range []string{global, local, m.paths.approval} {
		if _, err := os.ReadFile(path); err != nil {
			t.Fatal(err)
		}
		if r, err := m.Current(); err != nil || r.rules.Load() != initial {
			t.Fatalf("rules changed after reading %s: %v", path, err)
		}
	}
}

func TestConcurrentReload(t *testing.T) {
	t.Setenv("WHALE_HOOK_ACTIVE", "")
	home := t.TempDir()
	const stop = `[{"event":"Stop","command":"true"}]`
	file := settingsFile(t, home, stop)
	m, err := Open(home, home)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 200 {
				r, err := m.Current()
				if err != nil {
					t.Error(err)
					return
				}
				if n := len(r.lookup(Stop)); n < 1 || n > 2 {
					t.Errorf("partial rules: %d", n)
					return
				}
			}
		})
	}
	for i := range 80 {
		text := stop
		if i%2 == 0 {
			text = `[{"event":"Stop","command":"true"},{"event":"Stop","command":"false"}]`
		}
		if err := os.WriteFile(file+".new", []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(file+".new", file); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
}

func BenchmarkManagerCurrent(b *testing.B) {
	for _, mode := range []string{"empty", "user", "project"} {
		b.Run(mode, func(b *testing.B) {
			b.Setenv("WHALE_HOOK_ACTIVE", "")
			home, project := b.TempDir(), b.TempDir()
			if mode != "empty" {
				settingsFile(b, home, config)
			}
			if mode == "project" {
				settingsFile(b, project, config)
				if err := Trust(home, project); err != nil {
					b.Fatal(err)
				}
			}
			m, err := Open(home, project)
			if err != nil {
				b.Fatal(err)
			}
			defer m.Close()
			b.ReportAllocs()
			for b.Loop() {
				if _, err := m.Current(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
