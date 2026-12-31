package apply_patch

import (
	"slices"
	"strings"
	"unicode"
)

var plainCharacters = strings.NewReplacer(
	"‐", "-", "‑", "-", "‒", "-", "–", "-", "—", "-", "―", "-", "−", "-",
	"‘", "'", "’", "'", "‚", "'", "‛", "'",
	"“", `"`, "”", `"`, "„", `"`, "‟", `"`,
	"\u00a0", " ", "\u202f", " ", "\u205f", " ", "\u3000", " ",
)

var waysToCompare = []func(string) string{
	func(line string) string { return line },
	func(line string) string { return strings.TrimRightFunc(line, unicode.IsSpace) },
	strings.TrimSpace,
	func(line string) string { return plainCharacters.Replace(strings.TrimSpace(line)) },
}

func seek(lines, wanted []string, from int) int {
	if found := seekSame(lines, wanted, from); found >= 0 {
		return found
	}
	for way := 1; way < len(waysToCompare); way++ {
		if found := seekSimplified(lines, simplified(wanted, waysToCompare[way]), waysToCompare[way], from); found >= 0 {
			return found
		}
	}
	return -1
}

func simplified(lines []string, simplify func(string) string) []string {
	simple := make([]string, len(lines))
	for index, line := range lines {
		simple[index] = simplify(line)
	}
	return simple
}

func seekSimplified(lines, wanted []string, simplify func(string) string, from int) int {
	last := len(lines) - len(wanted)
	for ; from <= last; from++ {
		matches := true
		for index, want := range wanted {
			if simplify(lines[from+index]) != want {
				matches = false
				break
			}
		}
		if matches {
			return from
		}
	}
	return -1
}

func seekSame(lines, wanted []string, from int) int {
	last := len(lines) - len(wanted)
	for from <= last && !slices.Equal(lines[from:from+len(wanted)], wanted) {
		from++
	}
	if from > last {
		return -1
	}
	return from
}
