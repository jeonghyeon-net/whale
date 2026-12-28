package main

import (
	"math/rand/v2"
	"time"
)

func placeholdersAt(hour int) []string {
	switch {
	case hour >= 22 || hour < 5:
		return trLines("placeholder_night")
	case hour >= 5 && hour < 10:
		return trLines("placeholder_morning")
	default:
		return trLines("placeholder_day")
	}
}

const placeholderRotate = 15 * time.Second

func placeholderIndex(now time.Time, seed uint64, count int) int {
	if count <= 0 {
		return 0
	}
	index := (now.UnixNano()/int64(placeholderRotate) + int64(seed%uint64(count))) % int64(count)
	if index < 0 {
		index = -index
	}
	return int(index)
}

func randomIntn(n int) int {
	if n <= 0 {
		return 0
	}
	return rand.IntN(n)
}

func pickOne[T any](items []T) T {
	var zero T
	if len(items) == 0 {
		return zero
	}
	return items[randomIntn(len(items))]
}

func shuffled[T any](items []T, seed uint64) []T {
	out := append([]T(nil), items...)
	state := seed ^ 0x9e3779b97f4a7c15
	for i := len(out) - 1; i > 0; i-- {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		j := int(state % uint64(i+1))
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func runningToolText(worked time.Duration) string {
	phrases := trLines("running_phrases")
	if len(phrases) == 0 {
		return ""
	}
	if worked < 0 {
		worked = 0
	}
	index := int(worked/(2600*time.Millisecond)) % len(phrases)
	return phrases[index] + "… "
}

func finishLine(worked time.Duration) string {
	line := trf("finish_fmt", worked.Round(time.Second).String())
	if flavor := pickOne(trLines("finish_flavors")); flavor != "" {
		line += " · " + flavor
	}
	return line
}
