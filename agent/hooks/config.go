package hooks

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"syscall"
)

// Manager reloads the team's rules at event boundaries. Workers, process slots
// and the warning handler belong to the same Runner for its entire lifetime.
type Manager struct {
	mu      sync.Mutex
	paths   configPaths
	runner  *Runner
	last    revision
	invalid error
	active  bool
}

type configPaths struct {
	root, global, approval, project string
}

// Include device, inode and ctime to catch same-size atomic replacements and
// edits with preserved mtime. Never probe unapproved project files here.
type revision struct{ global, approval, project syscall.Stat_t }

func (p configPaths) revision() (rev revision, err error) {
	if err = stamp(p.global, &rev.global); err == nil && p.approval != "" {
		if err = stamp(p.approval, &rev.approval); err == nil && rev.approval.Mode != 0 {
			err = stamp(p.project, &rev.project)
		}
	}
	return rev, err
}

func stamp(path string, s *syscall.Stat_t) error {
	err := syscall.Lstat(path, s)
	if err == syscall.ENOENT {
		*s = syscall.Stat_t{}
		return nil
	}
	if err != nil {
		return &os.PathError{Op: "lstat", Path: path, Err: err}
	}
	if s.Mode&syscall.S_IFMT != syscall.S_IFREG {
		return fmt.Errorf("%s: expected a regular file, not a symlink or device", path)
	}
	clearAccessTime(s) // Reading a file must not itself trigger a reload.
	return nil
}

// Open validates the initial configuration. An empty configuration still gets
// a manager so the first hook added during a session takes effect immediately.
func Open(home, cwd string) (*Manager, error) {
	if home == "" || os.Getenv("WHALE_HOOK_ACTIVE") == "1" {
		return nil, nil
	}
	paths, err := pathsFor(home, cwd)
	if err != nil {
		return nil, err
	}
	// Bind the command's working directory to the same canonical path that
	// was approved, even if the launch path is a symlink later redirected.
	m := &Manager{paths: paths, runner: newRunner(paths.root)}
	m.runner.displayCWD = cwd
	if _, err = m.Current(); err != nil {
		return nil, err
	}
	return m, nil
}

// Load returns a one-shot snapshot, or nil when no hooks are configured.
func Load(home, cwd string) (*Runner, error) {
	m, err := Open(home, cwd)
	if err != nil || m == nil || !m.active {
		return nil, err
	}
	return m.runner, nil
}

func (m *Manager) Close() {
	if m != nil {
		m.runner.Close()
	}
}

// Current never falls back to stale rules after a failed reload. A corrected
// file takes effect on the next event, without restarting whale.
func (m *Manager) Current() (*Runner, error) {
	if m == nil {
		return nil, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	rev, err := m.paths.revision()
	if err != nil {
		return nil, err
	}
	if rev == m.last {
		if m.invalid != nil {
			return nil, m.invalid
		}
		return m.runner, nil
	}
	rules, err := m.paths.read(rev)
	if err != nil {
		// A malformed update should not be parsed once per tool call. Unlike
		// syntax errors, filesystem errors can resolve without a file change.
		var pathErr *os.PathError
		if !errors.As(err, &pathErr) {
			m.last, m.invalid = rev, err
		}
		return nil, err
	}
	m.runner.replace(rules)
	m.last, m.invalid = rev, nil
	m.active = len(rules) > 0
	return m.runner, nil
}

func (p configPaths) read(rev revision) (map[Event][]rule, error) {
	var global, project []rule
	if rev.global.Mode != 0 {
		f, err := openRegular(p.global)
		if err != nil {
			return nil, err
		}
		global, err = parseRules(f)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.global, err)
		}
	}
	if rev.approval.Mode != 0 {
		var err error
		project, err = p.approvedRules()
		if err != nil {
			return nil, fmt.Errorf("%w; review .whale/hooks.json and run 'whale hooks trust' or 'whale hooks revoke'", err)
		}
	}
	if len(global)+len(project) > 64 {
		return nil, errors.New("at most 64 hooks across user and project settings")
	}
	grouped := make(map[Event][]rule)
	for _, source := range [][]rule{global, project} {
		for _, r := range source {
			grouped[r.Event] = append(grouped[r.Event], r)
		}
	}
	return grouped, nil
}

// Don't block on a FIFO even if the file was replaced between stat and open.
func openRegular(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err == nil && info.Mode().IsRegular() {
		return f, nil
	}
	f.Close()
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("%s: expected a regular file", path)
}

func readLimited(path string, limit int64) ([]byte, error) {
	f, err := openRegular(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s: file exceeds %d bytes", path, limit)
	}
	return data, nil
}
