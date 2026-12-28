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
	found := -1
	for way := 0; way < len(waysToCompare) && found < 0; way++ {
		found = seekSame(simplified(lines, waysToCompare[way]), simplified(wanted, waysToCompare[way]), from)
	}
	return found
}

func simplified(lines []string, simplify func(string) string) []string {
	simple := make([]string, len(lines))
	for index, line := range lines {
		simple[index] = simplify(line)
	}
	return simple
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
