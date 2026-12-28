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
		simplify := waysToCompare[way]
		found = seekBy(func(line, wanted string) bool { return simplify(line) == simplify(wanted) }, lines, wanted, from)
	}
	return found
}

func seekBy(isSame func(line, wanted string) bool, lines, wanted []string, from int) int {
	last := len(lines) - len(wanted)
	for from <= last && !slices.EqualFunc(lines[from:from+len(wanted)], wanted, isSame) {
		from++
	}
	if from > last {
		return -1
	}
	return from
}
