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
	// Build only the visible suffix, prioritizing active jobs over history.
	var lines []string
	size := 0
collect:
	for _, active := range []bool{true, false} {
		for _, kept := range slices.Backward(j.kept) {
			if kept.isActive() != active {
				continue
			}
			line := fmt.Sprintf("%s [bash] %s — %s", kept.id, kept.outcome.status, kept.label)
			if len(lines) > 0 {
				size++ // newline
			}
			lines = append(lines, line)
			size += len(line)
			if size > j.maxOutputBytes {
				break collect
			}
		}
	}
	slices.Reverse(lines)
	list := strings.Join(lines, "\n")
	if len(list) <= j.maxOutputBytes {
		return list
	}
	return "[the oldest finished jobs are not shown]\n" + string(lastLines([]byte(list), j.maxOutputBytes))
}
