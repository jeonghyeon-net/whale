package bash

import (
	"fmt"
	"slices"
	"strings"
)

func (j *Jobs) List() string {
	j.lock.Lock()
	defer j.lock.Unlock()
	if len(j.kept) == 0 {
		return "(no background jobs)"
	}
	finished := slices.DeleteFunc(slices.Clone(j.kept), (*job).isActive)
	active := slices.DeleteFunc(slices.Clone(j.kept), func(kept *job) bool { return !kept.isActive() })
	var lines []string
	for _, kept := range slices.Concat(finished, active) {
		lines = append(lines, fmt.Sprintf("%s [bash] %s — %s", kept.id, kept.outcome.status, kept.label))
	}
	list := strings.Join(lines, "\n")
	if len(list) <= j.maxOutputBytes {
		return list
	}
	return "[the oldest finished jobs are not shown]\n" + string(lastLines([]byte(list), j.maxOutputBytes))
}
