package glob

import "path/filepath"

func (t Tool) resolve(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(t.Directory, path)
}
