package skill

import "slices"

func fit(lines []string, maxBytes int) (kept []string, dropped int) {
	bytes := -len("\n")
	end := slices.IndexFunc(lines, func(line string) bool {
		bytes += len("\n") + len(line)
		return bytes > maxBytes
	})
	if end < 0 {
		return lines, 0
	}
	return slices.Clip(lines[:end]), len(lines) - end
}
