package hooks

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

func canonical(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(absolute)
}

func pathsFor(home, cwd string) (configPaths, error) {
	if home == "" {
		return configPaths{}, errors.New("missing home directory")
	}
	root, err := canonical(cwd)
	if err != nil {
		return configPaths{}, err
	}
	user, err := canonical(home)
	if err != nil {
		return configPaths{}, err
	}
	p := configPaths{root: root, global: filepath.Join(user, ".whale", "hooks.json")}
	if root != user {
		p.project = filepath.Join(root, ".whale", "hooks.json")
		key := fmt.Sprintf("%x", sha256.Sum256([]byte(root)))
		p.approval = filepath.Join(user, ".whale", "hook-trust", key)
	}
	return p, nil
}

func (p configPaths) projectRules(expected string) ([]rule, string, error) {
	data, err := readLimited(p.project, maxConfigBytes)
	if err != nil {
		return nil, "", err
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	if expected != "" && digest != expected {
		return nil, "", fmt.Errorf("%s: project hooks changed since approval", p.project)
	}
	// Parse the exact bytes that were hashed, never a second read by path.
	rules, err := parseRules(bytes.NewReader(data))
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", p.project, err)
	}
	return rules, digest, nil
}

func (p configPaths) approvedRules() ([]rule, error) {
	record, err := readLimited(p.approval, sha256.Size*2)
	if err != nil {
		return nil, err
	}
	if len(record) != sha256.Size*2 {
		return nil, fmt.Errorf("%s: invalid trust record", p.approval)
	}
	rules, _, err := p.projectRules(string(record))
	return rules, err
}

// Trust binds the current file bytes to exactly one canonical project path.
func Trust(home, cwd string) error {
	p, err := pathsFor(home, cwd)
	if err != nil {
		return err
	}
	if p.project == "" {
		return errors.New("home uses user hooks, not project hooks")
	}
	_, digest, err := p.projectRules("")
	if err != nil {
		return err
	}
	dir := filepath.Dir(p.approval)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".approval-")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.WriteString(digest)
	if err = errors.Join(err, temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), p.approval)
}

// Revoke also works when a project's settings have been damaged or deleted.
func Revoke(home, cwd string) error {
	p, err := pathsFor(home, cwd)
	if err != nil {
		return err
	}
	if p.approval == "" {
		return errors.New("home uses user hooks, not project hooks")
	}
	err = os.Remove(p.approval)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// Status validates files without starting a runner or printing commands.
type Status struct {
	Events                  []Event
	ProjectPresent, Trusted bool
}

func Inspect(home, cwd string) (Status, error) {
	p, err := pathsFor(home, cwd)
	if err != nil {
		return Status{}, err
	}
	rev, err := p.revision()
	if err != nil {
		return Status{}, err
	}
	rules, err := p.read(rev)
	if err != nil {
		return Status{}, err
	}
	var status Status
	if rev.approval.Mode != 0 {
		status.ProjectPresent = true
		status.Trusted = true
	} else if p.project != "" {
		if err = stamp(p.project, &rev.project); err != nil {
			return Status{}, err
		}
		if rev.project.Mode != 0 {
			status.ProjectPresent = true
			if _, _, err = p.projectRules(""); err != nil {
				return Status{}, err
			}
		}
	}
	for event := range rules {
		status.Events = append(status.Events, event)
	}
	slices.Sort(status.Events)
	return status, nil
}
