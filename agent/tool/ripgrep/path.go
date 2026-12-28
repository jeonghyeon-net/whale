package ripgrep

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var resolved = sync.OnceValue(resolve)

func Path() string { return resolved() }

func Available() bool { return Path() != "" }

func resolve() string {
	var candidates []string
	if found, err := exec.LookPath("rg"); err == nil {
		candidates = append(candidates, found)
	}
	candidates = append(candidates, fromMiseConfigs()...)
	candidates = append(candidates, fromMiseInstalls()...)
	candidates = append(candidates,
		"/opt/homebrew/bin/rg",
		"/usr/local/bin/rg",
		"/usr/bin/rg",
		"/home/linuxbrew/.linuxbrew/bin/rg",
	)
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates,
			filepath.Join(home, ".cargo/bin/rg"),
			filepath.Join(home, ".local/bin/rg"),
		)
	}
	for _, candidate := range candidates {
		if works(candidate) {
			return candidate
		}
	}
	return ""
}

func works(candidate string) bool {
	if candidate == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, candidate, "--version")
	command.Dir = os.TempDir()
	return command.Run() == nil
}

func fromMiseConfigs() []string {
	mise, err := exec.LookPath("mise")
	if err != nil {
		return nil
	}
	var starts []string
	if working, err := os.Getwd(); err == nil {
		starts = append(starts, working)
	}
	if executable, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(executable))
	}
	var found []string
	for _, start := range starts {
		for dir := filepath.Clean(start); ; dir = filepath.Dir(dir) {
			for _, name := range []string{"mise.toml", ".mise.toml"} {
				data, err := os.ReadFile(filepath.Join(dir, name))
				if err == nil && strings.Contains(string(data), "ripgrep") {
					ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
					command := exec.CommandContext(ctx, mise, "which", "rg")
					command.Dir = dir
					output, err := command.Output()
					cancel()
					if err == nil {
						found = append(found, strings.TrimSpace(string(output)))
					}
				}
			}
			if parent := filepath.Dir(dir); parent == dir {
				break
			}
		}
	}
	return found
}

func fromMiseInstalls() []string {
	var roots []string
	if configured := os.Getenv("MISE_DATA_DIR"); configured != "" {
		roots = append(roots, configured)
	}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots,
			filepath.Join(home, ".local/share/mise"),
			filepath.Join(home, "Library/Application Support/mise"),
		)
	}
	var found []string
	for _, root := range roots {
		for _, pattern := range []string{
			filepath.Join(root, "installs/ripgrep/*/*/rg"),
			filepath.Join(root, "installs/ripgrep/*/bin/rg"),
		} {
			matches, _ := filepath.Glob(pattern)
			found = append(found, matches...)
		}
	}
	return found
}
